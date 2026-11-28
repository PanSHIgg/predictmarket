// Benchmarks measure the real backend pipeline against the local Anvil chain
// and PostgreSQL: database outbox writes, worker pickup and on-chain
// settlement, confirmation-depth enforcement, and indexer catch-up
// throughput. They share the e2e harness and skip unless TEST_DATABASE_URL
// and TEST_RPC_URL are set.
//
// Run with fixed iteration counts, e.g.:
//
//	go test -run '^$' -bench . -benchtime=20x -count=1 ./integration/
package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"testing"
	"time"

	"predictmarket/internal/matcher"
	"predictmarket/internal/protocol"
	"predictmarket/internal/store"
	"predictmarket/internal/testchain"

	"github.com/ethereum/go-ethereum/common"
)

// benchMineInterval is the simulated block time: Anvil only mines on demand,
// so a background ticker produces the empty blocks the confirmation depth
// enforcement requires. 150ms approximates a fast L2 block cadence.
const benchMineInterval = 150 * time.Millisecond

// startBenchMiner produces empty blocks until ctx is cancelled.
func startBenchMiner(env *e2eEnv, ctx context.Context) {
	go func() {
		ticker := time.NewTicker(benchMineInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = env.rpcClient.CallContext(context.Background(), nil, "evm_mine")
			}
		}
	}()
}

// signBenchPair signs the canonical demo orders with per-iteration salts:
// the contract tracks filled amounts per order hash, so reusing one hash
// across settlements would exhaust it after the first fill.
func signBenchPair(env *e2eEnv, market *testchain.CreatedMarket, saltBase int64) (*SignedPair, error) {
	exchange := common.HexToAddress(env.manifest.Profiles["BINARY"].Exchange)
	deadline := time.Now().Add(90 * time.Minute).Unix()
	pair, err := SignMintPair(env.actors, env.harness.ChainID, exchange, market, deadline)
	if err != nil {
		return nil, err
	}
	pair.MakerOrder.Salt = big.NewInt(saltBase)
	pair.TakerOrder.Salt = big.NewInt(saltBase + 1)
	maker, err := signOrder(env.actors.AliceKey, env.harness.ChainID, exchange, pair.MakerOrder)
	if err != nil {
		return nil, err
	}
	taker, err := signOrder(env.actors.BobKey, env.harness.ChainID, exchange, pair.TakerOrder)
	if err != nil {
		return nil, err
	}
	pair.Maker, pair.Taker = maker, taker
	return pair, nil
}

// resultRank orders the append-only settlement fact statuses.
func resultRank(status string) int {
	switch status {
	case store.ResultMatched:
		return 1
	case store.ResultSubmitted:
		return 2
	case store.ResultMined:
		return 3
	case store.ResultConfirmed:
		return 4
	}
	return 0
}

// provisionBenchMarket creates one market and funds both users with enough
// collateral for many repeated settlements of the canonical 6-share mint.
func provisionBenchMarket(t testing.TB, env *e2eEnv) *testchain.CreatedMarket {
	t.Helper()
	market := provisionMarket(t, env, uint64(time.Now().UnixNano()))
	unit := big.NewInt(Unit)
	extra := new(big.Int).Mul(big.NewInt(10_000), unit)
	if err := env.harness.MintUSD(env.actors.AdminKey, env.actors.Alice, extra); err != nil {
		t.Fatalf("bench fund alice: %v", err)
	}
	if err := env.harness.MintUSD(env.actors.AdminKey, env.actors.Bob, extra); err != nil {
		t.Fatalf("bench fund bob: %v", err)
	}
	return market
}

func insertBenchIntent(b testing.TB, env *e2eEnv, exchange common.Address, pair *SignedPair, market *testchain.CreatedMarket, batchID string) {
	b.Helper()
	intent := MintIntent(pair, market.ConditionID)
	intent.BatchID = batchID
	if err := InsertIntent(context.Background(), env.db, env.manifest.ChainID, exchange, intent); err != nil {
		b.Fatalf("insert intent %s: %v", batchID, err)
	}
}

func awaitSettlement(b testing.TB, env *e2eEnv, batchID string, timeout time.Duration) (submitAt, confirmAt time.Time) {
	b.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		result, err := store.LatestSettlementResult(context.Background(), env.db.Pool, batchID)
		if err != nil {
			b.Fatalf("poll result %s: %v", batchID, err)
		}
		if result != nil {
			if result.Status == store.ResultFailed {
				b.Fatalf("settlement %s FAILED: %s", batchID, result.Reason)
			}
			rank := resultRank(result.Status)
			if rank >= 2 && submitAt.IsZero() {
				submitAt = time.Now()
			}
			if rank >= 4 {
				confirmAt = time.Now()
				return submitAt, confirmAt
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	b.Fatalf("settlement %s not confirmed within %s", batchID, timeout)
	return time.Time{}, time.Time{}
}

// BenchmarkSettlementE2E measures the full pipeline latency of one settlement
// intent. Segments:
//
//	pickup_ms  insert → SUBMITTED (worker poll + intent decode + sign/broadcast)
//	settle_ms  SUBMITTED → CONFIRMED (mining + indexer feed + depth + final write)
//	total_ms   insert → CONFIRMED
func BenchmarkSettlementE2E(b *testing.B) {
	env := setupEnv(b)
	defer env.db.Close()

	market := provisionBenchMarket(b, env)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startIndexer(b, env, ctx)
	startWorker(b, env, ctx)
	startBenchMiner(env, ctx)
	exchange := common.HexToAddress(env.manifest.Profiles["BINARY"].Exchange)

	var pickupSum, settleSum, totalSum time.Duration
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pair, err := signBenchPair(env, market, int64(1000+i*2))
		if err != nil {
			b.Fatalf("sign pair: %v", err)
		}
		batchID := fmt.Sprintf("bench-e2e-%d-%d", time.Now().UnixNano(), i)
		t0 := time.Now()
		insertBenchIntent(b, env, exchange, pair, market, batchID)
		tSubmit, tConfirm := awaitSettlement(b, env, batchID, 60*time.Second)
		pickupSum += tSubmit.Sub(t0)
		settleSum += tConfirm.Sub(tSubmit)
		totalSum += tConfirm.Sub(t0)
	}
	n := time.Duration(b.N)
	b.ReportMetric(float64(pickupSum/n)/float64(time.Millisecond), "pickup_ms/op")
	b.ReportMetric(float64(settleSum/n)/float64(time.Millisecond), "settle_ms/op")
	b.ReportMetric(float64(totalSum/n)/float64(time.Millisecond), "total_ms/op")
}

// BenchmarkSettlementThroughput measures sustained pipeline throughput: N
// intents are queued back-to-back and the timer stops when all are CONFIRMED.
// The database insert phase is reported separately from worker/chain
// execution.
func BenchmarkSettlementThroughput(b *testing.B) {
	env := setupEnv(b)
	defer env.db.Close()

	market := provisionBenchMarket(b, env)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startIndexer(b, env, ctx)
	startWorker(b, env, ctx)
	startBenchMiner(env, ctx)
	exchange := common.HexToAddress(env.manifest.Profiles["BINARY"].Exchange)

	// Pre-sign outside the timer: signing is client-side work, not pipeline cost.
	type prepared struct {
		pair    *SignedPair
		batchID string
	}
	run := time.Now().UnixNano()
	items := make([]prepared, 0, b.N)
	for i := 0; i < b.N; i++ {
		pair, err := signBenchPair(env, market, int64(100000+i*2))
		if err != nil {
			b.Fatalf("sign pair: %v", err)
		}
		items = append(items, prepared{pair: pair, batchID: fmt.Sprintf("bench-tp-%d-%d", run, i)})
	}

	b.ResetTimer()
	insertStart := time.Now()
	for _, item := range items {
		insertBenchIntent(b, env, exchange, item.pair, market, item.batchID)
	}
	insertElapsed := time.Since(insertStart)

	confirmed := map[string]bool{}
	deadline := time.Now().Add(5 * time.Minute)
	for time.Now().Before(deadline) && len(confirmed) < b.N {
		for _, item := range items {
			if confirmed[item.batchID] {
				continue
			}
			result, err := store.LatestSettlementResult(context.Background(), env.db.Pool, item.batchID)
			if err != nil {
				b.Fatalf("poll result: %v", err)
			}
			if result != nil && result.Status == store.ResultFailed {
				b.Fatalf("settlement %s FAILED: %s", item.batchID, result.Reason)
			}
			if result != nil && result.Status == store.ResultConfirmed {
				confirmed[item.batchID] = true
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	elapsed := time.Since(insertStart)
	if len(confirmed) != b.N {
		b.Fatalf("only %d/%d intents confirmed within deadline", len(confirmed), b.N)
	}
	b.StopTimer()

	b.ReportMetric(float64(insertElapsed)/float64(time.Duration(b.N))/float64(time.Millisecond), "insert_ms/op")
	b.ReportMetric(float64(b.N)/elapsed.Seconds(), "intents/sec")
}

// BenchmarkIndexerCatchup measures raw indexing throughput: the chain is
// advanced with real transactions while no indexer runs, then a fresh
// indexer backfills the gap. Reported as canonical blocks per second.
func BenchmarkIndexerCatchup(b *testing.B) {
	env := setupEnv(b)
	defer env.db.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startBenchMiner(env, ctx)

	// Generate chain activity with no indexer running: each mint is one
	// transaction, and Anvil mines one block per transaction.
	const activityTxs = 40
	unit := big.NewInt(Unit)
	for i := 0; i < activityTxs; i++ {
		if err := env.harness.MintUSD(env.actors.AdminKey, env.actors.Alice, unit); err != nil {
			b.Fatalf("activity mint %d: %v", i, err)
		}
	}
	head := rpcBlockNumber(b, env)

	// Fresh start: wipe indexed chain data so the indexer backfills from the
	// deployment block. The bench database is isolated and disposable.
	if _, err := env.db.Pool.Exec(context.Background(),
		`TRUNCATE chain_blocks, chain_logs, chain_receipts, tracked_txs, indexer_checkpoints`); err != nil {
		b.Fatalf("wipe chain tables: %v", err)
	}

	start := time.Now()
	startIndexer(b, env, ctx)
	deadline := time.Now().Add(2 * time.Minute)
	var finalCheckpoint int64
	for time.Now().Before(deadline) {
		if err := env.db.Pool.QueryRow(context.Background(),
			`SELECT coalesce(max(block_number), 0) FROM indexer_checkpoints`).Scan(&finalCheckpoint); err != nil {
			b.Fatalf("read checkpoint: %v", err)
		}
		if uint64(finalCheckpoint) >= head {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	elapsed := time.Since(start)
	if uint64(finalCheckpoint) < head {
		b.Fatalf("indexer did not catch up: checkpoint %d < head %d", finalCheckpoint, head)
	}
	b.StopTimer()

	b.Logf("backfilled %d blocks (up to chain head %d) in %s", finalCheckpoint, head, elapsed)
	b.ReportMetric(float64(finalCheckpoint)/elapsed.Seconds(), "blocks/sec")
}

// BenchmarkCLOBSettlementE2E closes the full trading loop: real signed orders
// enter the matcher engine as sequenced PLACE commands, the engine emits the
// settlement intent, the intent flows through the outbox → worker → chain
// pipeline, and the confirmed result feeds back into the engine as a
// SETTLEMENT_RESULT command. This is the first end-to-end measurement that
// includes order book matching. Segments:
//
//	match_us   both PLACE commands incl. crossing and intent construction
//	pickup_ms  insert → SUBMITTED
//	settle_ms  SUBMITTED → CONFIRMED
//	total_ms   first PLACE → CONFIRMED (the full trading loop)
func BenchmarkCLOBSettlementE2E(b *testing.B) {
	env := setupEnv(b)
	defer env.db.Close()

	market := provisionBenchMarket(b, env)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startIndexer(b, env, ctx)
	startWorker(b, env, ctx)
	startBenchMiner(env, ctx)
	exchange := common.HexToAddress(env.manifest.Profiles["BINARY"].Exchange)
	conditionID := market.ConditionID.Hex()

	engine := matcher.NewEngine(conditionID)
	var seq uint64
	apply := func(cmd matcher.Command) matcher.Output {
		b.Helper()
		seq++
		cmd.Seq = seq
		cmd.ConditionID = conditionID
		out, err := engine.Apply(cmd)
		if err != nil {
			b.Fatalf("engine apply seq %d: %v", seq, err)
		}
		return out
	}

	var matchSum, pickupSum, settleSum, totalSum time.Duration
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pair, err := signBenchPair(env, market, int64(500000+i*2))
		if err != nil {
			b.Fatalf("sign pair: %v", err)
		}
		deadline := time.Now().Add(90 * time.Minute).Unix()

		alice := &matcher.PlaceOrder{
			OrderHash:    pair.Maker.OrderHash,
			Maker:        env.actors.Alice.Hex(),
			Token:        matcher.YES,
			Side:         protocol.Buy,
			Tick:         60,
			Shares:       10 * Unit,
			DeadlineUnix: deadline,
			TimeInForce:  matcher.GTC,
			Signed:       pair.Maker,
		}
		bob := &matcher.PlaceOrder{
			OrderHash:    pair.Taker.OrderHash,
			Maker:        env.actors.Bob.Hex(),
			Token:        matcher.NO,
			Side:         protocol.Buy,
			Tick:         45,
			Shares:       6 * Unit,
			DeadlineUnix: deadline,
			TimeInForce:  matcher.GTC,
			Signed:       pair.Taker,
		}

		matchStart := time.Now()
		if out := apply(matcher.Command{AtUnix: time.Now().Unix(), Kind: protocol.PlaceCommand, Place: alice}); out.Rejected != "" {
			b.Fatalf("alice place rejected: %s", out.Rejected)
		}
		out := apply(matcher.Command{AtUnix: time.Now().Unix(), Kind: protocol.PlaceCommand, Place: bob})
		matchElapsed := time.Since(matchStart)
		if out.Rejected != "" {
			b.Fatalf("bob place rejected: %s", out.Rejected)
		}
		if len(out.Intents) != 1 {
			b.Fatalf("expected exactly 1 intent from crossing, got %d", len(out.Intents))
		}
		intent := out.Intents[0]
		// The book persists across iterations: a previous maker's remainder
		// rests ahead in FIFO order, so crossings commonly produce multi-fill
		// intents. Require only that every fill is a canonical MINT.
		for _, fill := range intent.Fills {
			if fill.Kind != protocol.Mint {
				b.Fatalf("expected MINT fills only, got %+v", intent.Fills)
			}
		}

		// The engine-produced intent is inserted verbatim: the chain executes
		// exactly what the matcher emitted, closing writer-layer fidelity.
		payload, err := json.Marshal(intent)
		if err != nil {
			b.Fatalf("marshal engine intent: %v", err)
		}
		if err := store.InsertOutboxBatch(context.Background(), env.db.Pool, store.OutboxBatch{
			BatchID:     intent.BatchID,
			ChainID:     env.manifest.ChainID,
			Exchange:    exchange.Hex(),
			ConditionID: intent.ConditionID,
			Intent:      payload,
		}); err != nil {
			b.Fatalf("insert engine intent: %v", err)
		}
		tInsert := time.Now()
		tSubmit, tConfirm := awaitSettlement(b, env, intent.BatchID, 60*time.Second)

		out = apply(matcher.Command{
			AtUnix: time.Now().Unix(),
			Kind:   protocol.SettlementCommand,
			Settlement: &matcher.SettlementResultInput{
				BatchID: intent.BatchID,
				Status:  protocol.Confirmed,
			},
		})
		if out.Rejected != "" {
			b.Fatalf("settlement feedback rejected: %s", out.Rejected)
		}

		matchSum += matchElapsed
		pickupSum += tSubmit.Sub(tInsert)
		settleSum += tConfirm.Sub(tSubmit)
		totalSum += tConfirm.Sub(matchStart)
	}
	n := time.Duration(b.N)
	b.ReportMetric(float64(matchSum/n)/float64(time.Microsecond), "match_us/op")
	b.ReportMetric(float64(pickupSum/n)/float64(time.Millisecond), "pickup_ms/op")
	b.ReportMetric(float64(settleSum/n)/float64(time.Millisecond), "settle_ms/op")
	b.ReportMetric(float64(totalSum/n)/float64(time.Millisecond), "total_ms/op")
}

// BenchmarkOutboxInsert isolates the database write path the future API order
// writer depends on: one settlement-intent row per insert, no chain involved.
func BenchmarkOutboxInsert(b *testing.B) {
	env := setupEnv(b)
	defer env.db.Close()

	market := provisionBenchMarket(b, env)
	exchange := common.HexToAddress(env.manifest.Profiles["BINARY"].Exchange)
	pair, err := signBenchPair(env, market, 999999)
	if err != nil {
		b.Fatalf("sign pair: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		insertBenchIntent(b, env, exchange, pair, market, fmt.Sprintf("bench-db-%d-%d", time.Now().UnixNano(), i))
	}
	b.StopTimer()
	b.ReportMetric(float64(b.Elapsed())/float64(time.Duration(b.N))/float64(time.Millisecond), "insert_ms/op")
}
