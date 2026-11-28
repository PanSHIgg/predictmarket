package indexer

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"predictmarket/internal/store"
	"predictmarket/internal/testutil"
)

// waitForCheckpoint polls until the stored cursor reaches want or the deadline
// passes. Run-driven tests cannot call SyncOnce synchronously, so progress is
// observed through the committed checkpoint.
func waitForCheckpoint(t *testing.T, ctx context.Context, db *store.DB, chainID int64, scope string, want int64) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		checkpoint, err := store.GetCheckpoint(ctx, db.Pool, chainID, scope)
		requireNoError(t, err)
		if checkpoint != nil && checkpoint.BlockNumber >= want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	checkpoint, err := store.GetCheckpoint(ctx, db.Pool, chainID, scope)
	requireNoError(t, err)
	t.Fatalf("checkpoint did not reach %d within deadline: %+v", want, checkpoint)
}

// countingSource wraps a Source and counts receipt lookups so tests can assert
// how much RPC work a sync round performs.
type countingSource struct {
	Source
	mu             sync.Mutex
	receiptQueries int
}

func (c *countingSource) TransactionReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error) {
	c.mu.Lock()
	c.receiptQueries++
	c.mu.Unlock()
	return c.Source.TransactionReceipt(ctx, txHash)
}

func (c *countingSource) receiptCalls() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.receiptQueries
}

func (c *countingSource) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.receiptQueries = 0
}

// queryRecord is one finished SQL execution with the rows it returned.
type queryRecord struct {
	sql  string
	rows int64
}

// queryTracer is a pgx.QueryTracer recording every Query/QueryRow/Exec. SELECT
// row counts come from the command tag, so tests can measure how much table
// data a sync round moves rather than only counting round trips.
type queryTracer struct {
	mu      sync.Mutex
	records []queryRecord
}

type tracerSQLKey struct{}

func (tr *queryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	return context.WithValue(ctx, tracerSQLKey{}, data.SQL)
}

func (tr *queryTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	sql, _ := ctx.Value(tracerSQLKey{}).(string)
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.records = append(tr.records, queryRecord{sql: sql, rows: data.CommandTag.RowsAffected()})
}

func (tr *queryTracer) reset() {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.records = nil
}

// selectExecutions counts SELECT executions whose text mentions the given
// table; per-hash N+1 lookups show up here as one execution per hash.
func (tr *queryTracer) selectExecutions(table string) int {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	count := 0
	for _, record := range tr.records {
		if isSelect(record.sql) && strings.Contains(record.sql, table) {
			count++
		}
	}
	return count
}

// selectRows sums rows returned by SELECT executions mentioning the table,
// which is the wire-level database work independent of query shape.
func (tr *queryTracer) selectRows(table string) int64 {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	var rows int64
	for _, record := range tr.records {
		if isSelect(record.sql) && strings.Contains(record.sql, table) {
			rows += record.rows
		}
	}
	return rows
}

func isSelect(sql string) bool {
	return strings.HasPrefix(strings.ToUpper(strings.TrimSpace(sql)), "SELECT")
}

// tracerDB opens an isolated, migrated test database behind a recording
// tracer. store.Open cannot inject a tracer, so the pool is built directly;
// store.DB is intentionally just the pool wrapper.
func tracerDB(t *testing.T, chainID int64) (*store.DB, context.Context, *queryTracer) {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	databaseURL, err := testutil.IsolateDatabase(ctx, databaseURL, "predictmarket_indexer_it")
	if err != nil {
		t.Fatalf("isolate test database: %v", err)
	}
	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatalf("parse database url: %v", err)
	}
	tracer := &queryTracer{}
	poolConfig.ConnConfig.Tracer = tracer
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	db := &store.DB{Pool: pool}
	if err := db.Migrate(ctx); err != nil {
		pool.Close()
		t.Fatalf("migrate test database: %v", err)
	}
	cleanChainRows(t, ctx, db, chainID)
	t.Cleanup(func() {
		cleanChainRows(t, context.Background(), db, chainID)
		db.Close()
	})
	return db, ctx, tracer
}

// TestRunRetriesMissingHeaderAfterHeadSample is the regression test for the
// shrinking-chain race: eth_blockNumber returns a height that a reorg removes
// before the header lookup. The header read then observes a block that does
// not exist on the canonical chain. Run must treat this as a transient chain
// observation — keep the committed checkpoint, back off, and resample the
// head — instead of exiting and stranding every worker confirmation until a
// restart.
func TestRunRetriesMissingHeaderAfterHeadSample(t *testing.T) {
	const chainID = int64(910110)
	db, ctx := integrationDB(t, chainID)
	scope := "run-transient-race"

	shared, sharedTip := makeBranch(1, 3, 0x31, common.Hash{})
	replacement, _ := makeBranch(4, 5, 0xc1, sharedTip)

	source := newFakeSource()
	source.setChain(shared, 3)
	chainIndexer := mustIndexer(t, db, source, chainID, scope, 1, testAddress(0xc2))

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	runDone := make(chan error, 1)
	go func() { runDone <- chainIndexer.Run(runCtx) }()

	waitForCheckpoint(t, ctx, db, chainID, scope, 3)

	// The race observation: a stale head sample says 5 while the reorged chain
	// has already shrunk, so headers 4 and 5 do not exist. Before the fix Run
	// exits here with "block 4 not found".
	source.setChain(shared, 5)
	time.Sleep(150 * time.Millisecond)
	select {
	case err := <-runDone:
		t.Fatalf("Run exited on a transient chain observation: %v", err)
	default:
	}

	// The replacement fork appears and extends past the sampled heights. A
	// live indexer resamples the head, finds parent continuity at block 3, and
	// processes the replacement blocks without any manual restart.
	source.setChain(mergeChain(shared, replacement), 5)
	waitForCheckpoint(t, ctx, db, chainID, scope, 5)
	select {
	case err := <-runDone:
		t.Fatalf("Run exited after the chain recovered: %v", err)
	default:
	}

	for number := uint64(4); number <= 5; number++ {
		canonical, err := store.CanonicalBlockAt(ctx, db.Pool, chainID, int64(number))
		requireNoError(t, err)
		if canonical == nil || canonical.Hash != replacement[number].Hash.Hex() {
			t.Fatalf("canonical block %d=%+v, want replacement %s", number, canonical, replacement[number].Hash.Hex())
		}
	}

	cancel()
	select {
	case err := <-runDone:
		if err != nil {
			t.Fatalf("Run returned error after cancel: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop after cancel")
	}
}

// TestReceiptSweepDoesNotQueryPerHash is the regression test for the sweep
// N+1: every poll used to run one AnyReceipt query per retained tracked hash,
// so database work grew with history even when nothing needed repair. The
// sweep must batch the receipt lookup into one query and only spend RPC calls
// on hashes whose receipt is missing or non-canonical.
func TestReceiptSweepDoesNotQueryPerHash(t *testing.T) {
	const chainID = int64(910112)
	db, ctx, tracer := tracerDB(t, chainID)
	scope := "sweep-batch"

	blocks, _ := makeBranch(1, 5, 0x41, common.Hash{})
	fake := newFakeSource()
	source := &countingSource{Source: fake}
	txHashes := make([]common.Hash, 0, 5)
	for number := uint64(1); number <= 5; number++ {
		txHash := testHash(0x61, number)
		addTx(blocks, number, txHash)
		fake.setReceipt(makeReceipt(txHash, blocks[number]))
		txHashes = append(txHashes, txHash)
		requireNoError(t, store.InsertTrackedTx(ctx, db.Pool, store.TrackedTx{
			ChainID: chainID,
			TxHash:  txHash.Hex(),
			Kind:    "test",
			RefID:   "sweep-batch",
		}))
	}
	fake.setChain(blocks, 5)
	chainIndexer := mustIndexer(t, db, source, chainID, scope, 1, testAddress(0xcc))
	requireNoError(t, chainIndexer.SyncOnce(ctx))
	for _, txHash := range txHashes {
		receipt, err := store.CanonicalReceipt(ctx, db.Pool, chainID, txHash.Hex())
		requireNoError(t, err)
		if receipt == nil {
			t.Fatalf("setup receipt %s missing", txHash.Hex())
		}
	}

	// Caught-up round: no new block, nothing to repair. The whole sweep must
	// cost one batched receipt SELECT and zero receipt RPCs; before the fix it
	// cost one SELECT per tracked hash (five here, growing with history).
	tracer.reset()
	source.reset()
	requireNoError(t, chainIndexer.SyncOnce(ctx))
	if got := tracer.selectExecutions("chain_receipts"); got != 1 {
		t.Fatalf("chain_receipts SELECT executions=%d, want 1 batched query", got)
	}
	if got := source.receiptCalls(); got != 0 {
		t.Fatalf("receipt RPC calls=%d, want 0 when every receipt is canonical", got)
	}

	// A missing receipt is still repaired, and the repair must only cost the
	// RPC for the one hash that needs it rather than a lookup per hash.
	_, err := db.Pool.Exec(ctx, `DELETE FROM chain_receipts WHERE chain_id = $1 AND tx_hash = $2`, chainID, txHashes[2].Hex())
	requireNoError(t, err)
	tracer.reset()
	source.reset()
	requireNoError(t, chainIndexer.SyncOnce(ctx))
	if got := source.receiptCalls(); got != 1 {
		t.Fatalf("receipt RPC calls=%d, want 1 for the single missing receipt", got)
	}
	restored, err := store.CanonicalReceipt(ctx, db.Pool, chainID, txHashes[2].Hex())
	requireNoError(t, err)
	if restored == nil || restored.BlockHash != blocks[3].Hash.Hex() {
		t.Fatalf("swept receipt=%+v, want block 3/%s", restored, blocks[3].Hash.Hex())
	}
}

// TestProcessBlockReadsOnlyIntersectedTrackedTxs is the regression test for
// the per-block full-history scan: processBlock used to load every tracked
// transaction ever recorded just to intersect it with the block in memory.
// Block processing must intersect inside the query, so the rows read for a
// block are bounded by the block's own transactions; only the sweep keeps its
// unavoidable full scan of the tracked set.
func TestProcessBlockReadsOnlyIntersectedTrackedTxs(t *testing.T) {
	const chainID = int64(910113)
	db, ctx, tracer := tracerDB(t, chainID)
	scope := "process-intersect"

	blocks, _ := makeBranch(1, 5, 0x42, common.Hash{})
	fake := newFakeSource()
	for number := uint64(1); number <= 4; number++ {
		txHash := testHash(0x62, number)
		addTx(blocks, number, txHash)
		fake.setReceipt(makeReceipt(txHash, blocks[number]))
		requireNoError(t, store.InsertTrackedTx(ctx, db.Pool, store.TrackedTx{
			ChainID: chainID,
			TxHash:  txHash.Hex(),
			Kind:    "test",
			RefID:   "process-intersect",
		}))
	}
	// Block 5 carries only an untracked transaction: nothing in it can match.
	addTx(blocks, 5, testHash(0x63, 5))
	fake.setChain(blocks, 4)
	chainIndexer := mustIndexer(t, db, fake, chainID, scope, 1, testAddress(0xcd))
	requireNoError(t, chainIndexer.SyncOnce(ctx))

	// Processing block 5 must not move any tracked rows: the sweep's full scan
	// reads the 4 tracked rows, so any rows beyond 4 are the per-block history
	// rescan (which would double to 8 here and keep growing with history).
	tracer.reset()
	fake.setHead(5)
	requireNoError(t, chainIndexer.SyncOnce(ctx))
	if got := tracer.selectRows("tracked_txs"); got != 4 {
		t.Fatalf("tracked_txs rows read=%d, want 4 (sweep scan only); block processing must intersect inside the query", got)
	}
}

// TestSyncOnceMissingHeaderErrorIsTransient pins the classification contract:
// the vanished-height observation is retryable and the committed checkpoint is
// untouched, while a healed chain lets the very next round make progress.
func TestSyncOnceMissingHeaderErrorIsTransient(t *testing.T) {
	const chainID = int64(910114)
	db, ctx := integrationDB(t, chainID)
	scope := "sync-transient"

	shared, sharedTip := makeBranch(1, 3, 0x32, common.Hash{})
	replacement, _ := makeBranch(4, 5, 0xc3, sharedTip)

	source := newFakeSource()
	source.setChain(shared, 3)
	chainIndexer := mustIndexer(t, db, source, chainID, scope, 1, testAddress(0xc4))
	requireNoError(t, chainIndexer.SyncOnce(ctx))

	// The stale head sample overtaken by the shrinking reorg.
	source.setChain(shared, 5)
	err := chainIndexer.SyncOnce(ctx)
	if err == nil {
		t.Fatal("SyncOnce succeeded with a missing header below the sampled head")
	}
	if !isTransientChainError(err) {
		t.Fatalf("error %v is not classified as a transient chain observation", err)
	}
	checkpoint, err := store.GetCheckpoint(ctx, db.Pool, chainID, scope)
	requireNoError(t, err)
	if checkpoint == nil || checkpoint.BlockNumber != 3 {
		t.Fatalf("committed checkpoint changed to %+v, want block 3", checkpoint)
	}

	// Once the chain is consistent again the next round processes the
	// replacement fork normally — the transient path must not corrupt the
	// continuity validation or reorg recovery.
	source.setChain(mergeChain(shared, replacement), 5)
	requireNoError(t, chainIndexer.SyncOnce(ctx))
	checkpoint, err = store.GetCheckpoint(ctx, db.Pool, chainID, scope)
	requireNoError(t, err)
	if checkpoint == nil || checkpoint.BlockNumber != 5 || checkpoint.BlockHash != replacement[5].Hash.Hex() {
		t.Fatalf("checkpoint after recovery=%+v, want block 5/%s", checkpoint, replacement[5].Hash.Hex())
	}
}

// TestRunStillExitsOnPersistentError guards the classification boundary: only
// transient chain observations are retried. A persistent failure — here an
// injected eth_getLogs error — must still stop Run so the operator sees it.
func TestRunStillExitsOnPersistentError(t *testing.T) {
	const chainID = int64(910115)
	db, ctx := integrationDB(t, chainID)
	scope := "run-persistent-error"

	blocks, _ := makeBranch(1, 3, 0x33, common.Hash{})
	source := newFakeSource()
	if source.failLogs == nil {
		source.failLogs = make(map[common.Hash]bool)
	}
	source.failLogs[blocks[2].Hash] = true
	source.setChain(blocks, 3)
	chainIndexer := mustIndexer(t, db, source, chainID, scope, 1, testAddress(0xc5))

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	runDone := make(chan error, 1)
	go func() { runDone <- chainIndexer.Run(runCtx) }()
	select {
	case err := <-runDone:
		if err == nil {
			t.Fatal("Run returned nil on a persistent sync error")
		}
		if isTransientChainError(err) {
			t.Fatalf("persistent error %v misclassified as transient", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not exit on a persistent sync error")
	}
}

// TestTrackedTxsMatching covers the exported batch helper directly: only the
// intersection comes back, input case is normalized, and empty input is free.
func TestTrackedTxsMatching(t *testing.T) {
	const chainID = int64(910116)
	db, ctx := integrationDB(t, chainID)

	hashes := []common.Hash{testHash(0x71, 1), testHash(0x71, 2), testHash(0x71, 3)}
	for _, txHash := range hashes {
		requireNoError(t, store.InsertTrackedTx(ctx, db.Pool, store.TrackedTx{
			ChainID: chainID,
			TxHash:  txHash.Hex(),
			Kind:    "test",
			RefID:   "matching",
		}))
	}

	matched, err := store.TrackedTxsMatching(ctx, db.Pool, chainID,
		[]string{hashes[0].Hex(), hashes[2].Hex(), testHash(0x71, 99).Hex()})
	requireNoError(t, err)
	if len(matched) != 2 {
		t.Fatalf("matched %d rows, want exactly the 2 intersected hashes", len(matched))
	}
	seen := make(map[string]bool, len(matched))
	for _, row := range matched {
		seen[row.TxHash] = true
		if row.Kind != "test" || row.RefID != "matching" {
			t.Fatalf("row %+v lost kind/ref_id", row)
		}
	}
	if !seen[hashes[0].Hex()] || !seen[hashes[2].Hex()] {
		t.Fatalf("matched rows %+v, want %s and %s", matched, hashes[0].Hex(), hashes[2].Hex())
	}

	// Stored rows are lowercase; uppercase input must still match.
	upper, err := store.TrackedTxsMatching(ctx, db.Pool, chainID, []string{strings.ToUpper(hashes[1].Hex())})
	requireNoError(t, err)
	if len(upper) != 1 || upper[0].TxHash != hashes[1].Hex() {
		t.Fatalf("uppercase input matched %+v, want %s", upper, hashes[1].Hex())
	}

	none, err := store.TrackedTxsMatching(ctx, db.Pool, chainID, nil)
	requireNoError(t, err)
	if len(none) != 0 {
		t.Fatalf("empty input matched %d rows", len(none))
	}
}

// TestReceiptsByTxHash covers the exported batch helper directly: canonicality
// is recomputed against chain_blocks exactly like AnyReceipt, missing hashes
// are absent, and empty input is free.
func TestReceiptsByTxHash(t *testing.T) {
	const chainID = int64(910117)
	db, ctx := integrationDB(t, chainID)

	canonicalHash := testHash(0x81, 5)
	forkHash := testHash(0x81, 6)
	requireNoError(t, store.UpsertCanonicalBlock(ctx, db.Pool, chainID, 5, canonicalHash.Hex(), testHash(0x81, 4).Hex()))
	requireNoError(t, store.UpsertCanonicalBlock(ctx, db.Pool, chainID, 6, forkHash.Hex(), canonicalHash.Hex()))
	requireNoError(t, store.MarkBlockNonCanonical(ctx, db.Pool, chainID, 6, forkHash.Hex()))

	canonicalTx := testHash(0x82, 1)
	forkTx := testHash(0x82, 2)
	requireNoError(t, store.UpsertReceipt(ctx, db.Pool, store.Receipt{
		ChainID: chainID, TxHash: canonicalTx.Hex(), BlockNumber: 5, BlockHash: canonicalHash.Hex(),
		Status: 1, GasUsed: 21_000, EffectiveGasPrice: 1_000_000_000,
	}))
	requireNoError(t, store.UpsertReceipt(ctx, db.Pool, store.Receipt{
		ChainID: chainID, TxHash: forkTx.Hex(), BlockNumber: 6, BlockHash: forkHash.Hex(),
		Status: 0, GasUsed: 42_000, EffectiveGasPrice: 2_000_000_000,
	}))

	receipts, err := store.ReceiptsByTxHash(ctx, db.Pool, chainID,
		[]string{canonicalTx.Hex(), forkTx.Hex(), testHash(0x82, 99).Hex()})
	requireNoError(t, err)
	if len(receipts) != 2 {
		t.Fatalf("batch query returned %d receipts, want 2 (missing hash must be absent)", len(receipts))
	}
	canonical, ok := receipts[canonicalTx.Hex()]
	if !ok {
		t.Fatalf("canonical receipt %s missing from result", canonicalTx.Hex())
	}
	if !canonical.Canonical {
		t.Fatalf("receipt in canonical block 5 is not canonical: %+v", canonical)
	}
	if canonical.BlockNumber != 5 || canonical.Status != 1 || canonical.GasUsed != 21_000 {
		t.Fatalf("canonical receipt fields corrupted: %+v", canonical)
	}
	forked, ok := receipts[forkTx.Hex()]
	if !ok {
		t.Fatalf("non-canonical receipt %s missing from result", forkTx.Hex())
	}
	if forked.Canonical {
		t.Fatalf("receipt in non-canonical block 6 must not be canonical: %+v", forked)
	}

	none, err := store.ReceiptsByTxHash(ctx, db.Pool, chainID, nil)
	requireNoError(t, err)
	if len(none) != 0 {
		t.Fatalf("empty input returned %d receipts", len(none))
	}
}
