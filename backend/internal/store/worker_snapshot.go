package store

import (
	"context"
	"fmt"
)

// ReceiptSnapshot is the worker-facing chain view needed to classify one
// transaction receipt. Keeping the receipt and confirmed tip in one snapshot
// prevents a reorg commit between two reads from pairing facts from different
// forks.
type ReceiptSnapshot struct {
	Receipt      *Receipt
	ConfirmedTip int64
}

// ReadReceiptSnapshot reads a transaction receipt, its live canonicality, and
// the confirmation-depth tip in a single SQL statement. PostgreSQL uses one
// MVCC snapshot for the whole statement even when the caller is not inside an
// explicit transaction, so the returned facts are fork-consistent with each
// other. Callers that write a terminal decision can use the same query inside
// their write transaction to revalidate that decision immediately before the
// mutation.
func ReadReceiptSnapshot(ctx context.Context, q Querier, chainID, depth int64, txHash string) (*ReceiptSnapshot, error) {
	row := q.QueryRow(ctx, `SELECT tip.confirmed_tip,
			r.tx_hash, r.block_number, r.block_hash, r.status, r.gas_used, r.effective_gas_price,
			EXISTS (
				SELECT 1 FROM chain_blocks b
				WHERE b.chain_id = r.chain_id AND b.number = r.block_number AND b.hash = r.block_hash AND b.canonical
			)
		FROM (
			SELECT COALESCE(max(number), -1) - $2 AS confirmed_tip
			FROM chain_blocks
			WHERE chain_id = $1 AND canonical
		) tip
		LEFT JOIN chain_receipts r ON r.chain_id = $1 AND r.tx_hash = $3`,
		chainID, depth, hexlower(txHash))

	var snapshot ReceiptSnapshot
	var receiptTxHash *string
	var blockNumber *int64
	var blockHash *string
	var status *int64
	var gasUsed *int64
	var effectiveGasPrice *int64
	var canonical bool
	if err := row.Scan(&snapshot.ConfirmedTip, &receiptTxHash, &blockNumber, &blockHash,
		&status, &gasUsed, &effectiveGasPrice, &canonical); err != nil {
		return nil, fmt.Errorf("receipt snapshot %s: %w", txHash, err)
	}
	if receiptTxHash == nil {
		return &snapshot, nil
	}
	snapshot.Receipt = &Receipt{
		ChainID:           chainID,
		TxHash:            *receiptTxHash,
		BlockNumber:       *blockNumber,
		BlockHash:         *blockHash,
		Status:            *status,
		GasUsed:           *gasUsed,
		EffectiveGasPrice: *effectiveGasPrice,
		Canonical:         canonical,
	}
	return &snapshot, nil
}
