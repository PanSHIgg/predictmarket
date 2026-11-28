// Package indexer maintains the canonical-chain log, receipt, block, and
// checkpoint tables. It is deliberately read-only with respect to the chain:
// it never signs or submits transactions.
package indexer

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"predictmarket/internal/store"
)

const (
	defaultScope            = "default"
	defaultPollInterval     = 500 * time.Millisecond
	defaultProgressInterval = 100

	// maxRetryBackoff caps the exponential delay between rounds that end on a
	// transient chain observation, so even a persistently inconsistent node is
	// resampled at least this often.
	maxRetryBackoff = 30 * time.Second

	// receiptSweepBatchSize bounds one keyset batch of unresolved tracked
	// hashes. Batches are small enough to limit RPC/write latency but large
	// enough that ordinary sweeps still complete in one database read.
	receiptSweepBatchSize = 500
)

// transientChainError classifies chain observations that contradict the head
// sampled in the same round: a height returned by eth_blockNumber whose
// header has already vanished, almost always because a reorg shortened or
// replaced the chain between the two RPC reads. It is retryable by
// construction — the next round samples a fresh head — unlike persistent
// failures such as a corrupted checkpoint or malformed chain data, which must
// still stop the indexer.
type transientChainError struct {
	err error
}

func (e *transientChainError) Error() string { return e.err.Error() }
func (e *transientChainError) Unwrap() error { return e.err }

func transientChainErrorf(format string, args ...any) error {
	return &transientChainError{err: fmt.Errorf(format, args...)}
}

func isTransientChainError(err error) bool {
	var target *transientChainError
	return errors.As(err, &target)
}

// Config controls one indexer instance. StartBlock is normally the deployment
// block from the contract manifest; blocks before it are outside the indexed
// range even when they share the reorg ancestry.
type Config struct {
	ChainID          int64
	Scope            string
	StartBlock       uint64
	PollInterval     time.Duration
	ProgressInterval uint64
	WatchedAddresses []common.Address
	Logger           *log.Logger
}

// Indexer is a single-goroutine chain synchronizer. The database schema keeps
// canonicality only on chain_blocks; log and receipt visibility is derived by
// joining those rows, so reorg recovery never cascades through chain_logs or
// chain_receipts.
type Indexer struct {
	db     *store.DB
	source Source
	cfg    Config

	next          uint64
	initialized   bool
	lastCatchup   uint64
	hasCatchupLog bool
}

// New validates configuration and creates an indexer. It does not perform I/O.
func New(db *store.DB, source Source, cfg Config) (*Indexer, error) {
	if db == nil {
		return nil, fmt.Errorf("store is nil")
	}
	if source == nil {
		return nil, fmt.Errorf("source is nil")
	}
	if cfg.ChainID <= 0 {
		return nil, fmt.Errorf("chain id %d is invalid", cfg.ChainID)
	}
	if cfg.StartBlock > math.MaxInt64 {
		return nil, fmt.Errorf("start block %d exceeds int64", cfg.StartBlock)
	}
	if cfg.Scope == "" {
		cfg.Scope = defaultScope
	}
	if cfg.PollInterval == 0 {
		cfg.PollInterval = defaultPollInterval
	}
	if cfg.PollInterval < 0 {
		return nil, fmt.Errorf("poll interval %s is negative", cfg.PollInterval)
	}
	if cfg.ProgressInterval == 0 {
		cfg.ProgressInterval = defaultProgressInterval
	}
	if cfg.Logger == nil {
		cfg.Logger = log.Default()
	}
	seen := make(map[common.Address]bool, len(cfg.WatchedAddresses))
	addresses := make([]common.Address, 0, len(cfg.WatchedAddresses))
	for _, address := range cfg.WatchedAddresses {
		if !seen[address] {
			seen[address] = true
			addresses = append(addresses, address)
		}
	}
	cfg.WatchedAddresses = addresses
	return &Indexer{db: db, source: source, cfg: cfg}, nil
}

// Run synchronizes until ctx is canceled or a non-recoverable sync error
// occurs. Context cancellation is a graceful shutdown and returns nil.
// Transient chain observations do not stop the indexer: the committed
// checkpoint is already consistent, so Run keeps it, backs off, and resamples
// a fresh head instead of exiting and stranding workers until a restart.
func (i *Indexer) Run(ctx context.Context) error {
	transientFailures := 0
	for {
		err := i.SyncOnce(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			if !isTransientChainError(err) {
				return err
			}
			transientFailures++
			i.cfg.Logger.Printf("transient chain observation (consecutive=%d): %v", transientFailures, err)
		} else {
			transientFailures = 0
		}
		timer := time.NewTimer(i.retryBackoff(transientFailures))
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
}

// retryBackoff doubles the poll interval per consecutive transient failure,
// never below the configured poll interval and never above maxRetryBackoff.
// The first retry is quick because reorg-induced inconsistencies normally
// resolve within a block or two; the cap keeps a broken node from hot-looping.
func (i *Indexer) retryBackoff(consecutiveTransients int) time.Duration {
	delay := i.cfg.PollInterval
	for n := 1; n < consecutiveTransients && delay < maxRetryBackoff; n++ {
		delay *= 2
	}
	if delay > maxRetryBackoff {
		delay = maxRetryBackoff
	}
	if delay < i.cfg.PollInterval {
		delay = i.cfg.PollInterval
	}
	return delay
}

// SyncOnce performs one polling round without sleeping: startup validation,
// tip reorg detection, all currently available blocks, and the tracked-receipt
// sweep. It is exported so supervisors and integration tests can drive the
// engine deterministically. Errors satisfying isTransientChainError are stale
// chain observations from a head sample overtaken by a reorg; callers driving
// the loop themselves should retry them against a fresh round rather than
// treating them as fatal.
func (i *Indexer) SyncOnce(ctx context.Context) error {
	if err := i.initialize(ctx); err != nil {
		return err
	}
	head, err := i.source.BlockNumber(ctx)
	if err != nil {
		return fmt.Errorf("read chain head: %w", err)
	}
	if head > math.MaxInt64 {
		return fmt.Errorf("chain head %d exceeds int64", head)
	}
	if err := i.validateProcessedTip(ctx, head); err != nil {
		return err
	}

	processed := uint64(0)
	for i.next <= head {
		if err := ctx.Err(); err != nil {
			return err
		}
		number := i.next
		next, didProcess, err := i.processBlock(ctx, number)
		if err != nil {
			return err
		}
		if !didProcess && next == number {
			// A reorg can happen between fetching the child header and walking its
			// parent. The empty walk then has no safe write to apply; retrying on
			// the next poll with fresh chain observations is cleaner than exiting.
			i.cfg.Logger.Printf("reorg recovery at block %d made no progress; retrying next round", number)
			break
		}
		i.next = next
		if didProcess {
			processed++
			if processed%i.cfg.ProgressInterval == 0 {
				i.cfg.Logger.Printf("indexer progress: processed=%d next=%d head=%d", processed, i.next, head)
			}
		}
	}
	if err := i.sweepReceipts(ctx); err != nil {
		return err
	}
	if i.next > head && (!i.hasCatchupLog || i.lastCatchup != head) {
		i.cfg.Logger.Printf("indexer caught up: head=%d", head)
		i.lastCatchup = head
		i.hasCatchupLog = true
	}
	return nil
}

func (i *Indexer) initialize(ctx context.Context) error {
	if i.initialized {
		return nil
	}
	next := i.cfg.StartBlock
	checkpoint, err := store.GetCheckpoint(ctx, i.db.Pool, i.cfg.ChainID, i.cfg.Scope)
	if err != nil {
		return err
	}
	if checkpoint != nil {
		if checkpoint.BlockNumber < 0 {
			return fmt.Errorf("checkpoint block number %d is negative", checkpoint.BlockNumber)
		}
		checkpointHeight := uint64(checkpoint.BlockNumber)
		if checkpointHeight >= i.cfg.StartBlock {
			resumeValid := false
			matches, err := i.storedMatchesChain(ctx, checkpointHeight)
			if err != nil {
				return err
			}
			checkpointHash, err := parseHash32(checkpoint.BlockHash)
			if err != nil {
				return fmt.Errorf("parse checkpoint hash: %w", err)
			}
			stored, err := store.CanonicalBlockAt(ctx, i.db.Pool, i.cfg.ChainID, int64(checkpointHeight))
			if err != nil {
				return err
			}
			if matches && stored != nil {
				storedHash, err := parseHash32(stored.Hash)
				if err != nil {
					return fmt.Errorf("parse stored checkpoint block hash: %w", err)
				}
				if checkpointHash == storedHash {
					next = checkpointHeight + 1
					resumeValid = true
				}
			}
			if !resumeValid {
				restart, depth, err := i.reconcile(ctx, checkpointHeight)
				if err != nil {
					return err
				}
				i.cfg.Logger.Printf("startup reorg recovery: checkpoint=%d depth=%d restart=%d", checkpointHeight, depth, restart)
				next = restart
			}
		}
	}
	i.next = next
	i.initialized = true
	i.cfg.Logger.Printf("indexer starting: chain_id=%d scope=%q deployment_block=%d next=%d watched_addresses=%d",
		i.cfg.ChainID, i.cfg.Scope, i.cfg.StartBlock, i.next, len(i.cfg.WatchedAddresses))
	return nil
}

// validateProcessedTip catches reorgs while idle, including a same-height tip
// replacement that produces no continuity mismatch until the following block.
func (i *Indexer) validateProcessedTip(ctx context.Context, head uint64) error {
	if i.next <= i.cfg.StartBlock {
		return nil
	}
	tip := i.next - 1
	if tip < i.cfg.StartBlock {
		return nil
	}
	if head < tip {
		restart, depth, err := i.reconcile(ctx, tip)
		if err != nil {
			return err
		}
		i.next = restart
		i.cfg.Logger.Printf("reorg detected at processed tip %d: chain head=%d depth=%d restart=%d", tip, head, depth, restart)
		return nil
	}
	matches, err := i.storedMatchesChain(ctx, tip)
	if err != nil {
		return err
	}
	if !matches {
		restart, depth, err := i.reconcile(ctx, tip)
		if err != nil {
			return err
		}
		i.next = restart
		i.cfg.Logger.Printf("reorg detected at processed tip %d: depth=%d restart=%d", tip, depth, restart)
	}
	return nil
}

func (i *Indexer) storedMatchesChain(ctx context.Context, height uint64) (bool, error) {
	if height > math.MaxInt64 {
		return false, fmt.Errorf("height %d exceeds int64", height)
	}
	stored, err := store.CanonicalBlockAt(ctx, i.db.Pool, i.cfg.ChainID, int64(height))
	if err != nil {
		return false, err
	}
	chainHeader, err := i.source.HeaderByNumber(ctx, height)
	if err != nil {
		return false, err
	}
	if stored == nil || chainHeader == nil {
		return false, nil
	}
	storedHash, err := parseHash32(stored.Hash)
	if err != nil {
		return false, fmt.Errorf("parse stored block %d hash: %w", height, err)
	}
	return storedHash == chainHeader.Hash, nil
}

func (i *Indexer) hasCanonicalParent(ctx context.Context, header *Header) (bool, error) {
	if header.Number == i.cfg.StartBlock {
		return true, nil
	}
	if header.Number == 0 {
		return false, fmt.Errorf("cannot validate parent of genesis block")
	}
	parentHeight := header.Number - 1
	if parentHeight > math.MaxInt64 {
		return false, fmt.Errorf("parent height %d exceeds int64", parentHeight)
	}
	parent, err := store.CanonicalBlockAt(ctx, i.db.Pool, i.cfg.ChainID, int64(parentHeight))
	if err != nil {
		return false, err
	}
	if parent == nil {
		return false, nil
	}
	parentHash, err := parseHash32(parent.Hash)
	if err != nil {
		return false, fmt.Errorf("parse parent block %d hash: %w", parentHeight, err)
	}
	return parentHash == header.ParentHash, nil
}

func (i *Indexer) processBlock(ctx context.Context, number uint64) (next uint64, didProcess bool, err error) {
	header, err := i.source.HeaderByNumber(ctx, number)
	if err != nil {
		return number, false, err
	}
	if header == nil {
		// processBlock only runs for heights at or below the head sampled in
		// this round, so a consistent node must have the header. Its absence
		// means the chain shrank under the sample — a transient observation,
		// not a persistent failure, so the round is abandoned and retried
		// against a fresh head instead of stopping the indexer.
		return number, false, transientChainErrorf("block %d not found below the sampled head", number)
	}
	if header.Number != number {
		return number, false, fmt.Errorf("requested block %d but received %d", number, header.Number)
	}
	if header.Number > math.MaxInt64 {
		return number, false, fmt.Errorf("block %d exceeds int64", header.Number)
	}

	continuous, err := i.hasCanonicalParent(ctx, header)
	if err != nil {
		return number, false, err
	}
	if !continuous {
		restart, depth, err := i.reconcile(ctx, number-1)
		if err != nil {
			return number, false, err
		}
		i.cfg.Logger.Printf("reorg detected before block %d: depth=%d restart=%d", number, depth, restart)
		return restart, false, nil
	}

	receipts, err := i.fetchBlockReceipts(ctx, header)
	if err != nil {
		return number, false, err
	}
	logs, err := i.source.Logs(ctx, header.Hash, i.cfg.WatchedAddresses)
	if err != nil {
		return number, false, err
	}
	logRows, err := logRows(i.cfg.ChainID, header, logs)
	if err != nil {
		return number, false, err
	}
	if err := i.writeBlock(ctx, header, logRows, receipts); err != nil {
		return number, false, err
	}
	return number + 1, true, nil
}

// fetchBlockReceipts loads the receipts of tracked transactions included in
// this block. The tracking set is intersected with the block's transaction
// hashes inside the query, so the database work is proportional to the block
// rather than to the retained tracking history. Anything missed here — a hash
// tracked only after its block was processed, or a receipt lookup lost to a
// reorg race — is still covered by the sweep.
func (i *Indexer) fetchBlockReceipts(ctx context.Context, header *Header) ([]store.Receipt, error) {
	if len(header.TxHashes) == 0 {
		return nil, nil
	}
	candidates := make([]string, len(header.TxHashes))
	for index, txHash := range header.TxHashes {
		candidates[index] = txHash.Hex()
	}
	tracked, err := store.TrackedTxsMatching(ctx, i.db.Pool, i.cfg.ChainID, candidates)
	if err != nil {
		return nil, err
	}
	if len(tracked) == 0 {
		return nil, nil
	}
	wanted := make(map[common.Hash]bool, len(tracked))
	for _, tx := range tracked {
		hash, err := parseHash32(tx.TxHash)
		if err != nil {
			i.cfg.Logger.Printf("skipping invalid tracked tx hash %q: %v", tx.TxHash, err)
			continue
		}
		wanted[hash] = true
	}
	blockNumber, err := uint64ToInt64(header.Number, "block number")
	if err != nil {
		return nil, err
	}
	var rows []store.Receipt
	for _, txHash := range header.TxHashes {
		if !wanted[txHash] {
			continue
		}
		receipt, err := i.source.TransactionReceipt(ctx, txHash)
		if err != nil {
			return nil, err
		}
		if receipt == nil {
			// A race with a reorg can make the just-read tx hash temporarily have no
			// canonical receipt. The next sweep retries it; do not stall the block.
			continue
		}
		row, err := receiptRow(i.cfg.ChainID, txHash, receipt)
		if err != nil {
			return nil, err
		}
		if row.BlockNumber != blockNumber || row.BlockHash != header.Hash.Hex() {
			// The header and receipt were read as separate RPC observations. A
			// mismatch means a reorg replaced the block between those reads (the
			// reverse observation order of the missing-header race), not that the
			// stored checkpoint is corrupt. No write has happened yet, so discard
			// this round and let the next one resample a fresh head.
			return nil, transientChainErrorf("receipt %s is in block %d/%s, not %d/%s",
				txHash.Hex(), row.BlockNumber, row.BlockHash, blockNumber, header.Hash.Hex())
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func (i *Indexer) writeBlock(ctx context.Context, header *Header, logs []store.Log, receipts []store.Receipt) error {
	number, err := uint64ToInt64(header.Number, "block number")
	if err != nil {
		return err
	}
	tx, err := i.db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin block %d tx: %w", number, err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit
	// Canonical block, log, receipt, and checkpoint mutation must be atomic
	// relative to worker terminal validation/writes.
	if err := store.LockChainWrites(ctx, tx, i.cfg.ChainID); err != nil {
		return err
	}

	existing, err := store.CanonicalBlockAt(ctx, tx, i.cfg.ChainID, number)
	if err != nil {
		return err
	}
	if existing != nil && existing.Hash != header.Hash.Hex() {
		// The walk starts at number-1, so it cannot retire a stale same-height row
		// observed before this block was processed. Keep exactly one canonical row
		// per height even after overlapping reorg recoveries.
		if err := store.MarkBlockNonCanonical(ctx, tx, i.cfg.ChainID, number, existing.Hash); err != nil {
			return err
		}
	}
	if err := store.UpsertCanonicalBlock(ctx, tx, i.cfg.ChainID, number, header.Hash.Hex(), header.ParentHash.Hex()); err != nil {
		return err
	}
	for _, row := range logs {
		if err := store.UpsertLog(ctx, tx, row); err != nil {
			return err
		}
	}
	for _, row := range receipts {
		if err := store.UpsertReceipt(ctx, tx, row); err != nil {
			return err
		}
	}
	if err := store.SetCheckpoint(ctx, tx, i.cfg.ChainID, i.cfg.Scope, number, header.Hash.Hex()); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit block %d: %w", number, err)
	}
	return nil
}

func (i *Indexer) reconcile(ctx context.Context, tip uint64) (restart uint64, depth int, err error) {
	if tip < i.cfg.StartBlock {
		return i.cfg.StartBlock, 0, nil
	}
	if tip > math.MaxInt64 {
		return 0, 0, fmt.Errorf("reorg tip %d exceeds int64", tip)
	}
	storedAt := func(height uint64) (*storedHeader, error) {
		if height > math.MaxInt64 {
			return nil, fmt.Errorf("height %d exceeds int64", height)
		}
		block, err := store.CanonicalBlockAt(ctx, i.db.Pool, i.cfg.ChainID, int64(height))
		if err != nil || block == nil {
			return nil, err
		}
		hash, err := parseHash32(block.Hash)
		if err != nil {
			return nil, fmt.Errorf("parse hash: %w", err)
		}
		parentHash, err := parseHash32(block.ParentHash)
		if err != nil {
			return nil, fmt.Errorf("parse parent hash: %w", err)
		}
		return &storedHeader{Number: uint64(block.Number), Hash: hash, ParentHash: parentHash}, nil
	}
	chainAt := func(height uint64) (*Header, error) {
		return i.source.HeaderByNumber(ctx, height)
	}
	plan, err := planReorg(tip, i.cfg.StartBlock, storedAt, chainAt)
	if err != nil {
		return 0, 0, err
	}

	tx, err := i.db.Pool.Begin(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("begin reorg tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit
	// Reorg retirement/checkpoint regression is the canonical-chain mutation
	// that terminal writes must never straddle.
	if err := store.LockChainWrites(ctx, tx, i.cfg.ChainID); err != nil {
		return 0, 0, err
	}
	for _, divergence := range plan.Diverged {
		if divergence.Old != nil {
			if err := store.MarkBlockNonCanonical(ctx, tx, i.cfg.ChainID, int64(divergence.Height), divergence.Old.Hash.Hex()); err != nil {
				return 0, 0, err
			}
		}
		// Replacement headers are deliberately NOT written here. writeBlock is
		// the sole canonical writer, and only after the block's logs and tracked
		// receipts have been validated. Prewriting unprocessed headers would let
		// stale descendants survive a later overlapping reorg: validation only
		// examines the processed tip, so canonical rows above it would never be
		// retired and ConfirmedTip would be inflated. With this invariant the
		// canonical chain is always contiguous and its highest block is always
		// fully processed, so a missing or lower canonical tip is conservative.
	}
	if plan.HasAncestor {
		if err := store.SetCheckpoint(ctx, tx, i.cfg.ChainID, i.cfg.Scope, int64(plan.Ancestor), plan.AncestorHash.Hex()); err != nil {
			return 0, 0, err
		}
	} else {
		// A missing checkpoint is the store-layer protocol for "start at the
		// deployment block". There is no exported delete helper, so the indexer
		// executes this one narrow statement itself.
		if _, err := tx.Exec(ctx, `DELETE FROM indexer_checkpoints WHERE chain_id = $1 AND scope = $2`, i.cfg.ChainID, i.cfg.Scope); err != nil {
			return 0, 0, fmt.Errorf("clear checkpoint after full reorg: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, 0, fmt.Errorf("commit reorg at tip %d: %w", tip, err)
	}
	return plan.RestartAt, len(plan.Diverged), nil
}

// sweepReceipts covers the crash/ordering edge where a worker records a tracked
// hash only after the including block was already processed. Rows are refreshed
// whenever they are missing OR still point at a non-canonical block: a reorg
// race can make the receipt lookup during block processing temporarily return
// nil, and skipping the row forever would permanently strand a live transaction
// against its old reorged-out block. The missing/non-canonical predicate is
// evaluated inside PostgreSQL and read in keyset batches, so an idle poll does
// not transfer retained canonical history and a large backlog never becomes one
// unbounded RPC/write batch.
func (i *Indexer) sweepReceipts(ctx context.Context) error {
	after := ""
	upserted := 0
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		batch, err := store.TrackedTxsNeedingReceipt(ctx, i.db.Pool, i.cfg.ChainID, after, receiptSweepBatchSize)
		if err != nil {
			return err
		}
		if len(batch) == 0 {
			break
		}
		// Advance the cursor before doing any RPC work. Even an unparsable or
		// still-pending row cannot cause a loop over the same first batch, while
		// the next poll always restarts at the empty cursor and retries it.
		after = batch[len(batch)-1].TxHash

		rows := make([]store.Receipt, 0, len(batch))
		for _, tx := range batch {
			txHash, err := parseHash32(tx.TxHash)
			if err != nil {
				i.cfg.Logger.Printf("skipping invalid tracked tx hash %q: %v", tx.TxHash, err)
				continue
			}
			receipt, err := i.source.TransactionReceipt(ctx, txHash)
			if err != nil {
				return err
			}
			if receipt == nil {
				continue
			}
			row, err := receiptRow(i.cfg.ChainID, txHash, receipt)
			if err != nil {
				return err
			}
			rows = append(rows, row)
		}
		if len(rows) != 0 {
			if err := i.writeSweptReceipts(ctx, rows); err != nil {
				return err
			}
			upserted += len(rows)
		}
		if len(batch) < receiptSweepBatchSize {
			break
		}
	}
	if upserted != 0 {
		i.cfg.Logger.Printf("receipt sweep upserted %d receipts", upserted)
	}
	return nil
}

func (i *Indexer) writeSweptReceipts(ctx context.Context, rows []store.Receipt) error {
	dbTx, err := i.db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin receipt sweep tx: %w", err)
	}
	defer dbTx.Rollback(ctx) //nolint:errcheck // no-op after commit
	// Receipt movement is part of the chain fact validated by terminal writes:
	// moving a receipt to another block can invalidate an already-checked block
	// hash just as surely as flipping canonicality can. The sweep therefore
	// shares the same critical section even though it does not mutate
	// chain_blocks itself. The cost is small because only repair batches write.
	if err := store.LockChainWrites(ctx, dbTx, i.cfg.ChainID); err != nil {
		return err
	}
	for _, row := range rows {
		if err := store.UpsertReceipt(ctx, dbTx, row); err != nil {
			return err
		}
	}
	if err := dbTx.Commit(ctx); err != nil {
		return fmt.Errorf("commit receipt sweep: %w", err)
	}
	return nil
}
