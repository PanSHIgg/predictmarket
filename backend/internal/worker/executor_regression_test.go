package worker

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"math/big"
	"os"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"

	"predictmarket/internal/store"
	"predictmarket/internal/testutil"
)

func openWorkerRegressionDB(t *testing.T, ctx context.Context) *store.DB {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	isolated, err := testutil.IsolateDatabase(ctx, databaseURL, "predictmarket_worker_regression")
	if err != nil {
		t.Fatalf("isolate database: %v", err)
	}
	db, err := store.Open(ctx, isolated)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if _, err := db.Pool.Exec(ctx, `TRUNCATE
		chain_logs, chain_receipts, chain_blocks, tracked_txs, indexer_checkpoints,
		outbox, settlement_results, relay_requests, worker_txs, signer_states CASCADE`); err != nil {
		db.Close()
		t.Fatalf("truncate regression tables: %v", err)
	}
	return db
}

func regressionKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := crypto.HexToECDSA("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80")
	if err != nil {
		t.Fatalf("decode regression key: %v", err)
	}
	return key
}

func signRegressionTx(t *testing.T, chainID int64, key *ecdsa.PrivateKey, nonce uint64) *types.Transaction {
	t.Helper()
	unsigned := types.NewTransaction(
		nonce,
		common.HexToAddress("0x000000000000000000000000000000000000d00d"),
		big.NewInt(0),
		21_000,
		big.NewInt(1),
		[]byte{0x01},
	)
	signed, err := types.SignTx(unsigned, types.NewEIP155Signer(big.NewInt(chainID)), key)
	if err != nil {
		t.Fatalf("sign regression transaction: %v", err)
	}
	return signed
}

func regressionHash(seed byte) string {
	return crypto.Keccak256Hash([]byte("regression-block"), []byte{seed}).Hex()
}

func persistBroadcastWorkerTx(t *testing.T, ctx context.Context, db *store.DB, chainID int64, pipeline, refID string, key *ecdsa.PrivateKey, tx *types.Transaction) {
	t.Helper()
	raw, err := tx.MarshalBinary()
	if err != nil {
		t.Fatalf("encode signed transaction: %v", err)
	}
	workerTx := store.WorkerTx{
		ChainID:  chainID,
		TxHash:   tx.Hash().Hex(),
		Pipeline: pipeline,
		RefID:    refID,
		Signer:   crypto.PubkeyToAddress(key.PublicKey).Hex(),
		Nonce:    int64(tx.Nonce()),
		SignedTx: raw,
	}
	if err := store.InsertWorkerTx(ctx, db.Pool, workerTx); err != nil {
		t.Fatalf("insert worker transaction: %v", err)
	}
	if err := store.MarkWorkerTxBroadcast(ctx, db.Pool, chainID, tx.Hash().Hex()); err != nil {
		t.Fatalf("mark worker transaction broadcast: %v", err)
	}
}

func writeCanonicalRegressionBlock(t *testing.T, ctx context.Context, db *store.DB, chainID, number int64, hash string) {
	t.Helper()
	if err := store.UpsertCanonicalBlock(ctx, db.Pool, chainID, number, hash, regressionHash(byte(number+100))); err != nil {
		t.Fatalf("write canonical block %d: %v", number, err)
	}
}

func TestTerminalWritesAcceptCanonicalReceiptAtDepth(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db := openWorkerRegressionDB(t, ctx)
	defer db.Close()

	const chainID = int64(31337)
	key := regressionKey(t)
	tx := signRegressionTx(t, chainID, key, 3)
	blockHash := regressionHash(10)
	for number := int64(10); number <= 12; number++ {
		writeCanonicalRegressionBlock(t, ctx, db, chainID, number, regressionHash(byte(number)))
	}
	storedReceipt := store.Receipt{
		ChainID:           chainID,
		TxHash:            tx.Hash().Hex(),
		BlockNumber:       10,
		BlockHash:         blockHash,
		Status:            1,
		GasUsed:           21_000,
		EffectiveGasPrice: 1,
	}
	if err := store.UpsertReceipt(ctx, db.Pool, storedReceipt); err != nil {
		t.Fatalf("write receipt: %v", err)
	}
	exec := &executor{
		db:                db,
		chainID:           chainID,
		chainIDBig:        big.NewInt(chainID),
		pipeline:          pipelineSettlement,
		confirmationDepth: 2,
	}

	const batchID = "terminal-write-success"
	settlement := &settlementPipeline{db: db, executor: exec}
	if err := settlement.callbacks(batchID).OnConfirmed(ctx, tx, &storedReceipt); err != nil {
		t.Fatalf("canonical terminal settlement write failed: %v", err)
	}
	latest, err := store.LatestSettlementResult(ctx, db.Pool, batchID)
	if err != nil {
		t.Fatalf("read settlement result: %v", err)
	}
	if latest == nil || latest.Status != store.ResultConfirmed || latest.BlockHash != blockHash {
		t.Fatalf("unexpected terminal settlement result: %+v", latest)
	}

	failedTx := signRegressionTx(t, chainID, key, 4)
	failedReceipt := store.Receipt{
		ChainID:           chainID,
		TxHash:            failedTx.Hash().Hex(),
		BlockNumber:       10,
		BlockHash:         blockHash,
		Status:            0,
		GasUsed:           21_000,
		EffectiveGasPrice: 1,
	}
	if err := store.UpsertReceipt(ctx, db.Pool, failedReceipt); err != nil {
		t.Fatalf("write failed receipt: %v", err)
	}
	const failedBatchID = "terminal-revert-write-success"
	if err := settlement.callbacks(failedBatchID).OnFailed(ctx, failedTx, &failedReceipt, "reverted"); err != nil {
		t.Fatalf("canonical terminal failure write failed: %v", err)
	}
	failedLatest, err := store.LatestSettlementResult(ctx, db.Pool, failedBatchID)
	if err != nil {
		t.Fatalf("read terminal failure result: %v", err)
	}
	if failedLatest == nil || failedLatest.Status != store.ResultFailed || failedLatest.BlockHash != blockHash {
		t.Fatalf("unexpected terminal failure result: %+v", failedLatest)
	}

	const requestID = "terminal-relay-write-success"
	if err := store.InsertRelayRequest(ctx, db.Pool, store.RelayRequest{
		RequestID: requestID,
		ChainID:   chainID,
		Kind:      store.RelayKindCall,
		Owner:     common.HexToAddress("0x0000000000000000000000000000000000000a01").Hex(),
		Account:   common.HexToAddress("0x0000000000000000000000000000000000000a02").Hex(),
	}); err != nil {
		t.Fatalf("insert relay request: %v", err)
	}
	if err := store.UpdateRelayStatus(ctx, db.Pool, chainID, requestID, store.RelaySubmitted, tx.Hash().Hex(), ""); err != nil {
		t.Fatalf("seed relay submitted status: %v", err)
	}
	relay := &relayPipeline{db: db, executor: exec}
	if err := relay.callbacksForRequest(requestID).OnConfirmed(ctx, tx, &storedReceipt); err != nil {
		t.Fatalf("canonical terminal relay write failed: %v", err)
	}
	request, err := store.GetRelayRequest(ctx, db.Pool, chainID, requestID)
	if err != nil {
		t.Fatalf("read relay request: %v", err)
	}
	if request == nil || request.Status != store.RelayConfirmed {
		t.Fatalf("unexpected relay request after terminal write: %+v", request)
	}
}

// TestTerminalSettlementResultRechecksCanonicalReceipt models the race where
// the receipt observation is already stale by the time the worker writes the
// terminal fact. The write must be refused so a later poll can re-evaluate the
// canonical chain instead of freezing a mixed-fork result.
func TestTerminalSettlementResultRechecksCanonicalReceipt(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db := openWorkerRegressionDB(t, ctx)
	defer db.Close()

	const chainID = int64(31337)
	key := regressionKey(t)
	tx := signRegressionTx(t, chainID, key, 0)
	oldBlockHash := regressionHash(10)
	for number := int64(10); number <= 12; number++ {
		hash := regressionHash(byte(number))
		writeCanonicalRegressionBlock(t, ctx, db, chainID, number, hash)
	}
	if err := store.UpsertReceipt(ctx, db.Pool, store.Receipt{
		ChainID:           chainID,
		TxHash:            tx.Hash().Hex(),
		BlockNumber:       10,
		BlockHash:         oldBlockHash,
		Status:            1,
		GasUsed:           21_000,
		EffectiveGasPrice: 1,
	}); err != nil {
		t.Fatalf("write receipt: %v", err)
	}

	exec := &executor{
		db:                db,
		chainID:           chainID,
		chainIDBig:        big.NewInt(chainID),
		confirmationDepth: 2,
	}
	pipeline := &settlementPipeline{db: db, executor: exec}
	const batchID = "terminal-write-recheck"
	productionOnConfirmed := pipeline.callbacks(batchID).OnConfirmed
	callbacks := txCallbacks{
		OnConfirmed: func(ctx context.Context, tx *types.Transaction, receipt *store.Receipt) error {
			// The indexer commits the reorg after the worker's observation but
			// before the terminal write.
			for number := int64(10); number <= 12; number++ {
				if err := store.MarkBlockNonCanonical(ctx, db.Pool, chainID, number, regressionHash(byte(number))); err != nil {
					t.Fatalf("mark block %d non-canonical: %v", number, err)
				}
			}
			return productionOnConfirmed(ctx, tx, receipt)
		},
	}

	outcome, err := exec.track(ctx, tx, txStateMined, oldBlockHash, true, time.Now(), callbacks)
	if err == nil {
		t.Fatalf("terminal write unexpectedly succeeded after the observed receipt was reorged out: %+v", outcome)
	}
	latest, err := store.LatestSettlementResult(ctx, db.Pool, batchID)
	if err != nil {
		t.Fatalf("read settlement result: %v", err)
	}
	if latest != nil && latest.Status == store.ResultConfirmed {
		t.Fatalf("terminal CONFIRMED result was persisted for a non-canonical receipt: %+v", latest)
	}
}

// TestTerminalWriteSerializedWithCanonicalChainRollback reproduces the audit's
// commit-order race exactly: receipt block 20 is at depth 2 while canonical
// head is 22, terminal validation passes, and only then does a concurrent
// chain mutation commit a head rollback to 21. Without mutual exclusion the
// stale CONFIRMED revision commits after validation. With the chain-write
// advisory lock the terminal transaction must instead wait for the mutation
// and revalidate against confirmed tip 19, refusing the terminal write.
func TestTerminalWriteSerializedWithCanonicalChainRollback(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db := openWorkerRegressionDB(t, ctx)
	defer db.Close()

	const chainID = int64(31337)
	key := regressionKey(t)
	tx := signRegressionTx(t, chainID, key, 6)
	blockHash := regressionHash(20)
	for number := int64(20); number <= 22; number++ {
		writeCanonicalRegressionBlock(t, ctx, db, chainID, number, regressionHash(byte(number)))
	}
	if err := store.UpsertReceipt(ctx, db.Pool, store.Receipt{
		ChainID:           chainID,
		TxHash:            tx.Hash().Hex(),
		BlockNumber:       20,
		BlockHash:         blockHash,
		Status:            1,
		GasUsed:           21_000,
		EffectiveGasPrice: 1,
	}); err != nil {
		t.Fatalf("write receipt: %v", err)
	}

	exec := &executor{
		db:                db,
		chainID:           chainID,
		chainIDBig:        big.NewInt(chainID),
		pipeline:          pipelineSettlement,
		confirmationDepth: 2,
	}
	result := store.SettlementResultRow{
		BatchID:   "terminal-lock-race",
		Status:    store.ResultConfirmed,
		TxHash:    tx.Hash().Hex(),
		BlockHash: blockHash,
	}
	expect := terminalReceiptExpectation{TxHash: result.TxHash, BlockHash: blockHash, Failed: false}

	// The concurrent transaction models the indexer's canonical-chain write. It
	// deliberately opens first and uses the chain-write advisory key reserved
	// for this chain (the negative chain id), so a correct worker cannot enter
	// its validation/write critical section until this rollback commits.
	chainTx, err := db.Pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin concurrent chain rollback: %v", err)
	}
	defer func() { _ = chainTx.Rollback(context.Background()) }()
	if _, err := chainTx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, -chainID); err != nil {
		t.Fatalf("acquire model indexer chain-write lock: %v", err)
	}
	if _, err := chainTx.Exec(ctx, `UPDATE chain_blocks SET canonical = false
		WHERE chain_id = $1 AND number = $2 AND hash = $3`, chainID, int64(22), regressionHash(22)); err != nil {
		t.Fatalf("roll back canonical head inside model indexer transaction: %v", err)
	}

	validated := make(chan struct{})
	allowAppend := make(chan struct{})
	terminalDone := make(chan error, 1)
	go func() {
		terminalDone <- exec.writeTerminalResult(ctx, expect, func(ctx context.Context, q store.Querier, validate func() error) error {
			if err := validate(); err != nil {
				return err
			}
			close(validated)
			select {
			case <-allowAppend:
			case <-ctx.Done():
				return ctx.Err()
			}
			return store.AppendSettlementResult(ctx, q, result)
		})
	}()

	// In the vulnerable implementation validation completes while the rollback
	// is still uncommitted. In the fixed implementation validation cannot even
	// start: pg_locks shows the terminal transaction waiting for the advisory
	// lock held by the model indexer transaction. Either observation pinpoints
	// the ordering; the rollback is committed only after one of them is seen.
	validatedBeforeRollback := false
	lockWaitDetected := false
	deadline := time.Now().Add(3 * time.Second)
	for !validatedBeforeRollback && !lockWaitDetected {
		select {
		case err := <-terminalDone:
			t.Fatalf("terminal write finished before the controlled rollback commit: %v", err)
		case <-validated:
			validatedBeforeRollback = true
		default:
		}
		if !validatedBeforeRollback {
			var waiters int
			if err := db.Pool.QueryRow(ctx, `SELECT count(*) FROM pg_locks
				WHERE locktype = 'advisory' AND NOT granted
					AND database = (SELECT oid FROM pg_database WHERE datname = current_database())`).Scan(&waiters); err != nil {
				t.Fatalf("probe advisory lock waiters: %v", err)
			}
			lockWaitDetected = waiters != 0
		}
		if !validatedBeforeRollback && !lockWaitDetected {
			if time.Now().After(deadline) {
				t.Fatal("terminal write neither validated nor waited for the chain-write lock")
			}
			time.Sleep(2 * time.Millisecond)
		}
	}
	t.Logf("controlled interleaving: validated_before_rollback=%v lock_wait_detected=%v", validatedBeforeRollback, lockWaitDetected)

	if err := chainTx.Commit(ctx); err != nil {
		t.Fatalf("commit concurrent head rollback: %v", err)
	}
	close(allowAppend)

	var writeErr error
	select {
	case writeErr = <-terminalDone:
	case <-time.After(3 * time.Second):
		t.Fatal("terminal write did not finish after the chain rollback commit")
	}
	if writeErr == nil {
		latest, readErr := store.LatestSettlementResult(ctx, db.Pool, result.BatchID)
		if readErr != nil {
			t.Fatalf("read settlement result after stale terminal commit: %v", readErr)
		}
		t.Fatalf("terminal CONFIRMED committed after head rollback fell below confirmation depth; latest=%+v validated_before_rollback=%v lock_wait_detected=%v",
			latest, validatedBeforeRollback, lockWaitDetected)
	}
	if !errors.Is(writeErr, errTerminalReceiptStale) {
		t.Fatalf("terminal write error=%v, want errTerminalReceiptStale after revalidating the rolled-back head", writeErr)
	}
	latest, err := store.LatestSettlementResult(ctx, db.Pool, result.BatchID)
	if err != nil {
		t.Fatalf("read settlement result: %v", err)
	}
	if latest != nil && latest.Status == store.ResultConfirmed {
		t.Fatalf("stale terminal CONFIRMED result was persisted: %+v", latest)
	}
}

// TestTerminalRelayStatusRechecksCanonicalReceipt exercises the relay row
// terminal write path with the same observation/write reorg race.
func TestTerminalRelayStatusRechecksCanonicalReceipt(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db := openWorkerRegressionDB(t, ctx)
	defer db.Close()

	const chainID = int64(31337)
	key := regressionKey(t)
	tx := signRegressionTx(t, chainID, key, 2)
	for number := int64(10); number <= 12; number++ {
		writeCanonicalRegressionBlock(t, ctx, db, chainID, number, regressionHash(byte(number)))
	}
	if err := store.UpsertReceipt(ctx, db.Pool, store.Receipt{
		ChainID:           chainID,
		TxHash:            tx.Hash().Hex(),
		BlockNumber:       10,
		BlockHash:         regressionHash(10),
		Status:            1,
		GasUsed:           21_000,
		EffectiveGasPrice: 1,
	}); err != nil {
		t.Fatalf("write receipt: %v", err)
	}
	const requestID = "terminal-relay-write-recheck"
	if err := store.InsertRelayRequest(ctx, db.Pool, store.RelayRequest{
		RequestID: requestID,
		ChainID:   chainID,
		Kind:      store.RelayKindCall,
		Owner:     common.HexToAddress("0x0000000000000000000000000000000000000a01").Hex(),
		Account:   common.HexToAddress("0x0000000000000000000000000000000000000a02").Hex(),
	}); err != nil {
		t.Fatalf("insert relay request: %v", err)
	}
	if err := store.UpdateRelayStatus(ctx, db.Pool, chainID, requestID, store.RelaySubmitted, tx.Hash().Hex(), ""); err != nil {
		t.Fatalf("seed relay submitted status: %v", err)
	}

	exec := &executor{
		db:                db,
		chainID:           chainID,
		chainIDBig:        big.NewInt(chainID),
		pipeline:          pipelineRelay,
		confirmationDepth: 2,
	}
	pipeline := &relayPipeline{db: db, executor: exec}
	productionOnConfirmed := pipeline.callbacksForRequest(requestID).OnConfirmed
	callbacks := txCallbacks{
		OnConfirmed: func(ctx context.Context, tx *types.Transaction, receipt *store.Receipt) error {
			for number := int64(10); number <= 12; number++ {
				if err := store.MarkBlockNonCanonical(ctx, db.Pool, chainID, number, regressionHash(byte(number))); err != nil {
					t.Fatalf("mark block %d non-canonical: %v", number, err)
				}
			}
			return productionOnConfirmed(ctx, tx, receipt)
		},
	}

	outcome, err := exec.track(ctx, tx, txStateSubmitted, "", true, time.Now(), callbacks)
	if err == nil {
		t.Fatalf("terminal relay write unexpectedly succeeded after the observed receipt was reorged out: %+v", outcome)
	}
	current, err := store.GetRelayRequest(ctx, db.Pool, chainID, requestID)
	if err != nil {
		t.Fatalf("read relay request: %v", err)
	}
	if current == nil || current.Status == store.RelayConfirmed {
		t.Fatalf("terminal CONFIRMED relay status was persisted for a non-canonical receipt: %+v", current)
	}
}

// TestSettlementRepublishesMinedWhenBlockChangesInMemory covers the poll-to-
// poll re-inclusion path: the worker first publishes MINED for A in the same
// process, then the indexed receipt moves to B before either block reaches
// confirmation depth.
func TestSettlementRepublishesMinedWhenBlockChangesInMemory(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db := openWorkerRegressionDB(t, ctx)
	defer db.Close()

	const chainID = int64(31337)
	key := regressionKey(t)
	tx := signRegressionTx(t, chainID, key, 5)
	const batchID = "mined-reinclusion-in-memory"
	oldBlockHash := regressionHash(30)
	newBlockHash := regressionHash(31)
	writeCanonicalRegressionBlock(t, ctx, db, chainID, 10, oldBlockHash)
	writeCanonicalRegressionBlock(t, ctx, db, chainID, 11, regressionHash(32))
	writeReceipt := func(blockHash string) {
		t.Helper()
		if err := store.UpsertReceipt(ctx, db.Pool, store.Receipt{
			ChainID:           chainID,
			TxHash:            tx.Hash().Hex(),
			BlockNumber:       10,
			BlockHash:         blockHash,
			Status:            1,
			GasUsed:           21_000,
			EffectiveGasPrice: 1,
		}); err != nil {
			t.Fatalf("write receipt %s: %v", blockHash, err)
		}
	}
	writeReceipt(oldBlockHash)
	persistBroadcastWorkerTx(t, ctx, db, chainID, pipelineSettlement, batchID, key, tx)

	exec := &executor{
		db:                db,
		chainID:           chainID,
		chainIDBig:        big.NewInt(chainID),
		pipeline:          pipelineSettlement,
		confirmationDepth: 2,
	}
	pipeline := &settlementPipeline{db: db, executor: exec}
	runCtx, stop := context.WithCancel(ctx)
	defer stop()
	errCh := make(chan error, 1)
	go func() {
		errCh <- pipeline.processBatch(runCtx, &store.OutboxBatch{BatchID: batchID, ChainID: chainID})
	}()

	latestIsMinedAt := func(blockHash string) bool {
		latest, err := store.LatestSettlementResult(ctx, db.Pool, batchID)
		return err == nil && latest != nil && latest.Status == store.ResultMined && latest.BlockHash == blockHash
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && !latestIsMinedAt(oldBlockHash) {
		select {
		case err := <-errCh:
			t.Fatalf("processBatch exited before initial MINED: %v", err)
		default:
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !latestIsMinedAt(oldBlockHash) {
		t.Fatal("initial MINED revision was not published")
	}

	dbTx, err := db.Pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin re-inclusion write: %v", err)
	}
	if err := store.MarkBlockNonCanonical(ctx, dbTx, chainID, 10, oldBlockHash); err != nil {
		t.Fatalf("retire old block: %v", err)
	}
	if err := store.UpsertCanonicalBlock(ctx, dbTx, chainID, 10, newBlockHash, regressionHash(33)); err != nil {
		t.Fatalf("write replacement block: %v", err)
	}
	if err := store.UpsertReceipt(ctx, dbTx, store.Receipt{
		ChainID:           chainID,
		TxHash:            tx.Hash().Hex(),
		BlockNumber:       10,
		BlockHash:         newBlockHash,
		Status:            1,
		GasUsed:           21_000,
		EffectiveGasPrice: 1,
	}); err != nil {
		t.Fatalf("move receipt to replacement block: %v", err)
	}
	if err := dbTx.Commit(ctx); err != nil {
		t.Fatalf("commit re-inclusion write: %v", err)
	}

	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && !latestIsMinedAt(newBlockHash) {
		select {
		case err := <-errCh:
			t.Fatalf("processBatch exited before replacement MINED: %v", err)
		default:
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !latestIsMinedAt(newBlockHash) {
		latest, err := store.LatestSettlementResult(ctx, db.Pool, batchID)
		if err != nil {
			t.Fatalf("read final settlement result: %v", err)
		}
		t.Fatalf("worker did not republish MINED for re-inclusion block %s; latest=%+v", newBlockHash, latest)
	}
}

// TestSettlementRecoveryRepublishesMinedWhenBlockChanges seeds the durable
// state exactly as a crash recovery would find it: MINED was already published
// for fork block A, while the indexed canonical receipt is now in block B but
// still below confirmation depth. Recovery must emit a fresh MINED revision
// carrying B rather than keeping the stale A forever.
func TestSettlementRecoveryRepublishesMinedWhenBlockChanges(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db := openWorkerRegressionDB(t, ctx)
	defer db.Close()

	const chainID = int64(31337)
	key := regressionKey(t)
	tx := signRegressionTx(t, chainID, key, 1)
	const batchID = "mined-reinclusion-recovery"
	oldBlockHash := regressionHash(20)
	newBlockHash := regressionHash(21)
	writeCanonicalRegressionBlock(t, ctx, db, chainID, 10, newBlockHash)
	writeCanonicalRegressionBlock(t, ctx, db, chainID, 11, regressionHash(22))
	if err := store.UpsertReceipt(ctx, db.Pool, store.Receipt{
		ChainID:           chainID,
		TxHash:            tx.Hash().Hex(),
		BlockNumber:       10,
		BlockHash:         newBlockHash,
		Status:            1,
		GasUsed:           21_000,
		EffectiveGasPrice: 1,
	}); err != nil {
		t.Fatalf("write receipt: %v", err)
	}
	if err := store.AppendSettlementResult(ctx, db.Pool, store.SettlementResultRow{
		BatchID:   batchID,
		Status:    store.ResultMined,
		TxHash:    tx.Hash().Hex(),
		BlockHash: oldBlockHash,
	}); err != nil {
		t.Fatalf("seed mined result: %v", err)
	}
	persistBroadcastWorkerTx(t, ctx, db, chainID, pipelineSettlement, batchID, key, tx)

	exec := &executor{
		db:                db,
		chainID:           chainID,
		chainIDBig:        big.NewInt(chainID),
		pipeline:          pipelineSettlement,
		confirmationDepth: 2,
	}
	pipeline := &settlementPipeline{db: db, executor: exec}
	runCtx, stop := context.WithCancel(ctx)
	errCh := make(chan error, 1)
	go func() {
		errCh <- pipeline.processBatch(runCtx, &store.OutboxBatch{BatchID: batchID, ChainID: chainID})
	}()

	deadline := time.Now().Add(2 * time.Second)
	republished := false
	for time.Now().Before(deadline) && !republished {
		select {
		case err := <-errCh:
			stop()
			t.Fatalf("processBatch exited before republishing MINED: %v", err)
		default:
		}
		latest, err := store.LatestSettlementResult(ctx, db.Pool, batchID)
		if err != nil {
			stop()
			t.Fatalf("read latest settlement result: %v", err)
		}
		republished = latest != nil && latest.Status == store.ResultMined && latest.BlockHash == newBlockHash
		if !republished {
			time.Sleep(20 * time.Millisecond)
		}
	}
	stop()
	if !republished {
		latest, err := store.LatestSettlementResult(ctx, db.Pool, batchID)
		if err != nil {
			t.Fatalf("read final settlement result: %v", err)
		}
		t.Fatalf("recovery did not republish MINED for re-inclusion block %s; latest=%+v", newBlockHash, latest)
	}
}
