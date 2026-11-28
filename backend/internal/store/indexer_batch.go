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

// ReceiptsByTxHash is the batched form of AnyReceipt: a single query returns
// the stored receipts for all given hashes, keyed by the lowercase hash, with
// canonicality recomputed against chain_blocks. Hashes without a stored
// receipt are absent from the map. The receipt sweep uses it so one poll
// costs one round trip regardless of how many hashes are tracked.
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
