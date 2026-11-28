package worker

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"predictmarket/internal/store"
)

// errTerminalReceiptStale means the chain fact that authorized a terminal
// result no longer exists at write time. It is deliberately transient to the
// pipeline wrappers: the next observation builds a fresh decision instead of
// converting a mixed-fork receipt into an immutable business result.
var errTerminalReceiptStale = errors.New("terminal receipt is no longer canonical at confirmation depth")

type terminalReceiptExpectation struct {
	TxHash    string
	BlockHash string
	Failed    bool
}

// writeTerminalResult rechecks the chain fact inside the same database
// transaction that performs the terminal business mutation. The write callback
// must perform idempotency dedupe first and then invoke validate immediately
// before mutating business state. A later genuine deep reorg is still
// possible—confirmation depth is the system's residual reorg-risk policy—but
// this closes the race where the observed fork has already been abandoned
// before CONFIRMED/FAILED is written.
func (e *executor) writeTerminalResult(ctx context.Context, expect terminalReceiptExpectation, write func(context.Context, store.Querier, func() error) error) error {
	dbTx, err := e.db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin terminal result transaction: %w", err)
	}
	defer dbTx.Rollback(ctx) //nolint:errcheck // rollback after commit is a no-op

	// Terminal validation and its business mutation form one critical section
	// with canonical-chain mutations. Taking the transaction-scoped chain lock
	// before any read means an in-flight indexer write either commits first (and
	// is visible to validation under READ COMMITTED) or waits until this terminal
	// transaction commits, so validation can never be separated from its write by
	// a concurrent chain update.
	if err := store.LockChainWrites(ctx, dbTx, e.chainID); err != nil {
		return err
	}

	validate := func() error {
		return e.validateTerminalReceipt(ctx, dbTx, expect)
	}
	if err := write(ctx, dbTx, validate); err != nil {
		return err
	}
	if err := dbTx.Commit(ctx); err != nil {
		return fmt.Errorf("commit terminal result transaction: %w", err)
	}
	return nil
}

func (e *executor) validateTerminalReceipt(ctx context.Context, q store.Querier, expect terminalReceiptExpectation) error {
	snapshot, err := store.ReadReceiptSnapshot(ctx, q, e.chainID, e.confirmationDepth, expect.TxHash)
	if err != nil {
		return fmt.Errorf("recheck terminal receipt %s: %w", expect.TxHash, err)
	}
	receipt := snapshot.Receipt
	if receipt == nil {
		return fmt.Errorf("%w: tx %s has no indexed receipt", errTerminalReceiptStale, expect.TxHash)
	}
	if !receipt.Canonical {
		return fmt.Errorf("%w: tx %s block %s is not canonical", errTerminalReceiptStale, expect.TxHash, receipt.BlockHash)
	}
	if !strings.EqualFold(receipt.BlockHash, expect.BlockHash) {
		return fmt.Errorf("%w: tx %s moved from observed block %s to %s", errTerminalReceiptStale, expect.TxHash, expect.BlockHash, receipt.BlockHash)
	}
	if receipt.BlockNumber > snapshot.ConfirmedTip {
		return fmt.Errorf("%w: tx %s block %d is above confirmed tip %d", errTerminalReceiptStale, expect.TxHash, receipt.BlockNumber, snapshot.ConfirmedTip)
	}
	reverted := receipt.Status != 1
	if reverted != expect.Failed {
		return fmt.Errorf("%w: tx %s receipt status changed to %d", errTerminalReceiptStale, expect.TxHash, receipt.Status)
	}
	return nil
}
