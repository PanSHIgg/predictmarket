package store

import (
	"context"
	"fmt"
	"time"
)

// WorkerTx is one persisted broadcast attempt; written before broadcasting so
// a crash can never lose the nonce/transaction pairing.
type WorkerTx struct {
	ChainID     int64
	TxHash      string
	Pipeline    string
	RefID       string
	Signer      string
	Nonce       int64
	SignedTx    []byte
	BroadcastAt *time.Time
}

// EnsureSignerState seeds or reconciles the local nonce cursor with the chain
// pending nonce. Must be called inside the same transaction as AllocateNonce.
func EnsureSignerState(ctx context.Context, q Querier, chainID int64, address string, chainNonce uint64) error {
	_, err := q.Exec(ctx, `INSERT INTO signer_states (chain_id, address, next_nonce, updated_at)
		VALUES ($1, $2, $3, now())
		ON CONFLICT (chain_id, address) DO UPDATE SET
			next_nonce = GREATEST(signer_states.next_nonce, EXCLUDED.next_nonce),
			updated_at = now()`,
		chainID, hexlower(address), int64(chainNonce))
	if err != nil {
		return fmt.Errorf("ensure signer %s: %w", address, err)
	}
	return nil
}

// AllocateNonce locks the signer row and returns the next nonce. Callers must
// hold the surrounding transaction open until the WorkerTx insert is done.
func AllocateNonce(ctx context.Context, q Querier, chainID int64, address string) (int64, error) {
	row := q.QueryRow(ctx, `UPDATE signer_states SET next_nonce = next_nonce + 1, updated_at = now()
		WHERE chain_id = $1 AND address = $2
		RETURNING next_nonce - 1`, chainID, hexlower(address))
	var nonce int64
	if err := row.Scan(&nonce); err != nil {
		return 0, fmt.Errorf("allocate nonce for %s: %w", address, err)
	}
	return nonce, nil
}

// InsertWorkerTx persists a signed transaction before it is broadcast.
func InsertWorkerTx(ctx context.Context, q Querier, tx WorkerTx) error {
	_, err := q.Exec(ctx, `INSERT INTO worker_txs (chain_id, tx_hash, pipeline, ref_id, signer, nonce, signed_tx)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (chain_id, tx_hash) DO NOTHING`,
		tx.ChainID, hexlower(tx.TxHash), tx.Pipeline, tx.RefID, hexlower(tx.Signer), tx.Nonce, tx.SignedTx)
	if err != nil {
		return fmt.Errorf("insert worker tx %s: %w", tx.TxHash, err)
	}
	return nil
}

// MarkWorkerTxBroadcast records the broadcast time after sending. Rebroadcasts
// refresh the timestamp: the resend timeout measures silence since the most
// recent attempt, and recovery re-entries must not treat the original
// broadcast time as instantly expired.
func MarkWorkerTxBroadcast(ctx context.Context, q Querier, chainID int64, txHash string) error {
	_, err := q.Exec(ctx, `UPDATE worker_txs SET broadcast_at = now()
		WHERE chain_id = $1 AND tx_hash = $2`, chainID, hexlower(txHash))
	if err != nil {
		return fmt.Errorf("mark worker tx broadcast %s: %w", txHash, err)
	}
	return nil
}

// WorkerTxsForRef returns every broadcast attempt for one intent, oldest first.
func WorkerTxsForRef(ctx context.Context, q Querier, chainID int64, pipeline, refID string) ([]WorkerTx, error) {
	rows, err := q.Query(ctx, `SELECT tx_hash, signer, nonce, signed_tx, broadcast_at
		FROM worker_txs WHERE chain_id = $1 AND pipeline = $2 AND ref_id = $3
		ORDER BY nonce`, chainID, pipeline, refID)
	if err != nil {
		return nil, fmt.Errorf("worker txs for %s/%s: %w", pipeline, refID, err)
	}
	defer rows.Close()
	var result []WorkerTx
	for rows.Next() {
		var tx WorkerTx
		tx.ChainID = chainID
		tx.Pipeline = pipeline
		tx.RefID = refID
		if err := rows.Scan(&tx.TxHash, &tx.Signer, &tx.Nonce, &tx.SignedTx, &tx.BroadcastAt); err != nil {
			return nil, fmt.Errorf("scan worker tx: %w", err)
		}
		result = append(result, tx)
	}
	return result, rows.Err()
}
