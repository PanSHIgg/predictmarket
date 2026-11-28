package indexer

import (
	"context"
	"io"
	"log"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"predictmarket/internal/store"
	"predictmarket/internal/testutil"
)

func integrationDB(t *testing.T, chainID int64) (*store.DB, context.Context) {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	// Isolate per package so concurrently running store/worker package tests
	// can never share chain rows with this one, whatever chain ids they pick.
	databaseURL, err := testutil.IsolateDatabase(ctx, databaseURL, "predictmarket_indexer_it")
	if err != nil {
		t.Fatalf("isolate test database: %v", err)
	}
	db, err := store.Open(ctx, databaseURL)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	cleanChainRows(t, ctx, db, chainID)
	t.Cleanup(func() {
		cleanChainRows(t, context.Background(), db, chainID)
		db.Close()
	})
	return db, ctx
}

func cleanChainRows(t *testing.T, ctx context.Context, db *store.DB, chainID int64) {
	t.Helper()
	for _, table := range []string{"chain_logs", "chain_receipts", "chain_blocks", "tracked_txs", "indexer_checkpoints"} {
		if _, err := db.Pool.Exec(ctx, "DELETE FROM "+table+" WHERE chain_id = $1", chainID); err != nil {
			t.Fatalf("clean %s: %v", table, err)
		}
	}
}

func mustIndexer(t *testing.T, db *store.DB, source Source, chainID int64, scope string, start uint64, watched ...common.Address) *Indexer {
	t.Helper()
	chainIndexer, err := New(db, source, Config{
		ChainID:          chainID,
		Scope:            scope,
		StartBlock:       start,
		PollInterval:     time.Millisecond,
		ProgressInterval: 1_000,
		WatchedAddresses: watched,
		Logger:           log.New(io.Discard, "", 0),
	})
	if err != nil {
		t.Fatalf("new indexer: %v", err)
	}
	return chainIndexer
}

func requireNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

type snapshotBlock struct {
	Number     int64
	Hash       string
	ParentHash string
	Canonical  bool
}

type snapshotLog struct {
	TxHash      string
	LogIndex    int
	BlockNumber int64
	BlockHash   string
	Address     string
	Topic0      *string
	Topic1      *string
	Topic2      *string
	Topic3      *string
	Data        string
}

type snapshotReceipt struct {
	TxHash            string
	BlockNumber       int64
	BlockHash         string
	Status            int64
	GasUsed           int64
	EffectiveGasPrice int64
}

type snapshotCheckpoint struct {
	Scope       string
	BlockNumber int64
	BlockHash   string
}

type chainSnapshot struct {
	Blocks      []snapshotBlock
	Logs        []snapshotLog
	Receipts    []snapshotReceipt
	Checkpoints []snapshotCheckpoint
}

func takeSnapshot(t *testing.T, ctx context.Context, db *store.DB, chainID int64) chainSnapshot {
	t.Helper()
	var snapshot chainSnapshot

	blockRows, err := db.Pool.Query(ctx, `SELECT number, hash, parent_hash, canonical FROM chain_blocks
		WHERE chain_id = $1 ORDER BY number, hash`, chainID)
	requireNoError(t, err)
	for blockRows.Next() {
		var row snapshotBlock
		requireNoError(t, blockRows.Scan(&row.Number, &row.Hash, &row.ParentHash, &row.Canonical))
		snapshot.Blocks = append(snapshot.Blocks, row)
	}
	requireNoError(t, blockRows.Err())
	blockRows.Close()

	logRows, err := db.Pool.Query(ctx, `SELECT tx_hash, log_index, block_number, block_hash, address,
			topic0, topic1, topic2, topic3, data
		FROM chain_logs WHERE chain_id = $1 ORDER BY tx_hash, log_index`, chainID)
	requireNoError(t, err)
	for logRows.Next() {
		var row snapshotLog
		requireNoError(t, logRows.Scan(&row.TxHash, &row.LogIndex, &row.BlockNumber, &row.BlockHash, &row.Address,
			&row.Topic0, &row.Topic1, &row.Topic2, &row.Topic3, &row.Data))
		snapshot.Logs = append(snapshot.Logs, row)
	}
	requireNoError(t, logRows.Err())
	logRows.Close()

	receiptRows, err := db.Pool.Query(ctx, `SELECT tx_hash, block_number, block_hash, status, gas_used, effective_gas_price
		FROM chain_receipts WHERE chain_id = $1 ORDER BY tx_hash`, chainID)
	requireNoError(t, err)
	for receiptRows.Next() {
		var row snapshotReceipt
		requireNoError(t, receiptRows.Scan(&row.TxHash, &row.BlockNumber, &row.BlockHash, &row.Status, &row.GasUsed, &row.EffectiveGasPrice))
		snapshot.Receipts = append(snapshot.Receipts, row)
	}
	requireNoError(t, receiptRows.Err())
	receiptRows.Close()

	checkpointRows, err := db.Pool.Query(ctx, `SELECT scope, block_number, block_hash FROM indexer_checkpoints
		WHERE chain_id = $1 ORDER BY scope`, chainID)
	requireNoError(t, err)
	for checkpointRows.Next() {
		var row snapshotCheckpoint
		requireNoError(t, checkpointRows.Scan(&row.Scope, &row.BlockNumber, &row.BlockHash))
		snapshot.Checkpoints = append(snapshot.Checkpoints, row)
	}
	requireNoError(t, checkpointRows.Err())
	checkpointRows.Close()
	return snapshot
}

func countChainRows(t *testing.T, ctx context.Context, db *store.DB, chainID int64, table string) int {
	t.Helper()
	var count int
	requireNoError(t, db.Pool.QueryRow(ctx, "SELECT count(*) FROM "+table+" WHERE chain_id = $1", chainID).Scan(&count))
	return count
}

func canonicalFlag(t *testing.T, ctx context.Context, db *store.DB, chainID int64, number uint64, hash common.Hash) bool {
	t.Helper()
	var canonical bool
	requireNoError(t, db.Pool.QueryRow(ctx, `SELECT canonical FROM chain_blocks
		WHERE chain_id = $1 AND number = $2 AND hash = $3`, chainID, int64(number), hash.Hex()).Scan(&canonical))
	return canonical
}

func TestBackfillIdempotent(t *testing.T) {
	const chainID = int64(910101)
	db, ctx := integrationDB(t, chainID)
	scope := "backfill-idempotent"
	watched := testAddress(0xaa)

	blocks, _ := makeBranch(1, 5, 0x11, common.Hash{})
	txHash := testHash(0x51, 1)
	addTx(blocks, 3, txHash)
	source := newFakeSource()
	source.setChain(blocks, 5)
	source.setLogs(blocks[3].Hash, []types.Log{makeLog(txHash, blocks[3], watched, 0, 0x01)})
	source.setReceipt(makeReceipt(txHash, blocks[3]))
	requireNoError(t, store.InsertTrackedTx(ctx, db.Pool, store.TrackedTx{
		ChainID: chainID,
		TxHash:  txHash.Hex(),
		Kind:    "test",
		RefID:   "backfill",
	}))

	firstIndexer := mustIndexer(t, db, source, chainID, scope, 1, watched)
	requireNoError(t, firstIndexer.SyncOnce(ctx))
	first := takeSnapshot(t, ctx, db, chainID)
	if len(first.Blocks) != 5 || len(first.Logs) != 1 || len(first.Receipts) != 1 {
		t.Fatalf("unexpected first snapshot sizes: blocks=%d logs=%d receipts=%d", len(first.Blocks), len(first.Logs), len(first.Receipts))
	}

	// Rewind only the cursor and replay the same range. The primary-key upserts
	// must converge to identical chain rows rather than duplicate or fork them.
	requireNoError(t, store.SetCheckpoint(ctx, db.Pool, chainID, scope, 0, common.Hash{}.Hex()))
	secondIndexer := mustIndexer(t, db, source, chainID, scope, 1, watched)
	requireNoError(t, secondIndexer.SyncOnce(ctx))
	second := takeSnapshot(t, ctx, db, chainID)
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("backfill is not idempotent\nfirst:  %+v\nsecond: %+v", first, second)
	}
}

func TestResumeFromCheckpoint(t *testing.T) {
	const chainID = int64(910102)
	db, ctx := integrationDB(t, chainID)
	scope := "resume"
	watched := testAddress(0xab)

	blocks, _ := makeBranch(1, 6, 0x12, common.Hash{})
	txHash := testHash(0x52, 1)
	addTx(blocks, 5, txHash)
	source := newFakeSource()
	source.setChain(blocks, 3)
	source.setLogs(blocks[5].Hash, []types.Log{makeLog(txHash, blocks[5], watched, 0, 0x02)})
	requireNoError(t, store.InsertTrackedTx(ctx, db.Pool, store.TrackedTx{
		ChainID: chainID,
		TxHash:  txHash.Hex(),
		Kind:    "test",
		RefID:   "resume",
	}))

	firstIndexer := mustIndexer(t, db, source, chainID, scope, 1, watched)
	requireNoError(t, firstIndexer.SyncOnce(ctx))
	checkpoint, err := store.GetCheckpoint(ctx, db.Pool, chainID, scope)
	requireNoError(t, err)
	if checkpoint == nil || checkpoint.BlockNumber != 3 || checkpoint.BlockHash != blocks[3].Hash.Hex() {
		t.Fatalf("checkpoint after interrupted sync=%+v, want block 3/%s", checkpoint, blocks[3].Hash.Hex())
	}

	// The transaction becomes visible only when the chain is extended, as on a
	// real node. A fresh indexer instance must resume at 4 rather than replaying
	// or skipping the already persisted prefix.
	source.setReceipt(makeReceipt(txHash, blocks[5]))
	source.setHead(6)
	secondIndexer := mustIndexer(t, db, source, chainID, scope, 1, watched)
	requireNoError(t, secondIndexer.SyncOnce(ctx))

	snapshot := takeSnapshot(t, ctx, db, chainID)
	if len(snapshot.Blocks) != 6 {
		t.Fatalf("block row count=%d, want 6", len(snapshot.Blocks))
	}
	for index, row := range snapshot.Blocks {
		wantNumber := int64(index + 1)
		if row.Number != wantNumber || !row.Canonical || row.Hash != blocks[uint64(wantNumber)].Hash.Hex() {
			t.Fatalf("canonical block row %d is %+v, want number %d hash %s", index, row, wantNumber, blocks[uint64(wantNumber)].Hash.Hex())
		}
	}
	if len(snapshot.Logs) != 1 || len(snapshot.Receipts) != 1 {
		t.Fatalf("log/receipt counts=%d/%d, want 1/1", len(snapshot.Logs), len(snapshot.Receipts))
	}
	if snapshot.Receipts[0].BlockHash != blocks[5].Hash.Hex() || snapshot.Receipts[0].BlockNumber != 5 {
		t.Fatalf("receipt did not resume into block 5: %+v", snapshot.Receipts[0])
	}
	checkpoint, err = store.GetCheckpoint(ctx, db.Pool, chainID, scope)
	requireNoError(t, err)
	if checkpoint == nil || checkpoint.BlockNumber != 6 || checkpoint.BlockHash != blocks[6].Hash.Hex() {
		t.Fatalf("final checkpoint=%+v, want block 6/%s", checkpoint, blocks[6].Hash.Hex())
	}
}

func TestStartupReorgRewindsAndMovesReceipt(t *testing.T) {
	const chainID = int64(910103)
	db, ctx := integrationDB(t, chainID)
	scope := "startup-reorg"
	watched := testAddress(0xac)

	shared, sharedTip := makeBranch(1, 3, 0x13, common.Hash{})
	oldFork, _ := makeBranch(4, 5, 0xa8, sharedTip)
	newFork, _ := makeBranch(4, 6, 0xb8, sharedTip)
	oldCanonical := mergeChain(shared, oldFork)
	newCanonical := mergeChain(shared, newFork)

	txMove := testHash(0x53, 1)
	txDrop := testHash(0x53, 2)
	addTx(oldCanonical, 5, txMove)
	addTx(oldCanonical, 4, txDrop)
	addTx(newCanonical, 6, txMove)

	source := newFakeSource()
	source.setChain(oldCanonical, 5)
	source.setLogs(oldCanonical[5].Hash, []types.Log{makeLog(txMove, oldCanonical[5], watched, 0, 0x03)})
	source.setLogs(oldCanonical[4].Hash, []types.Log{makeLog(txDrop, oldCanonical[4], watched, 0, 0x04)})
	source.setLogs(newCanonical[6].Hash, []types.Log{makeLog(txMove, newCanonical[6], watched, 0, 0x05)})
	source.setReceipt(makeReceipt(txMove, oldCanonical[5]))
	source.setReceipt(makeReceipt(txDrop, oldCanonical[4]))
	refIDs := []string{"move", "drop"}
	for index, txHash := range []common.Hash{txMove, txDrop} {
		requireNoError(t, store.InsertTrackedTx(ctx, db.Pool, store.TrackedTx{
			ChainID: chainID,
			TxHash:  txHash.Hex(),
			Kind:    "test",
			RefID:   refIDs[index],
		}))
	}

	firstIndexer := mustIndexer(t, db, source, chainID, scope, 1, watched)
	requireNoError(t, firstIndexer.SyncOnce(ctx))
	initialReceipt, err := store.CanonicalReceipt(ctx, db.Pool, chainID, txMove.Hex())
	requireNoError(t, err)
	if initialReceipt == nil || initialReceipt.BlockHash != oldCanonical[5].Hash.Hex() {
		t.Fatalf("initial canonical receipt=%+v, want old fork block %s", initialReceipt, oldCanonical[5].Hash.Hex())
	}

	// Replace the chain while this indexer instance is "down". Startup must
	// validate the checkpoint, walk to block 3, retire the old fork, and replay
	// the replacement fork upward.
	source.setReceipt(makeReceipt(txMove, newCanonical[6]))
	source.deleteReceipt(txDrop)
	source.setChain(newCanonical, 6)
	secondIndexer := mustIndexer(t, db, source, chainID, scope, 1, watched)
	requireNoError(t, secondIndexer.SyncOnce(ctx))

	for number := uint64(1); number <= 6; number++ {
		canonical, err := store.CanonicalBlockAt(ctx, db.Pool, chainID, int64(number))
		requireNoError(t, err)
		if canonical == nil || canonical.Hash != newCanonical[number].Hash.Hex() {
			t.Fatalf("canonical block %d=%+v, want %s", number, canonical, newCanonical[number].Hash.Hex())
		}
	}
	if canonicalFlag(t, ctx, db, chainID, 4, oldCanonical[4].Hash) {
		t.Fatal("old fork block 4 is still canonical")
	}
	if canonicalFlag(t, ctx, db, chainID, 5, oldCanonical[5].Hash) {
		t.Fatal("old fork block 5 is still canonical")
	}

	movedReceipt, err := store.CanonicalReceipt(ctx, db.Pool, chainID, txMove.Hex())
	requireNoError(t, err)
	if movedReceipt == nil || movedReceipt.BlockNumber != 6 || movedReceipt.BlockHash != newCanonical[6].Hash.Hex() {
		t.Fatalf("moved canonical receipt=%+v, want new fork block 6/%s", movedReceipt, newCanonical[6].Hash.Hex())
	}
	droppedCanonical, err := store.CanonicalReceipt(ctx, db.Pool, chainID, txDrop.Hex())
	requireNoError(t, err)
	if droppedCanonical != nil {
		t.Fatalf("dropped transaction has canonical receipt %+v", droppedCanonical)
	}
	droppedAny, err := store.AnyReceipt(ctx, db.Pool, chainID, txDrop.Hex())
	requireNoError(t, err)
	if droppedAny == nil || droppedAny.Canonical {
		t.Fatalf("dropped transaction audit receipt=%+v, want non-canonical row", droppedAny)
	}

	movedLogs, err := store.CanonicalTxLogs(ctx, db.Pool, chainID, txMove.Hex())
	requireNoError(t, err)
	if len(movedLogs) != 1 || movedLogs[0].BlockHash != newCanonical[6].Hash.Hex() {
		t.Fatalf("moved canonical logs=%+v, want one log in new fork block %s", movedLogs, newCanonical[6].Hash.Hex())
	}
	droppedLogs, err := store.CanonicalTxLogs(ctx, db.Pool, chainID, txDrop.Hex())
	requireNoError(t, err)
	if len(droppedLogs) != 0 {
		t.Fatalf("dropped transaction still has canonical logs: %+v", droppedLogs)
	}

	if got := countChainRows(t, ctx, db, chainID, "chain_blocks"); got != 8 {
		t.Fatalf("chain_blocks rows=%d, want 8 (3 shared + 2 old fork + 3 new fork)", got)
	}
	if got := countChainRows(t, ctx, db, chainID, "chain_logs"); got != 2 {
		t.Fatalf("chain_logs rows=%d, want 2", got)
	}
	checkpoint, err := store.GetCheckpoint(ctx, db.Pool, chainID, scope)
	requireNoError(t, err)
	if checkpoint == nil || checkpoint.BlockNumber != 6 || checkpoint.BlockHash != newCanonical[6].Hash.Hex() {
		t.Fatalf("checkpoint after reorg=%+v, want block 6/%s", checkpoint, newCanonical[6].Hash.Hex())
	}
}

func TestReceiptSweepBackfillsLateTrackedTransaction(t *testing.T) {
	const chainID = int64(910104)
	db, ctx := integrationDB(t, chainID)
	scope := "receipt-sweep"

	blocks, _ := makeBranch(1, 3, 0x14, common.Hash{})
	txHash := testHash(0x54, 1)
	addTx(blocks, 2, txHash)
	source := newFakeSource()
	source.setChain(blocks, 3)
	source.setReceipt(makeReceipt(txHash, blocks[2]))

	chainIndexer := mustIndexer(t, db, source, chainID, scope, 1, testAddress(0xad))
	requireNoError(t, chainIndexer.SyncOnce(ctx))
	before, err := store.AnyReceipt(ctx, db.Pool, chainID, txHash.Hex())
	requireNoError(t, err)
	if before != nil {
		t.Fatalf("receipt exists before tracking: %+v", before)
	}

	requireNoError(t, store.InsertTrackedTx(ctx, db.Pool, store.TrackedTx{
		ChainID: chainID,
		TxHash:  txHash.Hex(),
		Kind:    "test",
		RefID:   "late",
	}))
	requireNoError(t, chainIndexer.SyncOnce(ctx))
	receipt, err := store.CanonicalReceipt(ctx, db.Pool, chainID, txHash.Hex())
	requireNoError(t, err)
	if receipt == nil || receipt.BlockNumber != 2 || receipt.BlockHash != blocks[2].Hash.Hex() {
		t.Fatalf("swept receipt=%+v, want block 2/%s", receipt, blocks[2].Hash.Hex())
	}
	checkpoint, err := store.GetCheckpoint(ctx, db.Pool, chainID, scope)
	requireNoError(t, err)
	if checkpoint == nil || checkpoint.BlockNumber != 3 {
		t.Fatalf("receipt sweep changed checkpoint to %+v, want block 3", checkpoint)
	}
}

func TestLiveTipReorgIsDetected(t *testing.T) {
	const chainID = int64(910105)
	db, ctx := integrationDB(t, chainID)
	scope := "live-tip-reorg"

	shared, sharedTip := makeBranch(1, 1, 0x15, common.Hash{})
	oldFork, _ := makeBranch(2, 3, 0xa9, sharedTip)
	newFork, _ := makeBranch(2, 3, 0xb9, sharedTip)
	oldCanonical := mergeChain(shared, oldFork)
	newCanonical := mergeChain(shared, newFork)

	source := newFakeSource()
	source.setChain(oldCanonical, 3)
	chainIndexer := mustIndexer(t, db, source, chainID, scope, 1, testAddress(0xae))
	requireNoError(t, chainIndexer.SyncOnce(ctx))

	// A same-height replacement does not change eth_blockNumber. The idle-round
	// tip validation must notice the hash change even though there is no new
	// child block whose parent would expose the discontinuity.
	source.setChain(newCanonical, 3)
	requireNoError(t, chainIndexer.SyncOnce(ctx))
	for number := uint64(1); number <= 3; number++ {
		canonical, err := store.CanonicalBlockAt(ctx, db.Pool, chainID, int64(number))
		requireNoError(t, err)
		if canonical == nil || canonical.Hash != newCanonical[number].Hash.Hex() {
			t.Fatalf("canonical block %d=%+v, want %s", number, canonical, newCanonical[number].Hash.Hex())
		}
	}
	if canonicalFlag(t, ctx, db, chainID, 2, oldCanonical[2].Hash) || canonicalFlag(t, ctx, db, chainID, 3, oldCanonical[3].Hash) {
		t.Fatal("old same-height fork rows are still canonical")
	}
	checkpoint, err := store.GetCheckpoint(ctx, db.Pool, chainID, scope)
	requireNoError(t, err)
	if checkpoint == nil || checkpoint.BlockNumber != 3 || checkpoint.BlockHash != newCanonical[3].Hash.Hex() {
		t.Fatalf("checkpoint after live reorg=%+v, want block 3/%s", checkpoint, newCanonical[3].Hash.Hex())
	}
}

func TestFullRangeReorgReplaysFromDeploymentBlock(t *testing.T) {
	const chainID = int64(910106)
	db, ctx := integrationDB(t, chainID)
	scope := "full-range-reorg"

	oldCanonical, _ := makeBranch(2, 4, 0xa1, common.Hash{})
	newCanonical, _ := makeBranch(2, 4, 0xb1, common.Hash{})
	source := newFakeSource()
	source.setChain(oldCanonical, 4)
	firstIndexer := mustIndexer(t, db, source, chainID, scope, 2, testAddress(0xaf))
	requireNoError(t, firstIndexer.SyncOnce(ctx))

	// No block inside the indexed range is shared. Recovery clears the cursor
	// internally, prewrites the replacement headers, and then replays from the
	// deployment floor; the final visible cursor is the new fully processed tip.
	source.setChain(newCanonical, 4)
	secondIndexer := mustIndexer(t, db, source, chainID, scope, 2, testAddress(0xaf))
	requireNoError(t, secondIndexer.SyncOnce(ctx))
	for number := uint64(2); number <= 4; number++ {
		canonical, err := store.CanonicalBlockAt(ctx, db.Pool, chainID, int64(number))
		requireNoError(t, err)
		if canonical == nil || canonical.Hash != newCanonical[number].Hash.Hex() {
			t.Fatalf("canonical block %d=%+v, want %s", number, canonical, newCanonical[number].Hash.Hex())
		}
		if canonicalFlag(t, ctx, db, chainID, number, oldCanonical[number].Hash) {
			t.Fatalf("old full-range fork block %d is still canonical", number)
		}
	}
	checkpoint, err := store.GetCheckpoint(ctx, db.Pool, chainID, scope)
	requireNoError(t, err)
	if checkpoint == nil || checkpoint.BlockNumber != 4 || checkpoint.BlockHash != newCanonical[4].Hash.Hex() {
		t.Fatalf("checkpoint after full-range reorg=%+v, want block 4/%s", checkpoint, newCanonical[4].Hash.Hex())
	}
	if got := countChainRows(t, ctx, db, chainID, "chain_blocks"); got != 6 {
		t.Fatalf("chain_blocks rows=%d, want 6 (3 old + 3 replacement)", got)
	}
}

func TestSameHeightStaleBlockIsRetired(t *testing.T) {
	const chainID = int64(910107)
	db, ctx := integrationDB(t, chainID)
	scope := "same-height-stale-block"

	blocks, _ := makeBranch(1, 6, 0x16, common.Hash{})
	source := newFakeSource()
	source.setChain(blocks, 5)
	chainIndexer := mustIndexer(t, db, source, chainID, scope, 1, testAddress(0xb0))
	requireNoError(t, chainIndexer.SyncOnce(ctx))

	// A previously observed but unprocessed same-height candidate can remain in
	// chain_blocks after overlapping recoveries. It is outside the n-1 walk for
	// block n, so the per-block write must retire it before upserting the winner.
	staleHash := testHash(0xff, 6)
	requireNoError(t, store.UpsertCanonicalBlock(ctx, db.Pool, chainID, 6, staleHash.Hex(), blocks[5].Hash.Hex()))
	source.setHead(6)
	requireNoError(t, chainIndexer.SyncOnce(ctx))
	canonical, err := store.CanonicalBlockAt(ctx, db.Pool, chainID, 6)
	requireNoError(t, err)
	if canonical == nil || canonical.Hash != blocks[6].Hash.Hex() {
		t.Fatalf("canonical block 6=%+v, want %s", canonical, blocks[6].Hash.Hex())
	}
	if canonicalFlag(t, ctx, db, chainID, 6, staleHash) {
		t.Fatal("stale same-height block is still canonical")
	}
}

// TestOverlappingReorgRetiresUnprocessedDescendants is the regression test for
// the prewritten-header canonicality defect: replacement headers must never
// become canonical before writeBlock replays them, because validation only
// examines the processed tip and stale descendants above it would survive a
// second overlapping reorg and inflate ConfirmedTip.
func TestOverlappingReorgRetiresUnprocessedDescendants(t *testing.T) {
	const chainID = int64(910108)
	db, ctx := integrationDB(t, chainID)
	scope := "overlapping-reorg"

	shared, sharedTip := makeBranch(1, 5, 0x21, common.Hash{})
	forkA, _ := makeBranch(6, 10, 0xaa, sharedTip)
	forkB, _ := makeBranch(6, 10, 0xbb, sharedTip)
	forkC, _ := makeBranch(6, 8, 0xcc, sharedTip)
	chainA := mergeChain(shared, forkA)
	chainB := mergeChain(shared, forkB)
	chainC := mergeChain(shared, forkC)

	source := newFakeSource()
	source.setChain(chainA, 10)
	chainIndexer := mustIndexer(t, db, source, chainID, scope, 1, testAddress(0xb1))
	requireNoError(t, chainIndexer.SyncOnce(ctx))

	// Reorg to fork B, but make processing block B9 fail. The first sync round
	// reconciles and replays B6-B8, then dies mid-replay: checkpoint 8, heights
	// 9-10 of fork B observed but unprocessed.
	if source.failLogs == nil {
		source.failLogs = make(map[common.Hash]bool)
	}
	source.failLogs[chainB[9].Hash] = true
	source.setChain(chainB, 10)
	if err := chainIndexer.SyncOnce(ctx); err == nil {
		t.Fatal("expected injected logs failure at B9")
	}
	delete(source.failLogs, chainB[9].Hash)
	checkpoint, err := store.GetCheckpoint(ctx, db.Pool, chainID, scope)
	requireNoError(t, err)
	if checkpoint == nil || checkpoint.BlockNumber != 8 {
		t.Fatalf("checkpoint after partial replay=%+v, want block 8", checkpoint)
	}

	// Overlapping reorg to the shorter fork C before replay completes. The
	// walk starts at the processed tip 8 and never examines heights 9-10, so
	// any canonical row surviving above 8 is proof of the prewrite defect.
	source.setChain(chainC, 8)
	requireNoError(t, chainIndexer.SyncOnce(ctx))

	for number := uint64(6); number <= 8; number++ {
		canonical, err := store.CanonicalBlockAt(ctx, db.Pool, chainID, int64(number))
		requireNoError(t, err)
		if canonical == nil || canonical.Hash != chainC[number].Hash.Hex() {
			t.Fatalf("canonical block %d=%+v, want %s", number, canonical, chainC[number].Hash.Hex())
		}
	}
	var maxCanonical int64
	requireNoError(t, db.Pool.QueryRow(ctx,
		`SELECT COALESCE(max(number), 0) FROM chain_blocks WHERE chain_id = $1 AND canonical`, chainID).Scan(&maxCanonical))
	if maxCanonical != 8 {
		t.Fatalf("highest canonical block=%d, want 8; unprocessed descendants survived the overlapping reorg", maxCanonical)
	}
	// Rows for B9/B10 may legitimately not exist at all (they were never
	// replayed); what matters is that none of them is canonical. canonicalFlag
	// cannot express a missing row, so count directly.
	var staleCanonical int
	requireNoError(t, db.Pool.QueryRow(ctx, `SELECT count(*) FROM chain_blocks
		WHERE chain_id = $1 AND number IN (9, 10) AND canonical`, chainID).Scan(&staleCanonical))
	if staleCanonical != 0 {
		t.Fatalf("%d unprocessed replacement blocks at heights 9-10 are canonical", staleCanonical)
	}
	// ConfirmedTip derives from max(number): with the inflated tip the worker
	// would have confirmed receipts at insufficient depth.
	tip, err := store.ConfirmedTip(ctx, db.Pool, chainID, 2)
	requireNoError(t, err)
	if tip != 6 {
		t.Fatalf("confirmed tip=%d, want 6 (real tip 8 minus depth 2)", tip)
	}
	checkpoint, err = store.GetCheckpoint(ctx, db.Pool, chainID, scope)
	requireNoError(t, err)
	if checkpoint == nil || checkpoint.BlockNumber != 8 || checkpoint.BlockHash != chainC[8].Hash.Hex() {
		t.Fatalf("checkpoint after overlapping reorg=%+v, want 8/%s", checkpoint, chainC[8].Hash.Hex())
	}
}

// TestReceiptSweepRefreshesNonCanonicalRow covers the reorg race where the
// receipt lookup during block processing temporarily returns nil: an existing
// receipt row pointing at the reorged-out block must be refreshed by a later
// sweep rather than skipped forever.
func TestReceiptSweepRefreshesNonCanonicalRow(t *testing.T) {
	const chainID = int64(910109)
	db, ctx := integrationDB(t, chainID)
	scope := "sweep-refresh"

	shared, sharedTip := makeBranch(1, 5, 0x22, common.Hash{})
	forkA, _ := makeBranch(6, 7, 0xad, sharedTip)
	forkB, _ := makeBranch(6, 7, 0xbd, sharedTip)
	chainA := mergeChain(shared, forkA)
	chainB := mergeChain(shared, forkB)
	txHash := testHash(0x77, 1)
	watched := testAddress(0xb2)

	source := newFakeSource()
	chainAWithTx := copyChain(chainA)
	addTx(chainAWithTx, 7, txHash)
	source.setChain(chainAWithTx, 7)
	source.setReceipt(makeReceipt(txHash, chainAWithTx[7]))
	chainIndexer := mustIndexer(t, db, source, chainID, scope, 1, watched)
	requireNoError(t, store.InsertTrackedTx(ctx, db.Pool, store.TrackedTx{ChainID: chainID, TxHash: txHash.Hex(), Kind: "settlement", RefID: "refresh-test"}))
	requireNoError(t, chainIndexer.SyncOnce(ctx))

	// Reorg to fork B which re-includes the same transaction at height 6. The
	// first receipt lookup during B6 processing races and returns nil, so the
	// row is left pointing at reorged-out A7. Only the sweep can repair it.
	chainBWithTx := copyChain(chainB)
	addTx(chainBWithTx, 6, txHash)
	source.setChain(chainBWithTx, 7)
	source.deleteReceipt(txHash)
	requireNoError(t, chainIndexer.SyncOnce(ctx))

	stored, err := store.AnyReceipt(ctx, db.Pool, chainID, txHash.Hex())
	requireNoError(t, err)
	if stored == nil {
		t.Fatal("receipt row missing after reorg")
	}
	// Now the node catches up and serves the receipt against B6. The sweep must
	// move the existing non-canonical row even though it already exists.
	source.setReceipt(makeReceipt(txHash, chainBWithTx[6]))
	requireNoError(t, chainIndexer.SyncOnce(ctx))
	stored, err = store.AnyReceipt(ctx, db.Pool, chainID, txHash.Hex())
	requireNoError(t, err)
	if stored == nil || stored.BlockHash != chainBWithTx[6].Hash.Hex() {
		t.Fatalf("receipt after sweep=%+v, want block hash %s", stored, chainBWithTx[6].Hash.Hex())
	}
	if !stored.Canonical {
		t.Fatalf("receipt at %s is not canonical after refresh", stored.BlockHash)
	}
}
