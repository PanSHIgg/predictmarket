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

// receiptRaceSource reproduces the opposite reorg observation order from the
// missing-header race: the header read returns fork A, then the transaction is
// re-included in fork B before the receipt lookup. The swap is armed exactly
// once so the next indexer round observes a consistent replacement chain.
type receiptRaceSource struct {
	*fakeSource
	mu                 sync.Mutex
	armed              bool
	raceBlock          uint64
	replacement        map[uint64]Header
	replacementHead    uint64
	replacementReceipt *types.Receipt
}

func (r *receiptRaceSource) HeaderByNumber(ctx context.Context, number uint64) (*Header, error) {
	header, err := r.fakeSource.HeaderByNumber(ctx, number)
	if err != nil || header == nil || number != r.raceBlock {
		return header, err
	}
	r.mu.Lock()
	if r.armed {
		r.armed = false
		r.fakeSource.setChain(r.replacement, r.replacementHead)
		r.fakeSource.setReceipt(r.replacementReceipt)
	}
	r.mu.Unlock()
	return header, nil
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

// selectRowsMentioningAny sums rows for SELECTs that mention at least one of
// the tables, counting each query once even when it joins several of them.
// That is the accurate wire-cost metric for an anti-join between tracked rows
// and their receipts.
func (tr *queryTracer) selectRowsMentioningAny(tables ...string) int64 {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	var rows int64
	for _, record := range tr.records {
		if !isSelect(record.sql) {
			continue
		}
		for _, table := range tables {
			if strings.Contains(record.sql, table) {
				rows += record.rows
				break
			}
		}
	}
	return rows
}

// maxSelectRows returns the largest row count produced by one SELECT mentioning
// the table. Batch-size regressions are visible here even when the total row
// count is correct.
func (tr *queryTracer) maxSelectRows(table string) int64 {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	var largest int64
	for _, record := range tr.records {
		if isSelect(record.sql) && strings.Contains(record.sql, table) && record.rows > largest {
			largest = record.rows
		}
	}
	return largest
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

// requireWaitsForChainWriteLock proves that an indexer write operation enters
// the per-chain advisory critical section. The test transaction holds the raw
// negative-chain-ID lock key independently of the production helper. A correct
// operation must appear in pg_locks as an ungranted waiter and must not finish
// until the external transaction commits.
func requireWaitsForChainWriteLock(t *testing.T, ctx context.Context, db *store.DB, chainID int64, operation func() error) {
	t.Helper()
	lockTx, err := db.Pool.Begin(ctx)
	requireNoError(t, err)
	defer func() { _ = lockTx.Rollback(context.Background()) }()
	_, err = lockTx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, -chainID)
	requireNoError(t, err)

	done := make(chan error, 1)
	go func() { done <- operation() }()
	deadline := time.Now().Add(3 * time.Second)
	for {
		select {
		case err := <-done:
			t.Fatalf("chain write finished while the external chain-write lock was held: %v", err)
		default:
		}
		var waiters int
		requireNoError(t, db.Pool.QueryRow(ctx, `SELECT count(*) FROM pg_locks
			WHERE locktype = 'advisory' AND NOT granted
				AND database = (SELECT oid FROM pg_database WHERE datname = current_database())`).Scan(&waiters))
		if waiters != 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("chain write did not wait for the external chain-write lock")
		}
		time.Sleep(2 * time.Millisecond)
	}
	requireNoError(t, lockTx.Commit(ctx))
	select {
	case err := <-done:
		requireNoError(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("chain write did not finish after the external chain-write lock was released")
	}
}

// TestIndexerWriteTransactionsTakeChainWriteLock pins the indexer side of the
// terminal-write mutual exclusion contract. The worker regression proves the
// worker waits on the same key; these operation-level checks prove every
// production indexer write that can invalidate a validated chain fact actually
// participates in that critical section.
func TestIndexerWriteTransactionsTakeChainWriteLock(t *testing.T) {
	t.Run("write block", func(t *testing.T) {
		const chainID = int64(910120)
		db, ctx := integrationDB(t, chainID)
		scope := "write-block-chain-lock"
		source := newFakeSource()
		chainIndexer := mustIndexer(t, db, source, chainID, scope, 1, testAddress(0xd0))
		header := Header{Number: 1, Hash: testHash(0xa1, 1), ParentHash: common.Hash{}}

		requireWaitsForChainWriteLock(t, ctx, db, chainID, func() error {
			return chainIndexer.writeBlock(ctx, &header, nil, nil)
		})
		canonical, err := store.CanonicalBlockAt(ctx, db.Pool, chainID, 1)
		requireNoError(t, err)
		if canonical == nil || canonical.Hash != header.Hash.Hex() {
			t.Fatalf("canonical block after locked write=%+v, want %s", canonical, header.Hash.Hex())
		}
	})

	t.Run("reconcile", func(t *testing.T) {
		const chainID = int64(910121)
		db, ctx := integrationDB(t, chainID)
		scope := "reconcile-chain-lock"
		blocks, _ := makeBranch(1, 3, 0xa2, common.Hash{})
		for number := uint64(1); number <= 3; number++ {
			requireNoError(t, store.UpsertCanonicalBlock(ctx, db.Pool, chainID, int64(number), blocks[number].Hash.Hex(), blocks[number].ParentHash.Hex()))
		}
		// The node's canonical chain is now shorter: height 3 disappeared while
		// heights 1 and 2 still match, so reconcile has exactly one row to retire.
		shorter := map[uint64]Header{1: blocks[1], 2: blocks[2]}
		source := newFakeSource()
		source.setChain(shorter, 2)
		chainIndexer := mustIndexer(t, db, source, chainID, scope, 1, testAddress(0xd1))

		var restart uint64
		var depth int
		requireWaitsForChainWriteLock(t, ctx, db, chainID, func() error {
			var err error
			restart, depth, err = chainIndexer.reconcile(ctx, 3)
			return err
		})
		if restart != 3 || depth != 1 {
			t.Fatalf("reconcile result restart=%d depth=%d, want 3/1", restart, depth)
		}
		retired, err := store.CanonicalBlockAt(ctx, db.Pool, chainID, 3)
		requireNoError(t, err)
		if retired != nil {
			t.Fatalf("block 3 is still canonical after locked reconcile: %+v", retired)
		}
	})

	t.Run("receipt sweep", func(t *testing.T) {
		const chainID = int64(910122)
		db, ctx := integrationDB(t, chainID)
		source := newFakeSource()
		chainIndexer := mustIndexer(t, db, source, chainID, "sweep-chain-lock", 1, testAddress(0xd2))
		txHash := testHash(0xa3, 1)
		row := store.Receipt{
			ChainID:           chainID,
			TxHash:            txHash.Hex(),
			BlockNumber:       1,
			BlockHash:         testHash(0xa3, 2).Hex(),
			Status:            1,
			GasUsed:           21_000,
			EffectiveGasPrice: 1_000_000_000,
		}

		requireWaitsForChainWriteLock(t, ctx, db, chainID, func() error {
			return chainIndexer.writeSweptReceipts(ctx, []store.Receipt{row})
		})
		stored, err := store.AnyReceipt(ctx, db.Pool, chainID, txHash.Hex())
		requireNoError(t, err)
		if stored == nil || stored.BlockHash != row.BlockHash {
			t.Fatalf("receipt after locked sweep write=%+v, want block hash %s", stored, row.BlockHash)
		}
	})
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

// walkRaceSource reproduces a reorg landing in the middle of planReorg's
// downward walk: height 4 is read from the replacement fork, then block 3 is
// corrupted before its own read. The two answers cannot belong to one canonical
// chain, exactly what a reorg or a load-balanced pair of nodes at different
// reorg stages can produce across separate RPC reads. The swap happens exactly
// once so a test can distinguish the transient round from the later healed chain.
type walkRaceSource struct {
	*fakeSource
	mu          sync.Mutex
	armed       bool
	triggered   bool
	corruptedAt map[uint64]Header
	corruptHead uint64
}

func (s *walkRaceSource) HeaderByNumber(ctx context.Context, number uint64) (*Header, error) {
	header, err := s.fakeSource.HeaderByNumber(ctx, number)
	if err != nil || header == nil || number != 4 {
		return header, err
	}
	s.mu.Lock()
	if s.armed && !s.triggered {
		s.triggered = true
		s.fakeSource.setChain(s.corruptedAt, s.corruptHead)
	}
	s.mu.Unlock()
	return header, nil
}

func (s *walkRaceSource) arm() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.armed = true
}

func (s *walkRaceSource) wasTriggered() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.triggered
}

// TestRunRetriesMidWalkReorgObservation is the regression test for a reorg
// that lands after reconcile has read replacement block 4 but before it reads
// block 3. That inconsistency is discovered before any database write, so Run
// must abandon only the round, back off, and resample; exiting strands every
// worker confirmation until an operator happens to restart the indexer.
func TestRunRetriesMidWalkReorgObservation(t *testing.T) {
	const chainID = int64(910124)
	db, ctx := integrationDB(t, chainID)
	scope := "run-walk-transient-race"

	shared, sharedTip := makeBranch(1, 3, 0x34, common.Hash{})
	forkA, _ := makeBranch(4, 5, 0xa5, sharedTip)
	forkB, _ := makeBranch(4, 5, 0xb5, sharedTip)
	oldCanonical := mergeChain(shared, forkA)
	newCanonical := mergeChain(shared, forkB)
	corrupted := copyChain(newCanonical)
	corrupted3 := corrupted[3]
	corrupted3.Hash = testHash(0x99, 3)
	corrupted[3] = corrupted3

	fake := newFakeSource()
	fake.setChain(oldCanonical, 5)
	source := &walkRaceSource{
		fakeSource:  fake,
		corruptedAt: corrupted,
		corruptHead: 5,
	}
	chainIndexer := mustIndexer(t, db, source, chainID, scope, 1, testAddress(0xd3))

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	runDone := make(chan error, 1)
	go func() { runDone <- chainIndexer.Run(runCtx) }()

	waitForCheckpoint(t, ctx, db, chainID, scope, 5)

	// A caught-up indexer never reads height 4, so arming before installing
	// the replacement cannot fire early: the first armed height-4 read is the
	// downward reconcile walk triggered by the fork-B tip mismatch.
	source.arm()
	source.setChain(newCanonical, 5)

	deadline := time.Now().Add(2 * time.Second)
	for !source.wasTriggered() {
		select {
		case err := <-runDone:
			t.Fatalf("Run exited before the mid-walk race even triggered: %v", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("mid-walk race did not trigger")
		}
		time.Sleep(time.Millisecond)
	}

	// Before the fix the inconsistent parent observation is a plain error and
	// Run sends it on runDone here. A transient classification instead keeps
	// retrying while the chain is still corrupted.
	select {
	case err := <-runDone:
		t.Fatalf("Run exited on a transient mid-walk chain observation: %v", err)
	case <-time.After(150 * time.Millisecond):
	}

	// Healing the same replacement fork must be enough: the next consistent
	// round walks to ancestor 3, retires fork A, and replays fork B without a
	// process restart.
	source.setChain(newCanonical, 5)
	deadline = time.Now().Add(5 * time.Second)
	for {
		select {
		case err := <-runDone:
			t.Fatalf("Run exited while recovering from the mid-walk race: %v", err)
		default:
		}
		checkpoint, err := store.GetCheckpoint(ctx, db.Pool, chainID, scope)
		requireNoError(t, err)
		if checkpoint != nil && checkpoint.BlockNumber == 5 && checkpoint.BlockHash == forkB[5].Hash.Hex() {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("checkpoint did not recover to fork-B block 5 within deadline: %+v", checkpoint)
		}
		time.Sleep(5 * time.Millisecond)
	}

	for number := uint64(4); number <= 5; number++ {
		canonical, err := store.CanonicalBlockAt(ctx, db.Pool, chainID, int64(number))
		requireNoError(t, err)
		if canonical == nil || canonical.Hash != forkB[number].Hash.Hex() {
			t.Fatalf("canonical block %d=%+v, want replacement %s", number, canonical, forkB[number].Hash.Hex())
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

// TestRunRetriesReceiptHeaderMismatchRace is the regression test for the
// reverse reorg observation order: the header read returns fork-A block N,
// then the transaction is re-included in fork-B block N before the receipt
// lookup. The mismatch means the round's chain observations are inconsistent,
// so Run must discard the round as transient and resample rather than exit.
func TestRunRetriesReceiptHeaderMismatchRace(t *testing.T) {
	const chainID = int64(910111)
	db, ctx := integrationDB(t, chainID)
	scope := "run-receipt-header-race"

	forkA, _ := makeBranch(1, 1, 0x51, common.Hash{})
	forkB, _ := makeBranch(1, 1, 0xb1, common.Hash{})
	txHash := testHash(0x52, 1)
	addTx(forkA, 1, txHash)
	addTx(forkB, 1, txHash)

	fake := newFakeSource()
	fake.setChain(forkA, 1)
	fake.setReceipt(makeReceipt(txHash, forkA[1]))
	requireNoError(t, store.InsertTrackedTx(ctx, db.Pool, store.TrackedTx{
		ChainID: chainID,
		TxHash:  txHash.Hex(),
		Kind:    "test",
		RefID:   "receipt-header-race",
	}))
	source := &receiptRaceSource{
		fakeSource:         fake,
		armed:              true,
		raceBlock:          1,
		replacement:        forkB,
		replacementHead:    1,
		replacementReceipt: makeReceipt(txHash, forkB[1]),
	}
	chainIndexer := mustIndexer(t, db, source, chainID, scope, 1, testAddress(0xc6))

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	runDone := make(chan error, 1)
	go func() { runDone <- chainIndexer.Run(runCtx) }()

	// Before the fix the block-hash mismatch is a plain error and Run sends it
	// on runDone almost immediately. After the fix the first round is discarded
	// and the already-installed replacement fork is indexed on a later round.
	deadline := time.Now().Add(5 * time.Second)
	for {
		select {
		case err := <-runDone:
			t.Fatalf("Run exited on a transient receipt/header race: %v", err)
		default:
		}
		checkpoint, err := store.GetCheckpoint(ctx, db.Pool, chainID, scope)
		requireNoError(t, err)
		if checkpoint != nil && checkpoint.BlockNumber >= 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("replacement fork was not indexed after the transient receipt/header race")
		}
		time.Sleep(5 * time.Millisecond)
	}

	checkpoint, err := store.GetCheckpoint(ctx, db.Pool, chainID, scope)
	requireNoError(t, err)
	if checkpoint == nil || checkpoint.BlockHash != forkB[1].Hash.Hex() {
		t.Fatalf("checkpoint after race recovery=%+v, want fork-B block %s", checkpoint, forkB[1].Hash.Hex())
	}
	receipt, err := store.CanonicalReceipt(ctx, db.Pool, chainID, txHash.Hex())
	requireNoError(t, err)
	if receipt == nil || receipt.BlockHash != forkB[1].Hash.Hex() {
		t.Fatalf("canonical receipt after race recovery=%+v, want fork-B block %s", receipt, forkB[1].Hash.Hex())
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
// sweep must keep receipt filtering batched in SQL and only spend RPC calls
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

// TestReceiptSweepTransfersOnlyUnresolvedTrackedTxs is the regression test for
// the sweep's retained-history scaling problem: even when every round trip is
// batched, canonical receipts must not be transferred back to the indexer just
// to be discarded. SQL must return only tracked hashes whose receipt is
// missing or non-canonical, while the repair semantics for those hashes stay
// unchanged.
func TestReceiptSweepTransfersOnlyUnresolvedTrackedTxs(t *testing.T) {
	const chainID = int64(910118)
	db, ctx, tracer := tracerDB(t, chainID)
	scope := "sweep-unresolved-only"

	blocks, _ := makeBranch(1, 6, 0x43, common.Hash{})
	fake := newFakeSource()
	source := &countingSource{Source: fake}
	for number := uint64(1); number <= 6; number++ {
		txHash := testHash(0x64, number)
		addTx(blocks, number, txHash)
		fake.setReceipt(makeReceipt(txHash, blocks[number]))
		requireNoError(t, store.InsertTrackedTx(ctx, db.Pool, store.TrackedTx{
			ChainID: chainID,
			TxHash:  txHash.Hex(),
			Kind:    "test",
			RefID:   "sweep-unresolved-canonical",
		}))
	}

	// These two transactions are included in block 6 but are not tracked until
	// after that block has been processed, the ordering gap the sweep exists to
	// repair. One will have no stored receipt; the other will point at a fork.
	missingTx := testHash(0x65, 1)
	movedTx := testHash(0x65, 2)
	addTx(blocks, 6, missingTx)
	addTx(blocks, 6, movedTx)
	fake.setReceipt(makeReceipt(missingTx, blocks[6]))
	fake.setReceipt(makeReceipt(movedTx, blocks[6]))

	fake.setChain(blocks, 6)
	chainIndexer := mustIndexer(t, db, source, chainID, scope, 1, testAddress(0xce))
	requireNoError(t, chainIndexer.SyncOnce(ctx))

	for _, txHash := range []common.Hash{missingTx, movedTx} {
		requireNoError(t, store.InsertTrackedTx(ctx, db.Pool, store.TrackedTx{
			ChainID: chainID,
			TxHash:  txHash.Hex(),
			Kind:    "test",
			RefID:   "sweep-unresolved-late",
		}))
	}
	forkHash := testHash(0x66, 8)
	requireNoError(t, store.UpsertCanonicalBlock(ctx, db.Pool, chainID, 8, forkHash.Hex(), blocks[6].Hash.Hex()))
	requireNoError(t, store.MarkBlockNonCanonical(ctx, db.Pool, chainID, 8, forkHash.Hex()))
	requireNoError(t, store.UpsertReceipt(ctx, db.Pool, store.Receipt{
		ChainID:           chainID,
		TxHash:            movedTx.Hex(),
		BlockNumber:       8,
		BlockHash:         forkHash.Hex(),
		Status:            1,
		GasUsed:           21_000,
		EffectiveGasPrice: 1_000_000_000,
	}))

	tracer.reset()
	source.reset()
	requireNoError(t, chainIndexer.SyncOnce(ctx))
	wireRows := tracer.selectRowsMentioningAny("tracked_txs", "chain_receipts")
	if wireRows != 2 {
		t.Fatalf("tracked/receipt rows transferred=%d, want exactly the 2 unresolved rows rather than all 8 retained tracked rows plus their receipts", wireRows)
	}
	if got := source.receiptCalls(); got != 2 {
		t.Fatalf("receipt RPC calls=%d, want 2 (missing and non-canonical only)", got)
	}
	for _, txHash := range []common.Hash{missingTx, movedTx} {
		receipt, err := store.CanonicalReceipt(ctx, db.Pool, chainID, txHash.Hex())
		requireNoError(t, err)
		if receipt == nil || receipt.BlockNumber != 6 || receipt.BlockHash != blocks[6].Hash.Hex() {
			t.Fatalf("swept receipt %s=%+v, want canonical block 6/%s", txHash.Hex(), receipt, blocks[6].Hash.Hex())
		}
	}
}

// TestReceiptSweepBatchesLargeUnresolvedSet pins the large-set half of the
// sweep design: when many receipts genuinely need repair, neither the keyset
// read nor the write critical section may become one unbounded batch. The 501
// unresolved rows here require two keyset batches capped at 500 rows while
// every row is still repaired in the same polling round.
func TestReceiptSweepBatchesLargeUnresolvedSet(t *testing.T) {
	const chainID = int64(910123)
	db, ctx, tracer := tracerDB(t, chainID)
	scope := "sweep-large-unresolved"

	blocks, _ := makeBranch(1, 1, 0x44, common.Hash{})
	fake := newFakeSource()
	source := &countingSource{Source: fake}
	fake.setChain(blocks, 1)
	chainIndexer := mustIndexer(t, db, source, chainID, scope, 1, testAddress(0xcf))
	requireNoError(t, chainIndexer.SyncOnce(ctx))

	const total = receiptSweepBatchSize + 1
	txHashes := make([]string, 0, total)
	for number := 1; number <= total; number++ {
		txHash := testHash(0x93, uint64(number))
		txHashes = append(txHashes, txHash.Hex())
		fake.setReceipt(makeReceipt(txHash, blocks[1]))
	}
	_, err := db.Pool.Exec(ctx, `INSERT INTO tracked_txs (chain_id, tx_hash, kind, ref_id)
		SELECT $1, unnest($2::text[]), 'test', 'sweep-large-unresolved'`, chainID, txHashes)
	requireNoError(t, err)

	tracer.reset()
	source.reset()
	requireNoError(t, chainIndexer.SyncOnce(ctx))
	if got := tracer.selectExecutions("tracked_txs"); got != 2 {
		t.Fatalf("tracked_txs unresolved SELECT executions=%d, want 2 keyset batches", got)
	}
	if got := tracer.maxSelectRows("tracked_txs"); got != receiptSweepBatchSize {
		t.Fatalf("largest tracked_txs batch=%d rows, want at most %d", got, receiptSweepBatchSize)
	}
	if got := source.receiptCalls(); got != total {
		t.Fatalf("receipt RPC calls=%d, want %d unresolved lookups", got, total)
	}
	var canonicalCount int
	requireNoError(t, db.Pool.QueryRow(ctx, `SELECT count(*)
		FROM chain_receipts r
		JOIN chain_blocks b ON b.chain_id = r.chain_id AND b.number = r.block_number AND b.hash = r.block_hash
		WHERE r.chain_id = $1 AND b.canonical`, chainID).Scan(&canonicalCount))
	if canonicalCount != total {
		t.Fatalf("canonical repaired receipts=%d, want %d", canonicalCount, total)
	}
}

// TestProcessBlockReadsOnlyIntersectedTrackedTxs is the regression test for
// the per-block full-history scan: processBlock used to load every tracked
// transaction ever recorded just to intersect it with the block in memory.
// Block processing must intersect inside the query, so the rows read for a
// block are bounded by the block's own transactions; the sweep must likewise
// filter canonical history before rows reach the wire.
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

	// Processing block 5 must not move any tracked rows. The sweep also filters
	// canonical receipts inside SQL, so once every receipt is canonical no
	// tracked history rows should come back over the wire at all.
	tracer.reset()
	fake.setHead(5)
	requireNoError(t, chainIndexer.SyncOnce(ctx))
	if got := tracer.selectRows("tracked_txs"); got != 0 {
		t.Fatalf("tracked_txs rows read=%d, want 0; neither block processing nor the idle sweep may transfer retained history", got)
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

// TestTrackedTxsNeedingReceiptFiltersAndPaginates covers the sweep anti-join
// helper directly: canonical rows stay inside the database, missing and
// non-canonical rows come back in keyset order, and a receipt moved onto a
// canonical block stops being returned without any stored canonicality flag.
func TestTrackedTxsNeedingReceiptFiltersAndPaginates(t *testing.T) {
	const chainID = int64(910119)
	db, ctx := integrationDB(t, chainID)

	canonicalHash := testHash(0x91, 5)
	forkHash := testHash(0x91, 6)
	requireNoError(t, store.UpsertCanonicalBlock(ctx, db.Pool, chainID, 5, canonicalHash.Hex(), testHash(0x91, 4).Hex()))
	requireNoError(t, store.UpsertCanonicalBlock(ctx, db.Pool, chainID, 6, forkHash.Hex(), canonicalHash.Hex()))
	requireNoError(t, store.MarkBlockNonCanonical(ctx, db.Pool, chainID, 6, forkHash.Hex()))

	// Numeric order is also lexicographic order for these fixed-width hashes.
	// Rows 1 and 3 are canonical; rows 2 and 5 are missing; row 4 is forked.
	hashes := []common.Hash{
		testHash(0x92, 1),
		testHash(0x92, 2),
		testHash(0x92, 3),
		testHash(0x92, 4),
		testHash(0x92, 5),
	}
	for index, txHash := range hashes {
		requireNoError(t, store.InsertTrackedTx(ctx, db.Pool, store.TrackedTx{
			ChainID: chainID,
			TxHash:  txHash.Hex(),
			Kind:    "test",
			RefID:   "needing-receipt",
		}))
		if index == 0 || index == 2 {
			requireNoError(t, store.UpsertReceipt(ctx, db.Pool, store.Receipt{
				ChainID: chainID, TxHash: txHash.Hex(), BlockNumber: 5, BlockHash: canonicalHash.Hex(),
				Status: 1, GasUsed: 21_000, EffectiveGasPrice: 1_000_000_000,
			}))
		}
	}
	requireNoError(t, store.UpsertReceipt(ctx, db.Pool, store.Receipt{
		ChainID: chainID, TxHash: hashes[3].Hex(), BlockNumber: 6, BlockHash: forkHash.Hex(),
		Status: 1, GasUsed: 21_000, EffectiveGasPrice: 1_000_000_000,
	}))

	first, err := store.TrackedTxsNeedingReceipt(ctx, db.Pool, chainID, "", 2)
	requireNoError(t, err)
	if len(first) != 2 || first[0].TxHash != hashes[1].Hex() || first[1].TxHash != hashes[3].Hex() {
		t.Fatalf("first unresolved batch=%+v, want missing row 2 then non-canonical row 4", first)
	}
	if first[0].Kind != "test" || first[0].RefID != "needing-receipt" {
		t.Fatalf("unresolved row lost kind/ref_id: %+v", first[0])
	}
	second, err := store.TrackedTxsNeedingReceipt(ctx, db.Pool, chainID, first[len(first)-1].TxHash, 2)
	requireNoError(t, err)
	if len(second) != 1 || second[0].TxHash != hashes[4].Hex() {
		t.Fatalf("second unresolved batch=%+v, want missing row 5", second)
	}

	// Canonicality is live: moving row 4's receipt to the canonical block makes
	// it disappear from later batches without updating any flag on the receipt.
	requireNoError(t, store.UpsertReceipt(ctx, db.Pool, store.Receipt{
		ChainID: chainID, TxHash: hashes[3].Hex(), BlockNumber: 5, BlockHash: canonicalHash.Hex(),
		Status: 1, GasUsed: 21_000, EffectiveGasPrice: 1_000_000_000,
	}))
	remaining, err := store.TrackedTxsNeedingReceipt(ctx, db.Pool, chainID, "", 10)
	requireNoError(t, err)
	if len(remaining) != 2 || remaining[0].TxHash != hashes[1].Hex() || remaining[1].TxHash != hashes[4].Hex() {
		t.Fatalf("remaining unresolved rows=%+v, want only missing rows 2 and 5", remaining)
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
