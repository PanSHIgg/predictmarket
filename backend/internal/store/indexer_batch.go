package store

import (
	"context"
	"fmt"
)

// TrackedTxsMatching returns the tracked transactions whose hash is one of
// txHashes. Block processing intersects the tracking set with the block's own
// transaction hashes inside the query, so the work is proportional to the
// block rather than to the whole retained tracking history.
func TrackedTxsMatching(ctx context.Context, q Querier, chainID int64, txHashes []string) ([]TrackedTx, error) {
	if len(txHashes) == 0 {
		return nil, nil
	}
	lowered := make([]string, len(txHashes))
	for index, txHash := range txHashes {
		lowered[index] = hexlower(txHash)
	}
	rows, err := q.Query(ctx, `SELECT tx_hash, kind, ref_id FROM tracked_txs
		WHERE chain_id = $1 AND tx_hash = ANY($2)`, chainID, lowered)
	if err != nil {
		return nil, fmt.Errorf("tracked txs matching hashes: %w", err)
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

// TrackedTxsNeedingReceipt returns at most limit tracked transactions whose
// receipt is missing or whose stored receipt is not on a canonical block. The
// canonicality test lives in SQL and uses the same live chain_blocks lookup as
// the worker receipt snapshot, so canonical history is never transferred to the
// indexer merely to be discarded. Results are ordered by hash; after is an
// exclusive keyset cursor (pass the empty string for the first batch), letting
// the sweep bound each database read while still visiting every unresolved row
// in one polling round. Rows are ordered lexicographically rather than by
// creation time because tx_hash is the primary key and therefore stable while
// receipts are repaired underneath the scan.
func TrackedTxsNeedingReceipt(ctx context.Context, q Querier, chainID int64, after string, limit int) ([]TrackedTx, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("tracked receipt batch limit %d is invalid", limit)
	}
	rows, err := q.Query(ctx, `SELECT t.tx_hash, t.kind, t.ref_id
		FROM tracked_txs t
		WHERE t.chain_id = $1
			AND t.tx_hash > $2
			AND NOT EXISTS (
				SELECT 1
				FROM chain_receipts r
				JOIN chain_blocks b ON b.chain_id = r.chain_id
					AND b.number = r.block_number
					AND b.hash = r.block_hash
					AND b.canonical
				WHERE r.chain_id = t.chain_id
					AND r.tx_hash = t.tx_hash
			)
		ORDER BY t.tx_hash
		LIMIT $3`, chainID, hexlower(after), limit)
	if err != nil {
		return nil, fmt.Errorf("tracked txs needing receipt: %w", err)
	}
	defer rows.Close()
	var result []TrackedTx
	for rows.Next() {
		tracked := TrackedTx{ChainID: chainID}
		if err := rows.Scan(&tracked.TxHash, &tracked.Kind, &tracked.RefID); err != nil {
			return nil, fmt.Errorf("scan tracked tx needing receipt: %w", err)
		}
		result = append(result, tracked)
	}
	return result, rows.Err()
}

// ReceiptsByTxHash is the batched form of AnyReceipt: a single query returns
// the stored receipts for all given hashes, keyed by the lowercase hash, with
// canonicality recomputed against chain_blocks. Hashes without a stored
// receipt are absent from the map. It is useful for callers that already have
// a bounded candidate set; the sweep instead uses TrackedTxsNeedingReceipt so
// canonical retained history is filtered before it reaches the wire.
func ReceiptsByTxHash(ctx context.Context, q Querier, chainID int64, txHashes []string) (map[string]Receipt, error) {
	result := make(map[string]Receipt, len(txHashes))
	if len(txHashes) == 0 {
		return result, nil
	}
	lowered := make([]string, len(txHashes))
	for index, txHash := range txHashes {
		lowered[index] = hexlower(txHash)
	}
	rows, err := q.Query(ctx, `SELECT r.tx_hash, r.block_number, r.block_hash, r.status, r.gas_used, r.effective_gas_price,
			EXISTS (
				SELECT 1 FROM chain_blocks b
				WHERE b.chain_id = r.chain_id AND b.number = r.block_number AND b.hash = r.block_hash AND b.canonical
			)
		FROM chain_receipts r
		WHERE r.chain_id = $1 AND r.tx_hash = ANY($2)`, chainID, lowered)
	if err != nil {
		return nil, fmt.Errorf("receipts by tx hash: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var receipt Receipt
		receipt.ChainID = chainID
		if err := rows.Scan(&receipt.TxHash, &receipt.BlockNumber, &receipt.BlockHash,
			&receipt.Status, &receipt.GasUsed, &receipt.EffectiveGasPrice, &receipt.Canonical); err != nil {
			return nil, fmt.Errorf("scan receipt: %w", err)
		}
		result[receipt.TxHash] = receipt
	}
	return result, rows.Err()
}
