package worker

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"predictmarket/internal/bindings"
	"predictmarket/internal/chaincfg"
	"predictmarket/internal/store"
)

const relayLease = 10 * time.Minute

var (
	smartAccountABIOnce sync.Once
	smartAccountABI     abi.ABI
	smartAccountABIErr  error
	factoryABIOnce      sync.Once
	factoryABI          abi.ABI
	factoryABIErr       error
)

func parsedSmartAccountABI() (abi.ABI, error) {
	smartAccountABIOnce.Do(func() {
		parsed, err := bindings.SmartAccountMetaData.GetAbi()
		if err != nil {
			smartAccountABIErr = err
			return
		}
		smartAccountABI = *parsed
	})
	return smartAccountABI, smartAccountABIErr
}

func parsedFactoryABI() (abi.ABI, error) {
	factoryABIOnce.Do(func() {
		parsed, err := bindings.SmartAccountFactoryMetaData.GetAbi()
		if err != nil {
			factoryABIErr = err
			return
		}
		factoryABI = *parsed
	})
	return factoryABI, factoryABIErr
}

type relayPipeline struct {
	db        *store.DB
	executor  *executor
	manifest  *chaincfg.Manifest
	whitelist *relayWhitelist
	poll      time.Duration
	maxGas    uint64
	logger    *log.Logger
}

func newRelayPipeline(db *store.DB, executor *executor, manifest *chaincfg.Manifest, whitelist *relayWhitelist, poll time.Duration, maxGas uint64, logger *log.Logger) *relayPipeline {
	return &relayPipeline{db: db, executor: executor, manifest: manifest, whitelist: whitelist, poll: poll, maxGas: maxGas, logger: logger}
}

func (p *relayPipeline) run(ctx context.Context) error {
	if err := p.recoverActive(ctx); err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return err
	}
	for {
		var request *store.RelayRequest
		err := retryTransient(ctx, p.logger, "claim relay request", func() error {
			var err error
			request, err = claimRelayRequest(ctx, p.db.Pool, p.executor.chainID, relayLease)
			return err
		})
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		if request == nil {
			if err := sleepOrDone(ctx, p.poll); err != nil {
				return nil
			}
			continue
		}
		label := "relay request " + request.RequestID
		if err := retryTransient(ctx, p.logger, label, func() error {
			return p.processRequest(ctx, request)
		}); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("%s: %w", label, err)
		}
	}
}

// claimRelayRequest delegates to the shared store helper. Processing remains
// single-instance and serial, which is also why the deliberately simple lease
// semantics are safe.
func claimRelayRequest(ctx context.Context, q store.Querier, chainID int64, lease time.Duration) (*store.RelayRequest, error) {
	return store.ClaimRelayRequest(ctx, q, chainID, lease)
}

func (p *relayPipeline) recoverActive(ctx context.Context) error {
	var requests []store.RelayRequest
	if err := retryTransient(ctx, p.logger, "list active relay requests", func() error {
		var err error
		requests, err = store.ListActiveRelayRequests(ctx, p.db.Pool, p.executor.chainID)
		return err
	}); err != nil {
		return err
	}
	for i := range requests {
		request := requests[i]
		label := "recover relay request " + request.RequestID
		if err := retryTransient(ctx, p.logger, label, func() error {
			return p.processRequest(ctx, &request)
		}); err != nil {
			return err
		}
	}
	return nil
}

func (p *relayPipeline) processRequest(ctx context.Context, request *store.RelayRequest) error {
	current, err := store.GetRelayRequest(ctx, p.db.Pool, p.executor.chainID, request.RequestID)
	if err != nil {
		return err
	}
	if current == nil {
		return fmt.Errorf("relay request %s disappeared", request.RequestID)
	}
	if current.Status == store.RelayConfirmed || current.Status == store.RelayFailed {
		return nil
	}
	plan := txPlan{}
	hasPersisted, err := p.executor.hasPersistedTx(ctx, current.RequestID)
	if err != nil {
		return err
	}
	if !hasPersisted {
		plan, err = p.buildTxPlan(current)
		if err != nil {
			return p.failRequest(ctx, current, err.Error())
		}
		if err := p.validateCallAccountOwnership(ctx, current); err != nil {
			var lookup *relayOwnershipLookupError
			if errors.As(err, &lookup) {
				return err
			}
			return p.failRequest(ctx, current, err.Error())
		}
	}

	outcome, err := p.executor.execute(ctx, current.RequestID, plan, relayTxState(current.Status), "", p.callbacksForRequest(current.RequestID))
	if err != nil {
		var preflight *preflightError
		if errors.As(err, &preflight) {
			return p.failRequest(ctx, current, preflight.reason)
		}
		return err
	}
	if p.logger != nil {
		p.logger.Printf("relay request %s finished as %s tx=%s", current.RequestID, outcome.Status, outcome.TxHash)
	}
	return nil
}

func relayTxState(status string) txState {
	switch status {
	case store.RelaySubmitted:
		return txStateSubmitted
	case store.RelayConfirmed:
		return txStateConfirmed
	case store.RelayFailed:
		return txStateFailed
	default:
		return txStateNew
	}
}

type relayOwnershipLookupError struct{ err error }

func (err *relayOwnershipLookupError) Error() string {
	return "lookup smart account ownership: " + err.err.Error()
}

func (err *relayOwnershipLookupError) Unwrap() error { return err.err }

// validateCallAccountOwnership proves that a CALL recipient is a smart account
// deployed by the configured factory for the same owner named by the request.
// The check is deliberately uncached: it runs once before the signed worker
// transaction is first persisted, and avoiding a cache keeps factory redeploys
// and ownership edge cases from depending on invalidation policy.
func (p *relayPipeline) validateCallAccountOwnership(ctx context.Context, request *store.RelayRequest) error {
	if request.Kind != store.RelayKindCall {
		return nil
	}
	owner, err := parseEthereumAddress(request.Owner, "relay.owner")
	if err != nil {
		return err
	}
	account, err := parseEthereumAddress(request.Account, "relay.account")
	if err != nil {
		return err
	}
	factory, err := parseEthereumAddress(p.manifest.SmartAccountFactory, "manifest.smartAccountFactory")
	if err != nil {
		return err
	}
	caller, err := bindings.NewSmartAccountFactoryCaller(factory, p.executor.eth)
	if err != nil {
		return &relayOwnershipLookupError{err: fmt.Errorf("bind smart account factory %s: %w", factory, err)}
	}
	registeredOwner, err := caller.OwnerOf(&bind.CallOpts{Context: ctx}, account)
	if err != nil {
		return &relayOwnershipLookupError{err: fmt.Errorf("factory %s ownerOf(%s): %w", factory, account, err)}
	}
	if registeredOwner == (common.Address{}) || registeredOwner != owner {
		return fmt.Errorf("relay account %s does not belong to owner %s according to factory %s (ownerOf=%s)",
			account, owner, factory, registeredOwner)
	}
	return nil
}

// buildTxPlan constructs the exact calldata for a DEPLOY or CALL request. The
// v1 budget model is deliberately local to each request: gas limit/balance is
// enforced here, while cross-request sponsor budgeting remains an admission-time
// API responsibility and is not duplicated in this worker.
func (p *relayPipeline) buildTxPlan(request *store.RelayRequest) (txPlan, error) {
	owner, err := parseEthereumAddress(request.Owner, "relay.owner")
	if err != nil {
		return txPlan{}, err
	}
	if _, err := parseEthereumAddress(request.Account, "relay.account"); err != nil {
		return txPlan{}, err
	}

	switch request.Kind {
	case store.RelayKindDeploy:
		factory, err := parseEthereumAddress(p.manifest.SmartAccountFactory, "manifest.smartAccountFactory")
		if err != nil {
			return txPlan{}, err
		}
		parsed, err := parsedFactoryABI()
		if err != nil {
			return txPlan{}, fmt.Errorf("parse SmartAccountFactory ABI: %w", err)
		}
		calldata, err := parsed.Pack("createAccount", owner)
		if err != nil {
			return txPlan{}, fmt.Errorf("pack createAccount: %w", err)
		}
		return txPlan{To: factory, Data: calldata, MaxGas: p.maxGas, EnforceBudget: true}, nil

	case store.RelayKindCall:
		account, err := parseEthereumAddress(request.Account, "relay.account")
		if err != nil {
			return txPlan{}, err
		}
		target, err := parseEthereumAddress(request.Target, "relay.target")
		if err != nil {
			return txPlan{}, err
		}
		calldata, err := parseHexBytes(request.Data, "relay.data")
		if err != nil {
			return txPlan{}, err
		}
		if len(calldata) == 0 {
			return txPlan{}, fmt.Errorf("relay.data is empty")
		}
		if request.Nonce < 0 || request.Deadline < 0 {
			return txPlan{}, fmt.Errorf("relay nonce %d or deadline %d is negative", request.Nonce, request.Deadline)
		}
		relayer, err := parseEthereumAddress(request.Relayer, "relay.relayer")
		if err != nil {
			return txPlan{}, err
		}
		if relayer != p.executor.signerAddress() {
			return txPlan{}, fmt.Errorf("relay request authorizes relayer %s but worker signer is %s", relayer, p.executor.signerAddress())
		}
		signature, err := parseHexBytes(request.Signature, "relay.signature")
		if err != nil {
			return txPlan{}, err
		}
		if len(signature) == 0 {
			return txPlan{}, fmt.Errorf("relay.signature is empty")
		}
		if err := p.whitelist.validate(target, calldata); err != nil {
			return txPlan{}, err
		}
		parsed, err := parsedSmartAccountABI()
		if err != nil {
			return txPlan{}, fmt.Errorf("parse SmartAccount ABI: %w", err)
		}
		executeData, err := parsed.Pack("executeRelayed", target, calldata, big.NewInt(request.Nonce), big.NewInt(request.Deadline), relayer, signature)
		if err != nil {
			return txPlan{}, fmt.Errorf("pack executeRelayed: %w", err)
		}
		return txPlan{To: account, Data: executeData, MaxGas: p.maxGas, EnforceBudget: true}, nil
	default:
		return txPlan{}, fmt.Errorf("relay kind %q is invalid", request.Kind)
	}
}

func (p *relayPipeline) callbacksForRequest(requestID string) txCallbacks {
	update := func(ctx context.Context, status string, tx *types.Transaction, reason string) error {
		txHash := ""
		if tx != nil {
			txHash = strings.ToLower(tx.Hash().Hex())
		}
		if err := updateRelayStatusOnce(ctx, p.db, p.executor.chainID, requestID, status, txHash, reason, false); err != nil {
			return err
		}
		if p.logger != nil {
			p.logger.Printf("relay request %s: %s tx=%s", requestID, status, txHash)
		}
		return nil
	}
	return txCallbacks{
		OnSubmitted: func(ctx context.Context, tx *types.Transaction) error {
			return update(ctx, store.RelaySubmitted, tx, "")
		},
		OnConfirmed: func(ctx context.Context, tx *types.Transaction, receipt *store.Receipt) error {
			return updateTerminalRelayStatus(ctx, p.executor, requestID, store.RelayConfirmed, strings.ToLower(tx.Hash().Hex()), receiptBlockHash(receipt), "", false)
		},
		OnReorg: func(ctx context.Context, tx *types.Transaction, receipt *store.Receipt) error {
			reason := fmt.Sprintf("reorg: receipt block %s lost canonicality; waiting for re-inclusion", receiptBlockHash(receipt))
			// Relay has no public MINED state, so the row may already read
			// SUBMITTED. This transition is forced because the reorg fact and its
			// reason still need a new monotonic revision.
			return updateRelayStatusOnce(ctx, p.db, p.executor.chainID, requestID, store.RelaySubmitted, strings.ToLower(tx.Hash().Hex()), reason, true)
		},
		OnFailed: func(ctx context.Context, tx *types.Transaction, receipt *store.Receipt, reason string) error {
			return updateTerminalRelayStatus(ctx, p.executor, requestID, store.RelayFailed, strings.ToLower(tx.Hash().Hex()), receiptBlockHash(receipt), reason, true)
		},
	}
}

// updateTerminalRelayStatus applies the same write-time chain recheck as the
// settlement fact log before mutating the user-visible terminal relay state.
func updateTerminalRelayStatus(ctx context.Context, exec *executor, requestID, status, txHash, blockHash, reason string, failed bool) error {
	expect := terminalReceiptExpectation{TxHash: txHash, BlockHash: blockHash, Failed: failed}
	return exec.writeTerminalResult(ctx, expect, func(ctx context.Context, q store.Querier, validate func() error) error {
		current, err := store.GetRelayRequest(ctx, q, exec.chainID, requestID)
		if err != nil {
			return err
		}
		if current == nil {
			return fmt.Errorf("relay request %s not found", requestID)
		}
		if current.Status == status && strings.EqualFold(current.TxHash, txHash) {
			return nil
		}
		if err := validate(); err != nil {
			return err
		}
		return store.UpdateRelayStatus(ctx, q, exec.chainID, requestID, status, strings.ToLower(txHash), reason)
	})
}

func updateRelayStatusOnce(ctx context.Context, db *store.DB, chainID int64, requestID, status, txHash, reason string, force bool) error {
	current, err := store.GetRelayRequest(ctx, db.Pool, chainID, requestID)
	if err != nil {
		return err
	}
	if current == nil {
		return fmt.Errorf("relay request %s not found", requestID)
	}
	if !force && current.Status == status && strings.EqualFold(current.TxHash, txHash) {
		return nil
	}
	return store.UpdateRelayStatus(ctx, db.Pool, chainID, requestID, status, strings.ToLower(txHash), reason)
}

func (p *relayPipeline) failRequest(ctx context.Context, request *store.RelayRequest, reason string) error {
	if err := updateRelayStatusOnce(ctx, p.db, p.executor.chainID, request.RequestID, store.RelayFailed, "", reason, false); err != nil {
		return err
	}
	if p.logger != nil {
		p.logger.Printf("relay request %s failed: %s", request.RequestID, reason)
	}
	return nil
}
