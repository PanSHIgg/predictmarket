package worker

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"log"
	"math"
	"math/big"
	"strings"
	"time"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"

	"predictmarket/internal/store"
)

const confirmationPollInterval = 500 * time.Millisecond

type txPlan struct {
	To            common.Address
	Data          []byte
	MaxGas        uint64
	EnforceBudget bool
}

type txFinalStatus string

const (
	txFinalConfirmed txFinalStatus = "CONFIRMED"
	txFinalFailed    txFinalStatus = "FAILED"
)

type txOutcome struct {
	Status    txFinalStatus
	TxHash    string
	BlockHash string
	Reason    string
}

type txCallbacks struct {
	OnSubmitted func(context.Context, *types.Transaction) error
	OnMined     func(context.Context, *types.Transaction, *store.Receipt) error
	OnConfirmed func(context.Context, *types.Transaction, *store.Receipt) error
	OnReorg     func(context.Context, *types.Transaction, *store.Receipt) error
	OnFailed    func(context.Context, *types.Transaction, *store.Receipt, string) error
}

// preflightError is deterministic before any transaction is persisted. It is
// terminal for the business intent; RPC/connectivity errors are retried instead.
type preflightError struct{ reason string }

func (err *preflightError) Error() string { return err.reason }

func preflightf(format string, args ...any) *preflightError {
	return &preflightError{reason: fmt.Sprintf(format, args...)}
}

// executor is the shared transaction execution core for both pipelines. Its
// central invariant is persist-before-broadcast: nonce allocation, the signed
// transaction, and indexer tracking are committed in one database transaction
// before eth_sendRawTransaction is ever attempted.
type executor struct {
	db                *store.DB
	eth               *ethclient.Client
	chainID           int64
	chainIDBig        *big.Int
	pipeline          string
	key               *ecdsa.PrivateKey
	signer            common.Address
	txTimeout         time.Duration
	confirmationDepth int64
	logger            *log.Logger
}

func newExecutor(db *store.DB, eth *ethclient.Client, chainID int64, pipeline string, key *ecdsa.PrivateKey, txTimeout time.Duration, confirmationDepth int64, logger *log.Logger) *executor {
	return &executor{
		db:                db,
		eth:               eth,
		chainID:           chainID,
		chainIDBig:        big.NewInt(chainID),
		pipeline:          pipeline,
		key:               key,
		signer:            crypto.PubkeyToAddress(key.PublicKey),
		txTimeout:         txTimeout,
		confirmationDepth: confirmationDepth,
		logger:            logger,
	}
}

func (e *executor) signerAddress() common.Address { return e.signer }

// hasPersistedTx lets pipelines distinguish crash recovery from first-time
// construction. Validation and calldata building are skipped for recovered
// references: the signed bytes already committed are the authoritative intent.
func (e *executor) hasPersistedTx(ctx context.Context, refID string) (bool, error) {
	existing, err := store.WorkerTxsForRef(ctx, e.db.Pool, e.chainID, e.pipeline, refID)
	if err != nil {
		return false, err
	}
	return len(existing) != 0, nil
}

// execute prepares or recovers the single signed transaction for refID,
// broadcasts it when necessary, and blocks until the indexer reports a terminal
// canonical result or the caller cancels. It deliberately errors when multiple
// signed attempts exist for one reference: this design never creates a second
// nonce for an intent, so such rows mean operator-visible database corruption
// rather than a recoverable replacement transaction.
func (e *executor) execute(ctx context.Context, refID string, plan txPlan, initial txState, initialMinedBlockHash string, callbacks txCallbacks) (*txOutcome, error) {
	workerTx, tx, err := e.loadOrCreateTx(ctx, refID, plan)
	if err != nil {
		return nil, err
	}

	hasBroadcast := workerTx.BroadcastAt != nil
	lastBroadcast := time.Time{}
	if hasBroadcast {
		lastBroadcast = *workerTx.BroadcastAt
	}
	if !hasBroadcast {
		if err := e.broadcast(ctx, tx); err != nil {
			return nil, err
		}
		hasBroadcast = true
		lastBroadcast = time.Now()
	}

	state := initial
	if state == txStateNew {
		if callbacks.OnSubmitted != nil {
			if err := callbacks.OnSubmitted(ctx, tx); err != nil {
				return nil, err
			}
		}
		state = txStateSubmitted
	}
	return e.track(ctx, tx, state, initialMinedBlockHash, hasBroadcast, lastBroadcast, callbacks)
}

func (e *executor) loadOrCreateTx(ctx context.Context, refID string, plan txPlan) (*store.WorkerTx, *types.Transaction, error) {
	existing, err := store.WorkerTxsForRef(ctx, e.db.Pool, e.chainID, e.pipeline, refID)
	if err != nil {
		return nil, nil, err
	}
	if len(existing) > 1 {
		return nil, nil, fmt.Errorf("%s/%s has %d signed worker transactions; manual reconciliation required", e.pipeline, refID, len(existing))
	}
	if len(existing) == 1 {
		persisted := existing[0]
		var tx types.Transaction
		if err := tx.UnmarshalBinary(persisted.SignedTx); err != nil {
			return nil, nil, fmt.Errorf("decode persisted worker tx %s: %w", persisted.TxHash, err)
		}
		if !strings.EqualFold(tx.Hash().Hex(), persisted.TxHash) {
			return nil, nil, fmt.Errorf("persisted worker tx hash mismatch: row %s decoded %s", persisted.TxHash, tx.Hash())
		}
		if tx.Nonce() != uint64(persisted.Nonce) {
			return nil, nil, fmt.Errorf("persisted worker tx %s nonce mismatch: row %d decoded %d", persisted.TxHash, persisted.Nonce, tx.Nonce())
		}
		sender, err := types.Sender(types.NewEIP155Signer(e.chainIDBig), &tx)
		if err != nil {
			return nil, nil, fmt.Errorf("recover sender for persisted worker tx %s: %w", persisted.TxHash, err)
		}
		if sender != common.HexToAddress(persisted.Signer) {
			return nil, nil, fmt.Errorf("persisted worker tx %s signer mismatch: row %s recovered %s", persisted.TxHash, persisted.Signer, sender)
		}
		return &persisted, &tx, nil
	}
	return e.createTx(ctx, refID, plan)
}

func (e *executor) createTx(ctx context.Context, refID string, plan txPlan) (*store.WorkerTx, *types.Transaction, error) {
	gasLimit, gasPrice, err := e.prepareGas(ctx, plan)
	if err != nil {
		return nil, nil, err
	}
	chainNonce, err := e.eth.PendingNonceAt(ctx, e.signer)
	if err != nil {
		return nil, nil, fmt.Errorf("read pending nonce for %s: %w", e.signer, err)
	}
	if chainNonce > math.MaxInt64 {
		return nil, nil, fmt.Errorf("chain nonce %d overflows signer state", chainNonce)
	}

	dbTx, err := e.db.Pool.Begin(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("begin worker tx persistence: %w", err)
	}
	defer dbTx.Rollback(ctx) //nolint:errcheck // rollback after commit is a no-op

	if err := store.EnsureSignerState(ctx, dbTx, e.chainID, e.signer.Hex(), chainNonce); err != nil {
		return nil, nil, err
	}
	nonce, err := store.AllocateNonce(ctx, dbTx, e.chainID, e.signer.Hex())
	if err != nil {
		return nil, nil, err
	}
	if nonce < 0 {
		return nil, nil, fmt.Errorf("negative nonce %d allocated for %s", nonce, e.signer)
	}

	unsigned := types.NewTransaction(uint64(nonce), plan.To, big.NewInt(0), gasLimit, new(big.Int).Set(gasPrice), plan.Data)
	signed, err := types.SignTx(unsigned, types.NewEIP155Signer(e.chainIDBig), e.key)
	if err != nil {
		return nil, nil, fmt.Errorf("sign worker transaction: %w", err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		return nil, nil, fmt.Errorf("encode signed worker transaction: %w", err)
	}
	workerTx := &store.WorkerTx{
		ChainID:  e.chainID,
		TxHash:   strings.ToLower(signed.Hash().Hex()),
		Pipeline: e.pipeline,
		RefID:    refID,
		Signer:   strings.ToLower(e.signer.Hex()),
		Nonce:    nonce,
		SignedTx: raw,
	}
	if err := store.InsertWorkerTx(ctx, dbTx, *workerTx); err != nil {
		return nil, nil, err
	}
	if err := store.InsertTrackedTx(ctx, dbTx, store.TrackedTx{
		ChainID: e.chainID,
		TxHash:  workerTx.TxHash,
		Kind:    e.pipeline,
		RefID:   refID,
	}); err != nil {
		return nil, nil, err
	}
	if err := dbTx.Commit(ctx); err != nil {
		return nil, nil, fmt.Errorf("commit worker tx persistence: %w", err)
	}
	return workerTx, signed, nil
}

func (e *executor) prepareGas(ctx context.Context, plan txPlan) (uint64, *big.Int, error) {
	if len(plan.Data) == 0 {
		return 0, nil, preflightf("empty contract calldata")
	}
	code, err := e.eth.CodeAt(ctx, plan.To, nil)
	if err != nil {
		return 0, nil, fmt.Errorf("read target contract code %s: %w", plan.To, err)
	}
	if len(code) == 0 {
		return 0, nil, preflightf("target %s has no contract code", plan.To)
	}
	call := ethereum.CallMsg{From: e.signer, To: &plan.To, Data: plan.Data}
	if _, err := e.eth.CallContract(ctx, call, nil); err != nil {
		if reason, ok := revertReasonFromError(err); ok {
			return 0, nil, preflightf("simulation reverted: %s", reason)
		}
		return 0, nil, fmt.Errorf("simulate %s: %w", plan.To, err)
	}
	estimated, err := e.eth.EstimateGas(ctx, call)
	if err != nil {
		if reason, ok := revertReasonFromError(err); ok {
			return 0, nil, preflightf("gas estimation reverted: %s", reason)
		}
		// Insufficient operator funds are deliberately NOT terminal: balance is
		// infrastructure state, not a deterministic property of the request, so
		// the error stays transient and the pipeline retries until refilled.
		return 0, nil, fmt.Errorf("estimate gas for %s: %w", plan.To, err)
	}
	gasLimit := addGasMargin(estimated)
	if plan.MaxGas != 0 && gasLimit > plan.MaxGas {
		return 0, nil, preflightf("estimated gas %d (estimate %d plus 20%% margin) exceeds limit %d", gasLimit, estimated, plan.MaxGas)
	}
	gasPrice, err := e.eth.SuggestGasPrice(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("suggest gas price: %w", err)
	}
	if gasPrice == nil || gasPrice.Sign() < 0 {
		return 0, nil, fmt.Errorf("invalid gas price %v", gasPrice)
	}
	if plan.EnforceBudget {
		balance, err := e.eth.BalanceAt(ctx, e.signer, nil)
		if err != nil {
			return 0, nil, fmt.Errorf("read relayer balance: %w", err)
		}
		cost := new(big.Int).Mul(new(big.Int).SetUint64(gasLimit), gasPrice)
		if cost.Cmp(balance) > 0 {
			// Transient by design: a user relay request must never be
			// terminalized by the operator's temporary funding window.
			return 0, nil, fmt.Errorf("estimated gas cost %s wei exceeds relayer balance %s wei", cost, balance)
		}
	}
	return gasLimit, gasPrice, nil
}

// addGasMargin adds a 20% margin, rounded up, without floating point math.
func addGasMargin(estimate uint64) uint64 {
	margin := estimate / 5
	if estimate%5 != 0 {
		margin++
	}
	if math.MaxUint64-estimate < margin {
		return math.MaxUint64
	}
	return estimate + margin
}

func (e *executor) broadcast(ctx context.Context, tx *types.Transaction) error {
	if err := e.eth.SendTransaction(ctx, tx); err != nil && !isBenignSendError(err) {
		return fmt.Errorf("broadcast %s: %w", tx.Hash(), err)
	}
	if err := store.MarkWorkerTxBroadcast(ctx, e.db.Pool, e.chainID, tx.Hash().Hex()); err != nil {
		return err
	}
	return nil
}

// isBenignSendError treats proofs of prior acceptance as broadcast success.
// "nonce too low" is included deliberately: after a crash the transaction may
// already be mined while the indexer receipt has not been written yet. The
// confirmation loop, not a replacement nonce, is the safe way to resolve that.
func isBenignSendError(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "already known") ||
		strings.Contains(message, "known transaction") ||
		strings.Contains(message, "transaction already imported") ||
		strings.Contains(message, "nonce too low")
}

func (e *executor) track(ctx context.Context, tx *types.Transaction, initial txState, initialMinedBlockHash string, hasBroadcast bool, lastBroadcast time.Time, callbacks txCallbacks) (*txOutcome, error) {
	state := initial
	lastMinedBlockHash := strings.ToLower(initialMinedBlockHash)
	ticker := time.NewTicker(confirmationPollInterval)
	defer ticker.Stop()

	for {
		decision, receipt, err := e.observe(ctx, tx, state, hasBroadcast, lastBroadcast)
		if err != nil {
			return nil, err
		}

		if decision.Regressed && (state == txStateMined || state == txStateConfirmed) {
			if callbacks.OnReorg != nil {
				if err := callbacks.OnReorg(ctx, tx, receipt); err != nil {
					return nil, err
				}
			}
			state = txStateSubmitted
			// The regression itself is a new public revision. Any later canonical
			// inclusion must be published again even if the transaction returns to
			// the same block hash on a subsequent re-reorg.
			lastMinedBlockHash = ""
		}

		if decision.Failed {
			reason := e.onchainRevertReason(ctx, tx, receipt)
			if callbacks.OnFailed != nil {
				if err := callbacks.OnFailed(ctx, tx, receipt, reason); err != nil {
					return nil, err
				}
			}
			return &txOutcome{Status: txFinalFailed, TxHash: strings.ToLower(tx.Hash().Hex()), BlockHash: receiptBlockHash(receipt), Reason: reason}, nil
		}

		if decision.Mined || decision.Confirmed {
			minedBlockHash := receiptBlockHash(receipt)
			publishMined := state < txStateMined
			if !publishMined && minedBlockHash != "" && !strings.EqualFold(minedBlockHash, lastMinedBlockHash) {
				// Re-inclusion without a non-canonical gap still moves the receipt
				// to a different canonical block. The public MINED fact must follow
				// it instead of keeping the hash of the abandoned fork.
				publishMined = true
			}
			if publishMined {
				if callbacks.OnMined != nil {
					if err := callbacks.OnMined(ctx, tx, receipt); err != nil {
						return nil, err
					}
				}
				state = txStateMined
				lastMinedBlockHash = strings.ToLower(minedBlockHash)
			}
			if decision.Confirmed {
				if state != txStateConfirmed && callbacks.OnConfirmed != nil {
					if err := callbacks.OnConfirmed(ctx, tx, receipt); err != nil {
						return nil, err
					}
				}
				return &txOutcome{Status: txFinalConfirmed, TxHash: strings.ToLower(tx.Hash().Hex()), BlockHash: receiptBlockHash(receipt)}, nil
			}
		}

		if decision.Resend {
			if err := e.broadcast(ctx, tx); err != nil {
				return nil, err
			}
			lastBroadcast = time.Now()
			hasBroadcast = true
			if e.logger != nil {
				e.logger.Printf("%s tx %s timed out without a canonical receipt; rebroadcasting identical signed transaction", e.pipeline, tx.Hash())
			}
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}

func (e *executor) observe(ctx context.Context, tx *types.Transaction, state txState, hasBroadcast bool, lastBroadcast time.Time) (txDecision, *store.Receipt, error) {
	snapshot, err := store.ReadReceiptSnapshot(ctx, e.db.Pool, e.chainID, e.confirmationDepth, tx.Hash().Hex())
	if err != nil {
		return txDecision{}, nil, err
	}
	receipt := snapshot.Receipt
	confirmedTip := snapshot.ConfirmedTip

	age := time.Duration(0)
	if hasBroadcast {
		age = time.Since(lastBroadcast)
		if age < 0 {
			age = 0
		}
	}
	var pendingNonce uint64
	needNonce := hasBroadcast && e.txTimeout > 0 && age >= e.txTimeout && (receipt == nil || !receipt.Canonical)
	if needNonce {
		sender, senderErr := types.Sender(types.NewEIP155Signer(e.chainIDBig), tx)
		if senderErr != nil {
			return txDecision{}, nil, fmt.Errorf("recover sender before retry: %w", senderErr)
		}
		pendingNonce, err = e.eth.PendingNonceAt(ctx, sender)
		if err != nil {
			return txDecision{}, nil, fmt.Errorf("read pending nonce before retry: %w", err)
		}
	}

	var view *receiptView
	if receipt != nil {
		view = &receiptView{
			Status:      receipt.Status,
			BlockNumber: receipt.BlockNumber,
			BlockHash:   receipt.BlockHash,
			Canonical:   receipt.Canonical,
		}
	}
	decision := decideTxAction(txDecisionInput{
		State:        state,
		Receipt:      view,
		ConfirmedTip: confirmedTip,
		PendingNonce: pendingNonce,
		TxNonce:      tx.Nonce(),
		BroadcastAge: age,
		HasBroadcast: hasBroadcast,
		TxTimeout:    e.txTimeout,
	})
	return decision, receipt, nil
}

// onchainRevertReason makes a best-effort replay of the failed transaction at
// its canonical receipt block. A reverted transaction rolls back contract state,
// so the post-block state normally reproduces the same deterministic revert;
// when replay is unavailable the terminal failure remains generic rather than
// blocking finalization on an enrichment RPC call.
func (e *executor) onchainRevertReason(ctx context.Context, tx *types.Transaction, receipt *store.Receipt) string {
	const generic = "transaction reverted on-chain"
	if receipt == nil {
		return generic
	}
	call := ethereum.CallMsg{
		From:     e.signer,
		To:       tx.To(),
		Data:     tx.Data(),
		Gas:      tx.Gas(),
		GasPrice: tx.GasPrice(),
		Value:    tx.Value(),
	}
	_, err := e.eth.CallContract(ctx, call, big.NewInt(receipt.BlockNumber))
	if err == nil {
		return generic
	}
	if reason, ok := revertReasonFromError(err); ok {
		return generic + ": " + reason
	}
	return generic
}

func receiptBlockHash(receipt *store.Receipt) string {
	if receipt == nil {
		return ""
	}
	return strings.ToLower(receipt.BlockHash)
}

// retryTransient implements the required RPC/service retry posture: deterministic
// preflight errors and caller cancellation are returned immediately, everything
// else is retried with exponential backoff. Validation of user/intent input is
// done before this wrapper, so persistent retry here cannot turn bad input into
// an eventually-successful transaction.
func retryTransient(ctx context.Context, logger *log.Logger, label string, fn func() error) error {
	backoff := 250 * time.Millisecond
	for {
		err := fn()
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var preflight *preflightError
		if errors.As(err, &preflight) {
			return err
		}
		if logger != nil {
			logger.Printf("%s: transient error, retrying in %s: %v", label, backoff, err)
		}
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		backoff *= 2
		if backoff > 10*time.Second {
			backoff = 10 * time.Second
		}
	}
}

func sleepOrDone(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
