package integration

import (
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
	"github.com/jackc/pgx/v5/pgxpool"

	"predictmarket/internal/chaincfg"
	"predictmarket/internal/indexer"
	"predictmarket/internal/store"
	"predictmarket/internal/testchain"
	"predictmarket/internal/testutil"
	"predictmarket/internal/worker"
)

// e2eEnv wires the disposable local services. Tests skip unless both are set.
type e2eEnv struct {
	db        *store.DB
	harness   *testchain.Harness
	manifest  *chaincfg.Manifest
	actors    *Actors
	rpcClient *rpc.Client
	rpcURL    string
	dbURL     string
}

func setupEnv(t testing.TB) *e2eEnv {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	rpcURL := os.Getenv("TEST_RPC_URL")
	if dbURL == "" || rpcURL == "" {
		t.Skip("TEST_DATABASE_URL/TEST_RPC_URL not set")
	}
	manifestPath := resolveManifestPath()

	// Real-chain tests across all packages serialize on a machine-wide lock:
	// the chain is shared and reorgs in this suite rewind other packages'
	// in-flight transactions.
	unlock, err := testutil.LockChain()
	if err != nil {
		t.Fatalf("chain lock: %v", err)
	}
	t.Cleanup(unlock)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Run inside a package-private database: test packages execute concurrently
	// under go test ./..., and this suite drops its whole schema, which would
	// otherwise corrupt the indexer and worker suites sharing the database.
	dbURL, err = testutil.IsolateDatabase(ctx, dbURL, "predictmarket_e2e")
	if err != nil {
		t.Fatalf("isolate database: %v", err)
	}

	// The integration database is disposable; reset the project schema so each
	// run starts from the migration baseline.
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	if _, err := pool.Exec(ctx, `DROP TABLE IF EXISTS
		api_fills, api_batches, api_orders, api_books, api_commands, api_sessions, api_challenges,
		chain_blocks, chain_logs, chain_receipts, tracked_txs, indexer_checkpoints,
		outbox, settlement_results, relay_requests, worker_txs, signer_states, schema_migrations
		CASCADE`); err != nil {
		pool.Close()
		t.Fatalf("reset schema: %v", err)
	}
	pool.Close()

	db, err := store.Open(ctx, dbURL)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	harness, err := testchain.Connect(ctx, rpcURL, manifestPath)
	if err != nil {
		db.Close()
		t.Fatalf("connect chain: %v", err)
	}
	actors, err := LoadActors()
	if err != nil {
		db.Close()
		t.Fatalf("actors: %v", err)
	}
	rpcClient, err := rpc.DialContext(ctx, rpcURL)
	if err != nil {
		db.Close()
		t.Fatalf("dial rpc: %v", err)
	}
	return &e2eEnv{
		db:        db,
		harness:   harness,
		manifest:  harness.Manifest,
		actors:    actors,
		rpcClient: rpcClient,
		rpcURL:    rpcURL,
		dbURL:     dbURL,
	}
}

// startIndexer launches one in-process indexer against the harness chain.
func startIndexer(t testing.TB, env *e2eEnv, ctx context.Context) {
	t.Helper()
	raw, err := rpc.DialContext(ctx, env.rpcURL)
	if err != nil {
		t.Fatalf("dial rpc: %v", err)
	}
	eth := ethclient.NewClient(raw)
	source := indexer.NewEthSource(eth, raw)
	addresses := make([]common.Address, 0)
	for _, hex := range env.manifest.WatchedAddresses() {
		addresses = append(addresses, common.HexToAddress(hex))
	}
	idx, err := indexer.New(env.db, source, indexer.Config{
		ChainID:          env.manifest.ChainID,
		StartBlock:       uint64(env.manifest.DeployedAtBlock),
		PollInterval:     200 * time.Millisecond,
		WatchedAddresses: addresses,
		Logger:           log.New(os.Stderr, "[indexer] ", 0),
	})
	if err != nil {
		t.Fatalf("new indexer: %v", err)
	}
	go func() {
		if err := idx.Run(ctx); err != nil {
			t.Errorf("indexer run: %v", err)
		}
	}()
}

// startWorker launches the worker pipelines in-process with the standard
// development keys: operator is anvil account 3, relayer account 0.
func startWorker(t testing.TB, env *e2eEnv, ctx context.Context) {
	t.Helper()
	cfg := worker.Config{
		DatabaseURL:       env.dbURL,
		RPCURL:            env.rpcURL,
		ManifestPath:      os.Getenv("DEPLOYMENT_MANIFEST"),
		OperatorKey:       testchain.AnvilKeys[3],
		RelayerKey:        testchain.AnvilKeys[0],
		ConfirmationDepth: 2,
		SettlementPoll:    200 * time.Millisecond,
		RelayPoll:         200 * time.Millisecond,
		TxTimeout:         5 * time.Second,
		RelayMaxGas:       3_000_000,
	}
	if cfg.ManifestPath == "" {
		cfg.ManifestPath = resolveManifestPath()
	}
	go func() {
		if err := worker.Run(ctx, cfg, log.New(os.Stderr, "[worker] ", 0)); err != nil {
			t.Errorf("worker run: %v", err)
		}
	}()
}

// provisionMarket creates a registered binary market and funds both users.
func provisionMarket(t testing.TB, env *e2eEnv, seed uint64) *testchain.CreatedMarket {
	t.Helper()
	closeTime := uint64(time.Now().Add(2 * time.Hour).Unix())
	market, err := env.harness.CreateBinaryMarket(env.actors.AdminKey, seed, closeTime, 500, env.actors.FeeReceiver)
	if err != nil {
		t.Fatalf("create market: %v", err)
	}

	unit := big.NewInt(Unit)
	aliceFund := new(big.Int).Mul(big.NewInt(500), unit)
	bobFund := new(big.Int).Mul(big.NewInt(20), unit)
	if err := env.harness.MintUSD(env.actors.AdminKey, env.actors.Alice, aliceFund); err != nil {
		t.Fatalf("mint alice: %v", err)
	}
	if err := env.harness.MintUSD(env.actors.AdminKey, env.actors.Bob, bobFund); err != nil {
		t.Fatalf("mint bob: %v", err)
	}

	exchange := common.HexToAddress(env.manifest.Profiles["BINARY"].Exchange)
	maxApprove := new(big.Int).Lsh(big.NewInt(1), 200)
	if err := env.harness.ApproveCollateral(env.actors.AliceKey, exchange, maxApprove); err != nil {
		t.Fatalf("approve alice: %v", err)
	}
	if err := env.harness.ApproveCollateral(env.actors.BobKey, exchange, maxApprove); err != nil {
		t.Fatalf("approve bob: %v", err)
	}
	return market
}

// waitFor polls a condition with a deadline and fails the test on timeout.
// Anvil only mines on demand, so each iteration produces a block; without it
// the confirmation depth would never be reached while the chain idles.
func waitFor(t testing.TB, env *e2eEnv, timeout time.Duration, label string, condition func() (bool, error)) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		_ = env.rpcClient.CallContext(context.Background(), nil, "evm_mine")
		ok, err := condition()
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		if ok {
			return
		}
		time.Sleep(150 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", label)
}

// latestResult is a small helper reading the latest settlement result row.
func latestResult(t testing.TB, env *e2eEnv, batchID string) *store.SettlementResultRow {
	t.Helper()
	result, err := store.LatestSettlementResult(context.Background(), env.db.Pool, batchID)
	if err != nil {
		t.Fatalf("latest result %s: %v", batchID, err)
	}
	return result
}

func TestEndToEndSettlement(t *testing.T) {
	env := setupEnv(t)
	defer env.db.Close()

	market := provisionMarket(t, env, uint64(time.Now().UnixNano()))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startIndexer(t, env, ctx)
	startWorker(t, env, ctx)

	// Sign the canonical demo pair and queue the settlement intent. The order
	// deadline is the market close time minus one minute, within the contract
	// bound (order.deadline <= market.closeTime).
	deadline := time.Now().Add(90 * time.Minute).Unix()
	exchange := common.HexToAddress(env.manifest.Profiles["BINARY"].Exchange)
	pair, err := SignMintPair(env.actors, env.harness.ChainID, exchange, market, deadline)
	if err != nil {
		t.Fatalf("sign pair: %v", err)
	}
	intent := MintIntent(pair, market.ConditionID)

	// The local chain persists across runs, so absolute balances accumulate.
	// Snapshot the pre-settlement state and assert exact deltas instead.
	preAliceUSD, preAliceYes, preAliceNo, err := env.harness.Balances(env.actors.Alice, market.YesTokenID, market.NoTokenID)
	if err != nil {
		t.Fatalf("pre alice balances: %v", err)
	}
	preBobUSD, preBobYes, preBobNo, err := env.harness.Balances(env.actors.Bob, market.YesTokenID, market.NoTokenID)
	if err != nil {
		t.Fatalf("pre bob balances: %v", err)
	}
	preFeeUSD, err := env.harness.USDBalance(env.actors.FeeReceiver)
	if err != nil {
		t.Fatalf("pre fee balance: %v", err)
	}

	if err := InsertIntent(context.Background(), env.db, env.manifest.ChainID, exchange, intent); err != nil {
		t.Fatalf("insert intent: %v", err)
	}

	// The worker settles once the indexer feeds it canonical receipts.
	waitFor(t, env, 90*time.Second, "settlement CONFIRMED", func() (bool, error) {
		result, err := store.LatestSettlementResult(context.Background(), env.db.Pool, intent.BatchID)
		if err != nil {
			return false, err
		}
		if result != nil && result.Status == store.ResultFailed {
			t.Fatalf("settlement FAILED: %s", result.Reason)
		}
		return result != nil && result.Status == store.ResultConfirmed, nil
	})

	result := latestResult(t, env, intent.BatchID)
	if result.TxHash == "" {
		t.Fatalf("confirmed result has no tx hash")
	}

	// Chain-level asset conservation: the canonical demo numbers, as deltas
	// against the pre-settlement snapshot. The maker pays shares-quote (3.6),
	// the taker pays quote (2.4) plus the full fee; both receive 6 shares of
	// their token. fee = 6e6 * 500bps * 40 * 60 / 1e8 = 72000 base units.
	aliceUSD, aliceYes, aliceNo, err := env.harness.Balances(env.actors.Alice, market.YesTokenID, market.NoTokenID)
	if err != nil {
		t.Fatalf("alice balances: %v", err)
	}
	bobUSD, bobYes, bobNo, err := env.harness.Balances(env.actors.Bob, market.YesTokenID, market.NoTokenID)
	if err != nil {
		t.Fatalf("bob balances: %v", err)
	}
	feeUSD, err := env.harness.USDBalance(env.actors.FeeReceiver)
	if err != nil {
		t.Fatalf("fee balance: %v", err)
	}

	assertDelta := func(label string, before, after *big.Int, want int64) {
		t.Helper()
		got := new(big.Int).Sub(after, before)
		if got.Cmp(big.NewInt(want)) != 0 {
			t.Errorf("%s delta: got %s want %d", label, got, want)
		}
	}
	assertDelta("alice usd", preAliceUSD, aliceUSD, -36*Unit/10)
	assertDelta("alice yes", preAliceYes, aliceYes, 6*Unit)
	assertDelta("alice no", preAliceNo, aliceNo, 0)
	assertDelta("bob usd", preBobUSD, bobUSD, -(24*Unit/10 + 72000))
	assertDelta("bob no", preBobNo, bobNo, 6*Unit)
	assertDelta("bob yes", preBobYes, bobYes, 0)
	assertDelta("fee receiver usd", preFeeUSD, feeUSD, 72000)

	// Indexer-level assertions: canonical receipt and OrderFill log for the tx.
	receipt, err := store.CanonicalReceipt(context.Background(), env.db.Pool, env.manifest.ChainID, result.TxHash)
	if err != nil || receipt == nil {
		t.Fatalf("canonical receipt missing: %v", err)
	}
	if receipt.Status != 1 {
		t.Errorf("receipt status: got %d want 1", receipt.Status)
	}
	logs, err := store.CanonicalTxLogs(context.Background(), env.db.Pool, env.manifest.ChainID, result.TxHash)
	if err != nil {
		t.Fatalf("canonical tx logs: %v", err)
	}
	assertOrderFill(t, env, logs, market, pair, result.TxHash)

	// Result revisions are monotonic and end CONFIRMED.
	var maxRevision int64
	err = env.db.Pool.QueryRow(context.Background(),
		`SELECT max(revision) FROM settlement_results WHERE batch_id = $1`, intent.BatchID).Scan(&maxRevision)
	if err != nil {
		t.Fatalf("max revision: %v", err)
	}
	if result.Revision != maxRevision {
		t.Errorf("latest revision %d is not max %d", result.Revision, maxRevision)
	}
	fmt.Printf("settlement e2e: batch %s confirmed in tx %s\n", intent.BatchID, result.TxHash)
}

func exchangeLower(env *e2eEnv) string {
	return strings.ToLower(common.HexToAddress(env.manifest.Profiles["BINARY"].Exchange).Hex())
}

// resolveManifestPath walks up from the test working directory looking for
// the deployment manifest, mirroring the worker's own resolution: the test
// binary runs inside backend/integration, but the manifest lives at the
// worktree root and tests must not depend on being invoked from a fixed dir.
func resolveManifestPath() string {
	if value := strings.TrimSpace(os.Getenv("DEPLOYMENT_MANIFEST")); value != "" {
		return value
	}
	const fallback = ".local/contracts/deployment.json"
	cwd, err := os.Getwd()
	if err != nil {
		return fallback
	}
	for dir := cwd; ; {
		candidate := filepath.Join(dir, ".local", "contracts", "deployment.json")
		if _, statErr := os.Stat(candidate); statErr == nil {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return fallback
		}
		dir = parent
	}
}

// assertOrderFill proves the indexed log is the precise OrderFill event the
// settlement should emit — not merely any exchange log: the indexed topics
// must carry the market condition and both order hashes, and the ABI data
// must decode to the exact kind, price tick, share count and fee.
func assertOrderFill(t testing.TB, env *e2eEnv, logs []store.Log, market *testchain.CreatedMarket, pair *SignedPair, txHash string) {
	t.Helper()
	topic0 := strings.ToLower(crypto.Keccak256Hash([]byte("OrderFill(bytes32,bytes32,bytes32,uint8,uint8,uint256,uint256)")).Hex())
	for _, row := range logs {
		if row.Address != exchangeLower(env) || row.Topics[0] == nil || *row.Topics[0] != topic0 {
			continue
		}
		wantTopics := map[int]string{
			1: strings.ToLower(market.ConditionID.Hex()),
			2: strings.ToLower(pair.Taker.OrderHash),
			3: strings.ToLower(pair.Maker.OrderHash),
		}
		for index, want := range wantTopics {
			if row.Topics[index] == nil || *row.Topics[index] != want {
				t.Errorf("OrderFill topic%d: got %v want %s", index, row.Topics[index], want)
			}
		}
		data, err := hex.DecodeString(strings.TrimPrefix(row.Data, "0x"))
		if err != nil || len(data) != 128 {
			t.Errorf("OrderFill data: len %d err %v, want 128 bytes", len(data), err)
			return
		}
		word := func(i int) *big.Int { return new(big.Int).SetBytes(data[i*32 : (i+1)*32]) }
		for i, check := range []struct {
			name string
			want int64
		}{
			{"kind(Mint=1)", 1},
			{"yesPriceTick", 60},
			{"shares", 6 * Unit},
			{"feeAmount", 72000},
		} {
			if word(i).Cmp(big.NewInt(check.want)) != 0 {
				t.Errorf("OrderFill %s: got %s want %d", check.name, word(i), check.want)
			}
		}
		return
	}
	t.Errorf("no canonical OrderFill log indexed for settlement tx %s", txHash)
}

// rpcBlockNumber returns the chain head height.
func rpcBlockNumber(t testing.TB, env *e2eEnv) uint64 {
	t.Helper()
	var hexNumber string
	if err := env.rpcClient.CallContext(context.Background(), &hexNumber, "eth_blockNumber"); err != nil {
		t.Fatalf("eth_blockNumber: %v", err)
	}
	var number uint64
	if _, err := fmt.Sscanf(hexNumber, "0x%x", &number); err != nil {
		t.Fatalf("parse block number %q: %v", hexNumber, err)
	}
	return number
}

// rpcTxBlock returns the block number a transaction was mined in, or zero.
func rpcTxBlock(t testing.TB, env *e2eEnv, txHash string) uint64 {
	t.Helper()
	var result struct {
		BlockNumber string `json:"blockNumber"`
	}
	if err := env.rpcClient.CallContext(context.Background(), &result, "eth_getTransactionByHash", txHash); err != nil {
		t.Fatalf("get tx %s: %v", txHash, err)
	}
	if result.BlockNumber == "" {
		return 0
	}
	var number uint64
	if _, err := fmt.Sscanf(result.BlockNumber, "0x%x", &number); err != nil {
		t.Fatalf("parse tx block %q: %v", result.BlockNumber, err)
	}
	return number
}

// resultHistory reads the full append-only revision chain for one batch.
func resultHistory(t testing.TB, env *e2eEnv, batchID string) []store.SettlementResultRow {
	t.Helper()
	rows, err := env.db.Pool.Query(context.Background(),
		`SELECT batch_id, revision, status, COALESCE(tx_hash, ''), COALESCE(block_hash, ''), COALESCE(reason, '')
		 FROM settlement_results WHERE batch_id = $1 ORDER BY revision`, batchID)
	if err != nil {
		t.Fatalf("query history: %v", err)
	}
	defer rows.Close()
	var history []store.SettlementResultRow
	for rows.Next() {
		var row store.SettlementResultRow
		if err := rows.Scan(&row.BatchID, &row.Revision, &row.Status, &row.TxHash, &row.BlockHash, &row.Reason); err != nil {
			t.Fatalf("scan history: %v", err)
		}
		history = append(history, row)
	}
	return history
}

// TestReorgRecovery reorgs the settlement transaction out of the canonical
// chain after it was mined but before it reached the confirmation depth. The
// worker must observe the canonicality loss through the indexer, regress the
// append-only result stream back to SUBMITTED, rebroadcast the identical
// signed transaction, and drive it to CONFIRMED exactly once.
func TestReorgRecovery(t *testing.T) {
	env := setupEnv(t)
	defer env.db.Close()

	market := provisionMarket(t, env, uint64(time.Now().UnixNano()+7))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startIndexer(t, env, ctx)
	startWorker(t, env, ctx)

	deadline := time.Now().Add(90 * time.Minute).Unix()
	exchange := common.HexToAddress(env.manifest.Profiles["BINARY"].Exchange)
	pair, err := SignMintPair(env.actors, env.harness.ChainID, exchange, market, deadline)
	if err != nil {
		t.Fatalf("sign pair: %v", err)
	}
	intent := MintIntent(pair, market.ConditionID)
	preAliceYes, err := env.harness.PositionBalance(env.actors.Alice, market.YesTokenID)
	if err != nil {
		t.Fatalf("pre alice yes: %v", err)
	}
	if err := InsertIntent(context.Background(), env.db, env.manifest.ChainID, exchange, intent); err != nil {
		t.Fatalf("insert intent: %v", err)
	}

	// Wait for MINED without mining extra blocks. Anvil automines the broadcast
	// into exactly one block and then freezes the head, so the transaction sits
	// at one confirmation, short of the configured depth two. Mining here would
	// close the pre-confirmation window this test depends on.
	deadlineMined := time.Now().Add(30 * time.Second)
	for {
		result, err := store.LatestSettlementResult(context.Background(), env.db.Pool, intent.BatchID)
		if err != nil {
			t.Fatalf("poll mined: %v", err)
		}
		if result != nil && result.Status == store.ResultFailed {
			t.Fatalf("settlement FAILED before reorg: %s", result.Reason)
		}
		if result != nil && (result.Status == store.ResultMined || result.Status == store.ResultConfirmed) {
			break
		}
		if time.Now().After(deadlineMined) {
			t.Fatalf("timed out waiting for settlement MINED")
		}
		time.Sleep(100 * time.Millisecond)
	}

	mined := latestResult(t, env, intent.BatchID)
	txBlock := rpcTxBlock(t, env, mined.TxHash)
	head := rpcBlockNumber(t, env)
	if txBlock == 0 {
		t.Fatalf("mined tx %s has no block", mined.TxHash)
	}
	if head < txBlock {
		t.Fatalf("head %d below tx block %d", head, txBlock)
	}
	depth := head - txBlock + 1

	// Rewind the chain past the settlement transaction and replace the fork
	// with empty blocks; the transaction leaves the canonical chain entirely.
	if err := env.rpcClient.CallContext(context.Background(), nil, "anvil_reorg", depth, []any{}); err != nil {
		t.Fatalf("anvil_reorg: %v", err)
	}
	if block := rpcTxBlock(t, env, mined.TxHash); block != 0 {
		t.Fatalf("tx still canonical at block %d after reorg", block)
	}

	// The indexer detects the tip replacement, the worker regresses the batch
	// to SUBMITTED, rebroadcasts the identical signed transaction once the
	// timeout elapses, and the mining loop carries it back to CONFIRMED.
	waitFor(t, env, 90*time.Second, "settlement re-CONFIRMED", func() (bool, error) {
		result, err := store.LatestSettlementResult(context.Background(), env.db.Pool, intent.BatchID)
		if err != nil {
			return false, err
		}
		if result != nil && result.Status == store.ResultFailed {
			t.Fatalf("settlement FAILED after reorg: %s", result.Reason)
		}
		return result != nil && result.Status == store.ResultConfirmed, nil
	})

	// The append-only stream must show the regression: initial submission,
	// mined, a reorged return to SUBMITTED with a reason, then re-inclusion and
	// final confirmation, all under monotonic revisions for one tx hash.
	history := resultHistory(t, env, intent.BatchID)
	var statuses []string
	for _, row := range history {
		statuses = append(statuses, fmt.Sprintf("%d:%s", row.Revision, row.Status))
		if !strings.EqualFold(row.TxHash, mined.TxHash) && row.Status != store.ResultFailed {
			t.Errorf("revision %d changed tx hash to %s", row.Revision, row.TxHash)
		}
	}
	t.Logf("result history: %v", statuses)
	sawReorgRegression := false
	for i, row := range history {
		if i > 0 && row.Status == store.ResultSubmitted && history[i-1].Status == store.ResultMined {
			sawReorgRegression = true
			if row.Reason == "" {
				t.Errorf("reorg regression revision %d has no reason", row.Revision)
			}
		}
	}
	if !sawReorgRegression {
		t.Errorf("no MINED->SUBMITTED reorg regression in history %v", statuses)
	}
	final := history[len(history)-1]
	if final.Status != store.ResultConfirmed {
		t.Errorf("final status %s, want CONFIRMED", final.Status)
	}

	// Rebroadcast proof: the batch must own exactly one worker transaction row
	// and its hash must be the original one. The hash covers every signed
	// field (nonce, gas, calldata), so hash identity proves the worker resent
	// the identical signed bytes rather than re-signing a replacement.
	var txRows, distinctHashes, matchingHashes int
	err = env.db.Pool.QueryRow(context.Background(),
		`SELECT count(*), count(distinct lower(tx_hash)),
			count(*) filter (where lower(tx_hash) = lower($3))
		FROM worker_txs WHERE chain_id = $1 AND ref_id = $2`,
		env.manifest.ChainID, intent.BatchID, mined.TxHash).Scan(&txRows, &distinctHashes, &matchingHashes)
	if err != nil {
		t.Fatalf("worker tx rows: %v", err)
	}
	if txRows == 0 || distinctHashes != 1 || matchingHashes != txRows {
		t.Errorf("worker txs rows=%d distinctHashes=%d matching=%d, want one row reusing %s",
			txRows, distinctHashes, matchingHashes, mined.TxHash)
	}

	// The settlement executed exactly once despite the reorg and rebroadcast.
	aliceYes, err := env.harness.PositionBalance(env.actors.Alice, market.YesTokenID)
	if err != nil {
		t.Fatalf("post alice yes: %v", err)
	}
	if got := new(big.Int).Sub(aliceYes, preAliceYes); got.Cmp(big.NewInt(6*Unit)) != 0 {
		t.Errorf("alice yes delta: got %s want %d", got, 6*Unit)
	}

	// Canonicality follows the replacement fork: the old receipt block hash is
	// no longer canonical anywhere in the indexed chain.
	var orphanBlocks int64
	if err := env.db.Pool.QueryRow(context.Background(),
		`SELECT count(*) FROM chain_blocks WHERE chain_id = $1 AND hash = $2 AND canonical`,
		env.manifest.ChainID, mined.BlockHash).Scan(&orphanBlocks); err != nil {
		t.Fatalf("orphan block query: %v", err)
	}
	if orphanBlocks != 0 {
		t.Errorf("pre-reorg block %s still canonical", mined.BlockHash)
	}
}
