package worker

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/jackc/pgx/v5/pgconn"

	"predictmarket/internal/chaincfg"
	"predictmarket/internal/store"
)

const settlementLease = 10 * time.Minute

type settlementPipeline struct {
	db       *store.DB
	executor *executor
	manifest *chaincfg.Manifest
	poll     time.Duration
	logger   *log.Logger
}

func newSettlementPipeline(db *store.DB, executor *executor, manifest *chaincfg.Manifest, poll time.Duration, logger *log.Logger) *settlementPipeline {
	return &settlementPipeline{db: db, executor: executor, manifest: manifest, poll: poll, logger: logger}
}

func (p *settlementPipeline) run(ctx context.Context) error {
	if err := p.recoverInFlight(ctx); err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return err
	}
	for {
		var batch *store.OutboxBatch
		err := retryTransient(ctx, p.logger, "claim settlement batch", func() error {
			var err error
			batch, err = store.ClaimOutboxBatch(ctx, p.db.Pool, p.executor.chainID, settlementLease)
			return err
		})
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		if batch == nil {
			if err := sleepOrDone(ctx, p.poll); err != nil {
				return nil
			}
			continue
		}
		label := "settlement batch " + batch.BatchID
		if err := retryTransient(ctx, p.logger, label, func() error {
			return p.processBatch(ctx, batch)
		}); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("%s: %w", label, err)
		}
	}
}

func (p *settlementPipeline) recoverInFlight(ctx context.Context) error {
	var batches []store.OutboxBatch
	if err := retryTransient(ctx, p.logger, "list in-flight settlement batches", func() error {
		var err error
		batches, err = store.ListInFlightBatches(ctx, p.db.Pool, p.executor.chainID)
		return err
	}); err != nil {
		return err
	}
	for i := range batches {
		batch := batches[i]
		label := "recover settlement batch " + batch.BatchID
		if err := retryTransient(ctx, p.logger, label, func() error {
			return p.processBatch(ctx, &batch)
		}); err != nil {
			return err
		}
	}
	return nil
}

func (p *settlementPipeline) processBatch(ctx context.Context, batch *store.OutboxBatch) error {
	latest, err := store.LatestSettlementResult(ctx, p.db.Pool, batch.BatchID)
	if err != nil {
		return err
	}
	if latest != nil {
		switch latest.Status {
		case store.ResultFailed:
			// Crash recovery can reach this point after the failure fact was
			// appended but before the outbox row was finished.
			return store.FinishOutboxBatch(ctx, p.db.Pool, p.executor.chainID, batch.BatchID, store.OutboxFailed)
		case store.ResultConfirmed:
			return store.FinishOutboxBatch(ctx, p.db.Pool, p.executor.chainID, batch.BatchID, store.OutboxDone)
		}
	}

	plan := txPlan{}
	hasPersisted, err := p.executor.hasPersistedTx(ctx, batch.BatchID)
	if err != nil {
		return err
	}
	if !hasPersisted {
		intent, err := parseSettlementIntent(batch.Intent)
		if err != nil {
			return p.failBatch(ctx, batch, err.Error())
		}
		if intent.BatchID != batch.BatchID {
			return p.failBatch(ctx, batch, fmt.Sprintf("outbox batch %s does not match intent batch %s", batch.BatchID, intent.BatchID))
		}
		calldata, err := buildMatchOrdersCalldata(intent, batch.ConditionID)
		if err != nil {
			return p.failBatch(ctx, batch, "invalid settlement intent: "+err.Error())
		}
		exchange, err := parseEthereumAddress(batch.Exchange, "outbox.exchange")
		if err != nil {
			return p.failBatch(ctx, batch, err.Error())
		}
		if !p.isManifestExchange(exchange.Hex()) {
			return p.failBatch(ctx, batch, fmt.Sprintf("exchange %s is not in the deployment manifest", batch.Exchange))
		}
		plan = txPlan{To: exchange, Data: calldata}
	}

	callbacks := p.callbacks(batch.BatchID)
	outcome, err := p.executor.execute(ctx, batch.BatchID, plan, settlementTxState(latest), settlementMinedBlockHash(latest), callbacks)
	if err != nil {
		var preflight *preflightError
		if errors.As(err, &preflight) {
			return p.failBatch(ctx, batch, preflight.reason)
		}
		return err
	}
	switch outcome.Status {
	case txFinalConfirmed:
		if err := store.FinishOutboxBatch(ctx, p.db.Pool, p.executor.chainID, batch.BatchID, store.OutboxDone); err != nil {
			return err
		}
		if p.logger != nil {
			p.logger.Printf("settlement batch %s confirmed in %s", batch.BatchID, outcome.TxHash)
		}
		return nil
	case txFinalFailed:
		return store.FinishOutboxBatch(ctx, p.db.Pool, p.executor.chainID, batch.BatchID, store.OutboxFailed)
	default:
		return fmt.Errorf("settlement batch %s ended with unexpected status %s", batch.BatchID, outcome.Status)
	}
}

func (p *settlementPipeline) isManifestExchange(address string) bool {
	for _, profile := range p.manifest.Profiles {
		if strings.EqualFold(profile.Exchange, address) {
			return true
		}
	}
	return false
}

func settlementTxState(latest *store.SettlementResultRow) txState {
	if latest == nil {
		return txStateNew
	}
	switch latest.Status {
	case store.ResultSubmitted:
		return txStateSubmitted
	case store.ResultMined:
		return txStateMined
	case store.ResultConfirmed:
		return txStateConfirmed
	case store.ResultFailed:
		return txStateFailed
	default:
		return txStateNew
	}
}

// settlementMinedBlockHash reconstructs the last publicly mined canonical
// block after a restart. Only a latest MINED row carries an active mined
// publication: a subsequent SUBMITTED regression revision intentionally resets
// this memory so re-inclusion is announced even if it lands in the same block.
func settlementMinedBlockHash(latest *store.SettlementResultRow) string {
	if latest == nil || latest.Status != store.ResultMined {
		return ""
	}
	return latest.BlockHash
}

func (p *settlementPipeline) callbacks(batchID string) txCallbacks {
	appendResult := func(ctx context.Context, status string, tx *types.Transaction, receipt *store.Receipt, reason string) error {
		result := store.SettlementResultRow{
			BatchID: batchID,
			Status:  status,
			TxHash:  strings.ToLower(tx.Hash().Hex()),
			Reason:  reason,
		}
		if receipt != nil {
			result.BlockHash = strings.ToLower(receipt.BlockHash)
		}
		var err error
		if result.TxHash != "" && (result.Status == store.ResultConfirmed || result.Status == store.ResultFailed) {
			err = appendTerminalSettlementResult(ctx, p.executor, result)
		} else {
			err = appendSettlementResult(ctx, p.db, result)
		}
		if err != nil {
			return err
		}
		if p.logger != nil {
			p.logger.Printf("settlement batch %s: %s tx=%s block=%s", batchID, status, result.TxHash, result.BlockHash)
		}
		return nil
	}
	return txCallbacks{
		OnSubmitted: func(ctx context.Context, tx *types.Transaction) error {
			return appendResult(ctx, store.ResultSubmitted, tx, nil, "")
		},
		OnMined: func(ctx context.Context, tx *types.Transaction, receipt *store.Receipt) error {
			return appendResult(ctx, store.ResultMined, tx, receipt, "")
		},
		OnConfirmed: func(ctx context.Context, tx *types.Transaction, receipt *store.Receipt) error {
			return appendResult(ctx, store.ResultConfirmed, tx, receipt, "")
		},
		OnReorg: func(ctx context.Context, tx *types.Transaction, receipt *store.Receipt) error {
			reason := fmt.Sprintf("reorg: receipt block %s lost canonicality; waiting for re-inclusion", receiptBlockHash(receipt))
			return appendResult(ctx, store.ResultSubmitted, tx, receipt, reason)
		},
		OnFailed: func(ctx context.Context, tx *types.Transaction, receipt *store.Receipt, reason string) error {
			return appendResult(ctx, store.ResultFailed, tx, receipt, reason)
		},
	}
}

// appendSettlementResult retries the read-dedupe-insert sequence when a
// concurrent writer wins the revision race: max(revision)+1 is computed inside
// the INSERT, so two writers can allocate the same revision and the loser
// fails with 23505. Re-reading latest on retry either dedupes against the
// winner's row or allocates the next revision.
func appendSettlementResult(ctx context.Context, db *store.DB, result store.SettlementResultRow) error {
	var err error
	for attempt := 0; attempt < 4; attempt++ {
		err = appendSettlementResultOnce(ctx, db, result)
		var pgErr *pgconn.PgError
		if err == nil || !errors.As(err, &pgErr) || pgErr.Code != "23505" {
			return err
		}
	}
	return err
}

func appendSettlementResultOnce(ctx context.Context, db *store.DB, result store.SettlementResultRow) error {
	latest, err := store.LatestSettlementResult(ctx, db.Pool, result.BatchID)
	if err != nil {
		return err
	}
	if duplicateSettlementResult(latest, result) {
		return nil
	}
	result.TxHash = strings.ToLower(result.TxHash)
	result.BlockHash = strings.ToLower(result.BlockHash)
	return store.AppendSettlementResult(ctx, db.Pool, result)
}

// duplicateSettlementResult is the idempotency rule shared by ordinary and
// chain-validated writes. Terminal failures dedupe on status alone because the
// revert reason is enriched by a best-effort replay RPC whose exact text may
// change between retries.
func duplicateSettlementResult(latest *store.SettlementResultRow, result store.SettlementResultRow) bool {
	if latest == nil || latest.Status != result.Status {
		return false
	}
	if result.Status == store.ResultFailed {
		return true
	}
	return strings.EqualFold(latest.TxHash, result.TxHash) &&
		strings.EqualFold(latest.BlockHash, result.BlockHash) &&
		latest.Reason == result.Reason
}

// appendTerminalSettlementResult is the chain-authorized terminal write. It
// uses the same retry shape as the ordinary append path, but every attempt
// revalidates the canonical receipt inside the database transaction that
// appends the terminal revision.
func appendTerminalSettlementResult(ctx context.Context, exec *executor, result store.SettlementResultRow) error {
	var err error
	for attempt := 0; attempt < 4; attempt++ {
		err = appendTerminalSettlementResultOnce(ctx, exec, result)
		var pgErr *pgconn.PgError
		if err == nil || !errors.As(err, &pgErr) || pgErr.Code != "23505" {
			return err
		}
	}
	return err
}

func appendTerminalSettlementResultOnce(ctx context.Context, exec *executor, result store.SettlementResultRow) error {
	result.TxHash = strings.ToLower(result.TxHash)
	result.BlockHash = strings.ToLower(result.BlockHash)
	expect := terminalReceiptExpectation{
		TxHash:    result.TxHash,
		BlockHash: result.BlockHash,
		Failed:    result.Status == store.ResultFailed,
	}
	return exec.writeTerminalResult(ctx, expect, func(ctx context.Context, q store.Querier, validate func() error) error {
		latest, err := store.LatestSettlementResult(ctx, q, result.BatchID)
		if err != nil {
			return err
		}
		if duplicateSettlementResult(latest, result) {
			return nil
		}
		if err := validate(); err != nil {
			return err
		}
		return store.AppendSettlementResult(ctx, q, result)
	})
}

func (p *settlementPipeline) failBatch(ctx context.Context, batch *store.OutboxBatch, reason string) error {
	if err := appendSettlementResult(ctx, p.db, store.SettlementResultRow{
		BatchID: batch.BatchID,
		Status:  store.ResultFailed,
		Reason:  reason,
	}); err != nil {
		return err
	}
	if err := store.FinishOutboxBatch(ctx, p.db.Pool, p.executor.chainID, batch.BatchID, store.OutboxFailed); err != nil {
		return err
	}
	if p.logger != nil {
		p.logger.Printf("settlement batch %s failed: %s", batch.BatchID, reason)
	}
	return nil
}
