package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Block is one observed block header. Canonicality is recomputed as the
// indexer follows the chain; rows are kept after a reorg for audit.
type Block struct {
	ChainID    int64
	Number     int64
	Hash       string
	ParentHash string
	Canonical  bool
}

// Log is one decoded-neutral EVM log row; interpretation lives in projections.
type Log struct {
	ChainID     int64
	TxHash      string
	LogIndex    int
	BlockNumber int64
	BlockHash   string
	Address     string
	Topics      [4]*string
	Data        string
	Canonical   bool
}

// Receipt is a transaction receipt, including reverted transactions.
type Receipt struct {
	ChainID           int64
	TxHash            string
	BlockNumber       int64
	BlockHash         string
	Status            int64
	GasUsed           int64
	EffectiveGasPrice int64
	Canonical         bool
}

// TrackedTx is a transaction a worker wants the indexer to follow.
type TrackedTx struct {
	ChainID int64
	TxHash  string
	Kind    string
	RefID   string
}

func hexlower(value string) string { return strings.ToLower(value) }

// LockChainWrites serializes canonical-chain mutations with worker terminal
// writes for one chain. It must be the first database operation in an explicit
// transaction: pg_advisory_xact_lock is released by that transaction's commit
// or rollback, so no operator cleanup or lock-table leak is possible. Positive
// chain IDs are mapped into the negative advisory-lock key space by simple
// negation, an injective mapping that cannot collide with the positive migration
// lock ID; chain IDs share a lock only with themselves.
func LockChainWrites(ctx context.Context, tx pgx.Tx, chainID int64) error {
	if chainID <= 0 {
		return fmt.Errorf("chain id %d is invalid for chain-write lock", chainID)
	}
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, -chainID); err != nil {
		return fmt.Errorf("acquire chain-write lock for chain %d: %w", chainID, err)
	}
	return nil
}

// UpsertCanonicalBlock inserts a canonical block header or re-marks an
// existing row canonical after a re-reorg. Conflicts on a different hash at
// the same height are impossible by construction of the primary key.
func UpsertCanonicalBlock(ctx context.Context, q Querier, chainID, number int64, hash, parentHash string) error {
	_, err := q.Exec(ctx, `INSERT INTO chain_blocks (chain_id, number, hash, parent_hash, canonical)
		VALUES ($1, $2, $3, $4, true)
		ON CONFLICT (chain_id, number, hash) DO UPDATE SET canonical = true`,
		chainID, number, hexlower(hash), hexlower(parentHash))
	if err != nil {
		return fmt.Errorf("upsert block %d: %w", number, err)
	}
	return nil
}

// MarkBlockNonCanonical flips one observed fork block out of the canonical chain.
func MarkBlockNonCanonical(ctx context.Context, q Querier, chainID, number int64, hash string) error {
	_, err := q.Exec(ctx, `UPDATE chain_blocks SET canonical = false
		WHERE chain_id = $1 AND number = $2 AND hash = $3`, chainID, number, hexlower(hash))
	if err != nil {
		return fmt.Errorf("mark block %d non-canonical: %w", number, err)
	}
	return nil
}

// CanonicalBlockAt returns the canonical block at a height, or nil when the
// indexer has not seen a canonical block there.
func CanonicalBlockAt(ctx context.Context, q Querier, chainID, number int64) (*Block, error) {
	row := q.QueryRow(ctx, `SELECT number, hash, parent_hash, canonical FROM chain_blocks
		WHERE chain_id = $1 AND number = $2 AND canonical`, chainID, number)
	return scanBlock(row)
}

// LatestCanonicalBlock returns the highest canonical block, or nil before indexing starts.
func LatestCanonicalBlock(ctx context.Context, q Querier, chainID int64) (*Block, error) {
	row := q.QueryRow(ctx, `SELECT number, hash, parent_hash, canonical FROM chain_blocks
		WHERE chain_id = $1 AND canonical ORDER BY number DESC LIMIT 1`, chainID)
	return scanBlock(row)
}

func scanBlock(row pgx.Row) (*Block, error) {
	var block Block
	err := row.Scan(&block.Number, &block.Hash, &block.ParentHash, &block.Canonical)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan block: %w", err)
	}
	return &block, nil
}

// UpsertLog records one log, moving it to the re-including block when a
// transaction lands again after a reorg.
func UpsertLog(ctx context.Context, q Querier, log Log) error {
	var topics [4]*string
	for i, topic := range log.Topics {
		if topic != nil {
			lowered := hexlower(*topic)
			topics[i] = &lowered
		}
	}
	_, err := q.Exec(ctx, `INSERT INTO chain_logs
		(chain_id, tx_hash, log_index, block_number, block_hash, address, topic0, topic1, topic2, topic3, data)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (chain_id, tx_hash, log_index) DO UPDATE SET
			block_number = EXCLUDED.block_number,
			block_hash = EXCLUDED.block_hash,
			address = EXCLUDED.address,
			topic0 = EXCLUDED.topic0, topic1 = EXCLUDED.topic1,
			topic2 = EXCLUDED.topic2, topic3 = EXCLUDED.topic3,
			data = EXCLUDED.data`,
		log.ChainID, hexlower(log.TxHash), log.LogIndex, log.BlockNumber, hexlower(log.BlockHash),
		hexlower(log.Address), topics[0], topics[1], topics[2], topics[3], log.Data)
	if err != nil {
		return fmt.Errorf("upsert log %s/%d: %w", log.TxHash, log.LogIndex, err)
	}
	return nil
}

// UpsertReceipt records a transaction receipt, moving it with re-inclusion.
func UpsertReceipt(ctx context.Context, q Querier, receipt Receipt) error {
	_, err := q.Exec(ctx, `INSERT INTO chain_receipts
		(chain_id, tx_hash, block_number, block_hash, status, gas_used, effective_gas_price, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, now())
		ON CONFLICT (chain_id, tx_hash) DO UPDATE SET
			block_number = EXCLUDED.block_number,
			block_hash = EXCLUDED.block_hash,
			status = EXCLUDED.status,
			gas_used = EXCLUDED.gas_used,
			effective_gas_price = EXCLUDED.effective_gas_price,
			updated_at = now()`,
		receipt.ChainID, hexlower(receipt.TxHash), receipt.BlockNumber, hexlower(receipt.BlockHash),
		receipt.Status, receipt.GasUsed, receipt.EffectiveGasPrice)
	if err != nil {
		return fmt.Errorf("upsert receipt %s: %w", receipt.TxHash, err)
	}
	return nil
}

// CanonicalTxLogs returns the logs of one transaction when the block that
// includes it is on the canonical chain, ordered by log index. A receipt-level
// read model: canonicality is always derived by joining chain_blocks.
func CanonicalTxLogs(ctx context.Context, q Querier, chainID int64, txHash string) ([]Log, error) {
	rows, err := q.Query(ctx, `SELECT l.tx_hash, l.log_index, l.block_number, l.block_hash, l.address,
			l.topic0, l.topic1, l.topic2, l.topic3, l.data
		FROM chain_logs l
		JOIN chain_blocks b ON b.chain_id = l.chain_id AND b.number = l.block_number AND b.hash = l.block_hash
		WHERE l.chain_id = $1 AND l.tx_hash = $2 AND b.canonical
		ORDER BY l.log_index`, chainID, hexlower(txHash))
	if err != nil {
		return nil, fmt.Errorf("canonical tx logs %s: %w", txHash, err)
	}
	defer rows.Close()
	var result []Log
	for rows.Next() {
		var log Log
		var topics [4]*string
		log.ChainID = chainID
		log.Canonical = true
		if err := rows.Scan(&log.TxHash, &log.LogIndex, &log.BlockNumber, &log.BlockHash, &log.Address,
			&topics[0], &topics[1], &topics[2], &topics[3], &log.Data); err != nil {
			return nil, fmt.Errorf("scan canonical log: %w", err)
		}
		log.Topics = topics
		result = append(result, log)
	}
	return result, rows.Err()
}

// Checkpoint is one indexer resume cursor.
type Checkpoint struct {
	ChainID     int64
	Scope       string
	BlockNumber int64
	BlockHash   string
}

// GetCheckpoint returns the stored cursor or nil when indexing never ran.
func GetCheckpoint(ctx context.Context, q Querier, chainID int64, scope string) (*Checkpoint, error) {
	row := q.QueryRow(ctx, `SELECT block_number, block_hash FROM indexer_checkpoints
		WHERE chain_id = $1 AND scope = $2`, chainID, scope)
	checkpoint := Checkpoint{ChainID: chainID, Scope: scope}
	err := row.Scan(&checkpoint.BlockNumber, &checkpoint.BlockHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get checkpoint: %w", err)
	}
	return &checkpoint, nil
}

// SetCheckpoint advances the resume cursor; called inside the per-block transaction.
func SetCheckpoint(ctx context.Context, q Querier, chainID int64, scope string, number int64, hash string) error {
	_, err := q.Exec(ctx, `INSERT INTO indexer_checkpoints (chain_id, scope, block_number, block_hash, updated_at)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (chain_id, scope) DO UPDATE SET
			block_number = EXCLUDED.block_number,
			block_hash = EXCLUDED.block_hash,
			updated_at = now()`, chainID, scope, number, hexlower(hash))
	if err != nil {
		return fmt.Errorf("set checkpoint %d: %w", number, err)
	}
	return nil
}

// InsertTrackedTx registers a transaction hash for receipt following.
func InsertTrackedTx(ctx context.Context, q Querier, tracked TrackedTx) error {
	_, err := q.Exec(ctx, `INSERT INTO tracked_txs (chain_id, tx_hash, kind, ref_id)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (chain_id, tx_hash) DO NOTHING`,
		tracked.ChainID, hexlower(tracked.TxHash), tracked.Kind, tracked.RefID)
	if err != nil {
		return fmt.Errorf("track tx %s: %w", tracked.TxHash, err)
	}
	return nil
}

// ListTrackedTxs returns every hash the indexer must keep a receipt for.
func ListTrackedTxs(ctx context.Context, q Querier, chainID int64) ([]TrackedTx, error) {
	rows, err := q.Query(ctx, `SELECT tx_hash, kind, ref_id FROM tracked_txs WHERE chain_id = $1`, chainID)
	if err != nil {
		return nil, fmt.Errorf("list tracked txs: %w", err)
	}
	defer rows.Close()
	var result []TrackedTx
	for rows.Next() {
		tracked := TrackedTx{ChainID: chainID}
		if err := rows.Scan(&tracked.TxHash, &tracked.Kind, &tracked.RefID); err != nil {
			return nil, fmt.Errorf("scan tracked tx: %w", err)
		}
		result = append(result, tracked)
	}
	return result, rows.Err()
}

// CanonicalReceipt returns the receipt for a transaction when the block that
// includes it is on the canonical chain, or nil when it is missing or only
// present on a reorged fork.
func CanonicalReceipt(ctx context.Context, q Querier, chainID int64, txHash string) (*Receipt, error) {
	row := q.QueryRow(ctx, `SELECT r.tx_hash, r.block_number, r.block_hash, r.status, r.gas_used, r.effective_gas_price
		FROM chain_receipts r
		JOIN chain_blocks b ON b.chain_id = r.chain_id AND b.number = r.block_number AND b.hash = r.block_hash
		WHERE r.chain_id = $1 AND r.tx_hash = $2 AND b.canonical`, chainID, hexlower(txHash))
	receipt := Receipt{ChainID: chainID, Canonical: true}
	err := row.Scan(&receipt.TxHash, &receipt.BlockNumber, &receipt.BlockHash,
		&receipt.Status, &receipt.GasUsed, &receipt.EffectiveGasPrice)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("canonical receipt %s: %w", txHash, err)
	}
	return &receipt, nil
}

// AnyReceipt returns the stored receipt for a transaction regardless of
// canonicality; workers use it to detect reorg regressions by comparing the
// block hash with the canonical view.
func AnyReceipt(ctx context.Context, q Querier, chainID int64, txHash string) (*Receipt, error) {
	row := q.QueryRow(ctx, `SELECT r.tx_hash, r.block_number, r.block_hash, r.status, r.gas_used, r.effective_gas_price,
			EXISTS (
				SELECT 1 FROM chain_blocks b
				WHERE b.chain_id = r.chain_id AND b.number = r.block_number AND b.hash = r.block_hash AND b.canonical
			)
		FROM chain_receipts r
		WHERE r.chain_id = $1 AND r.tx_hash = $2`, chainID, hexlower(txHash))
	var receipt Receipt
	receipt.ChainID = chainID
	err := row.Scan(&receipt.TxHash, &receipt.BlockNumber, &receipt.BlockHash,
		&receipt.Status, &receipt.GasUsed, &receipt.EffectiveGasPrice, &receipt.Canonical)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("receipt %s: %w", txHash, err)
	}
	return &receipt, nil
}

// ConfirmedTip returns the highest canonical block number that satisfies the
// confirmation depth, i.e. canonical_tip - depth. When the chain is shorter
// than the depth the result is negative.
func ConfirmedTip(ctx context.Context, q Querier, chainID, depth int64) (int64, error) {
	row := q.QueryRow(ctx, `SELECT COALESCE(max(number), -1) - $2 FROM chain_blocks
		WHERE chain_id = $1 AND canonical`, chainID, depth)
	var tip int64
	if err := row.Scan(&tip); err != nil {
		return 0, fmt.Errorf("confirmed tip: %w", err)
	}
	return tip, nil
}
