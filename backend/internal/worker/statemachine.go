package worker

import "time"

// txState is the worker-local lifecycle of one signed transaction. Business
// statuses are derived from it by the settlement and relay pipelines.
type txState uint8

const (
	txStateNew txState = iota
	txStateSubmitted
	txStateMined
	txStateConfirmed
	txStateFailed
)

// receiptView is the indexer receipt fact needed by the transaction state
// machine. Canonicality is derived by the store's join to chain_blocks.
type receiptView struct {
	Status      int64
	BlockNumber int64
	BlockHash   string
	Canonical   bool
}

type txDecisionInput struct {
	State        txState
	Receipt      *receiptView
	ConfirmedTip int64
	PendingNonce uint64
	TxNonce      uint64
	BroadcastAge time.Duration
	HasBroadcast bool
	TxTimeout    time.Duration
}

// txDecision is intentionally a set of facts rather than one enum: a deeply
// confirmed receipt also implies MINED, and a reorged receipt can coincide
// with a timeout that requires rebroadcasting the same signed transaction.
type txDecision struct {
	Regressed bool
	Mined     bool
	Confirmed bool
	Failed    bool
	Resend    bool
}

// decideTxAction is the pure transaction state machine. It never authorizes a
// nonce change: a timeout is actionable only while the chain pending nonce is
// still exactly this transaction's nonce, and the executor always rebroadcasts
// the identical signed transaction bytes. Reverted receipts are deliberately
// symmetric to successful ones: revert-ness is not fork-deterministic because
// preceding state differs across forks, so failure only becomes terminal at
// the confirmation depth and remains regressable while shallow.
func decideTxAction(input txDecisionInput) txDecision {
	var decision txDecision

	if input.Receipt != nil && input.Receipt.Canonical {
		if input.Receipt.BlockNumber <= input.ConfirmedTip {
			if input.Receipt.Status != 1 {
				decision.Failed = true
			} else {
				decision.Confirmed = true
			}
		} else {
			decision.Mined = true
		}
		return decision
	}

	if input.Receipt != nil && !input.Receipt.Canonical &&
		(input.State == txStateMined || input.State == txStateConfirmed) {
		decision.Regressed = true
	}

	if !input.HasBroadcast {
		decision.Resend = true
		return decision
	}
	if input.TxTimeout > 0 && input.BroadcastAge >= input.TxTimeout && input.PendingNonce == input.TxNonce {
		decision.Resend = true
	}
	return decision
}
