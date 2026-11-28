package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// OutboxBatch is one settlement intent produced by the API order writer.
type OutboxBatch struct {
	BatchID     string
	ChainID     int64
	Exchange    string
	ConditionID string
	Intent      []byte
	Status      string
	CreatedAt   time.Time
}

// Settlement result statuses, mirroring the wire protocol.
const (
	ResultMatched   = "MATCHED"
	ResultSubmitted = "SUBMITTED"
	ResultMined     = "MINED"
	ResultConfirmed = "CONFIRMED"
	ResultFailed    = "FAILED"
)

// Outbox row statuses.
const (
	OutboxQueued   = "QUEUED"
	OutboxInFlight = "IN_FLIGHT"
	OutboxDone     = "DONE"
	OutboxFailed   = "FAILED"
)

// InsertOutboxBatch is the API-side write path; the integration harness uses it
// until the order writer exists. Idempotent per batch id.
func InsertOutboxBatch(ctx context.Context, q Querier, batch OutboxBatch) error {
	_, err := q.Exec(ctx, `INSERT INTO outbox (batch_id, chain_id, exchange, condition_id, intent)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (batch_id) DO NOTHING`,
		batch.BatchID, batch.ChainID, hexlower(batch.Exchange), hexlower(batch.ConditionID), batch.Intent)
	if err != nil {
		return fmt.Errorf("insert outbox batch %s: %w", batch.BatchID, err)
	}
	return nil
}

func scanOutbox(row pgx.Row) (*OutboxBatch, error) {
	var batch OutboxBatch
	err := row.Scan(&batch.BatchID, &batch.ChainID, &batch.Exchange, &batch.ConditionID, &batch.Intent, &batch.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &batch, nil
}

// ClaimOutboxBatch atomically leases the oldest queued batch. A nil result
// means the queue is empty.
func ClaimOutboxBatch(ctx context.Context, q Querier, chainID int64, lease time.Duration) (*OutboxBatch, error) {
	row := q.QueryRow(ctx, `UPDATE outbox SET status = $2, leased_until = now() + $3::interval, updated_at = now()
		WHERE batch_id = (
			SELECT batch_id FROM outbox
			WHERE chain_id = $1 AND status = 'QUEUED'
			ORDER BY created_at LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING batch_id, chain_id, exchange, condition_id, intent, status`,
		chainID, OutboxInFlight, fmt.Sprintf("%f seconds", lease.Seconds()))
	batch, err := scanOutbox(row)
	if err != nil {
		return nil, fmt.Errorf("claim outbox batch: %w", err)
	}
	return batch, nil
}

// GetOutboxBatch loads one batch regardless of status.
func GetOutboxBatch(ctx context.Context, q Querier, chainID int64, batchID string) (*OutboxBatch, error) {
	row := q.QueryRow(ctx, `SELECT batch_id, chain_id, exchange, condition_id, intent, status
		FROM outbox WHERE chain_id = $1 AND batch_id = $2`, chainID, batchID)
	batch, err := scanOutbox(row)
	if err != nil {
		return nil, fmt.Errorf("get outbox batch %s: %w", batchID, err)
	}
	return batch, nil
}

// ListInFlightBatches returns batches the worker claimed but never finished;
// startup recovery scans these first.
func ListInFlightBatches(ctx context.Context, q Querier, chainID int64) ([]OutboxBatch, error) {
	rows, err := q.Query(ctx, `SELECT batch_id, chain_id, exchange, condition_id, intent, status
		FROM outbox WHERE chain_id = $1 AND status = $2 ORDER BY created_at`, chainID, OutboxInFlight)
	if err != nil {
		return nil, fmt.Errorf("list in-flight batches: %w", err)
	}
	defer rows.Close()
	var result []OutboxBatch
	for rows.Next() {
		var batch OutboxBatch
		if err := rows.Scan(&batch.BatchID, &batch.ChainID, &batch.Exchange, &batch.ConditionID, &batch.Intent, &batch.Status); err != nil {
			return nil, fmt.Errorf("scan in-flight batch: %w", err)
		}
		result = append(result, batch)
	}
	return result, rows.Err()
}

// FinishOutboxBatch marks a batch terminally DONE or FAILED.
func FinishOutboxBatch(ctx context.Context, q Querier, chainID int64, batchID, status string) error {
	_, err := q.Exec(ctx, `UPDATE outbox SET status = $3, updated_at = now()
		WHERE chain_id = $1 AND batch_id = $2`, chainID, batchID, status)
	if err != nil {
		return fmt.Errorf("finish outbox batch %s: %w", batchID, err)
	}
	return nil
}

// SettlementResult is one append-only fact for the API order writer.
type SettlementResultRow struct {
	BatchID   string
	Revision  int64
	Status    string
	TxHash    string
	BlockHash string
	Reason    string
}

// AppendSettlementResult writes the next revision for a batch. Revisions are
// monotonic even when the status regresses after a reorg.
func AppendSettlementResult(ctx context.Context, q Querier, result SettlementResultRow) error {
	_, err := q.Exec(ctx, `INSERT INTO settlement_results (batch_id, revision, status, tx_hash, block_hash, reason)
		SELECT $1, COALESCE(max(revision) + 1, 0), $2, $3, $4, $5
		FROM settlement_results WHERE batch_id = $1`,
		result.BatchID, result.Status, nullableHex(result.TxHash), nullableHex(result.BlockHash), nullableString(result.Reason))
	if err != nil {
		return fmt.Errorf("append settlement result %s/%s: %w", result.BatchID, result.Status, err)
	}
	return nil
}

// LatestSettlementResult returns the highest-revision fact for a batch, or nil.
func LatestSettlementResult(ctx context.Context, q Querier, batchID string) (*SettlementResultRow, error) {
	row := q.QueryRow(ctx, `SELECT batch_id, revision, status,
			COALESCE(tx_hash, ''), COALESCE(block_hash, ''), COALESCE(reason, '')
		FROM settlement_results WHERE batch_id = $1 ORDER BY revision DESC LIMIT 1`, batchID)
	var result SettlementResultRow
	err := row.Scan(&result.BatchID, &result.Revision, &result.Status, &result.TxHash, &result.BlockHash, &result.Reason)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("latest settlement result %s: %w", batchID, err)
	}
	return &result, nil
}

func nullableHex(value string) any {
	if value == "" {
		return nil
	}
	return hexlower(value)
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
