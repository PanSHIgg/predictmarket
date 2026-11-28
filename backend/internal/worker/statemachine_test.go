package worker

import (
	"testing"
	"time"
)

func TestDecideTxAction(t *testing.T) {
	const nonce = uint64(7)
	timeout := time.Minute
	canonical := func(status int64, block int64) *receiptView {
		return &receiptView{Status: status, BlockNumber: block, BlockHash: "0xabc", Canonical: true}
	}
	nonCanonical := func(status int64, block int64) *receiptView {
		return &receiptView{Status: status, BlockNumber: block, BlockHash: "0xdef", Canonical: false}
	}

	tests := []struct {
		name  string
		input txDecisionInput
		want  txDecision
	}{
		{
			name: "young broadcast without receipt waits",
			input: txDecisionInput{
				State: txStateSubmitted, HasBroadcast: true, BroadcastAge: time.Second,
				PendingNonce: nonce, TxNonce: nonce, TxTimeout: timeout,
			},
		},
		{
			name: "timeout with unchanged pending nonce resends same transaction",
			input: txDecisionInput{
				State: txStateSubmitted, HasBroadcast: true, BroadcastAge: timeout,
				PendingNonce: nonce, TxNonce: nonce, TxTimeout: timeout,
			},
			want: txDecision{Resend: true},
		},
		{
			name: "timeout with consumed nonce waits for indexer receipt",
			input: txDecisionInput{
				State: txStateSubmitted, HasBroadcast: true, BroadcastAge: timeout,
				PendingNonce: nonce + 1, TxNonce: nonce, TxTimeout: timeout,
			},
		},
		{
			name: "never broadcast resends",
			input: txDecisionInput{
				State: txStateSubmitted, PendingNonce: nonce, TxNonce: nonce, TxTimeout: timeout,
			},
			want: txDecision{Resend: true},
		},
		{
			name: "canonical success below confirmation depth is mined",
			input: txDecisionInput{
				State: txStateSubmitted, Receipt: canonical(1, 10), ConfirmedTip: 9,
				HasBroadcast: true, BroadcastAge: timeout, PendingNonce: nonce, TxNonce: nonce, TxTimeout: timeout,
			},
			want: txDecision{Mined: true},
		},
		{
			name: "canonical success at confirmation depth is confirmed",
			input: txDecisionInput{
				State: txStateMined, Receipt: canonical(1, 10), ConfirmedTip: 10,
				HasBroadcast: true, BroadcastAge: timeout, PendingNonce: nonce + 1, TxNonce: nonce, TxTimeout: timeout,
			},
			want: txDecision{Confirmed: true},
		},
		{
			name: "canonical revert is terminal failure",
			input: txDecisionInput{
				State: txStateSubmitted, Receipt: canonical(0, 10), ConfirmedTip: 10,
				HasBroadcast: true, BroadcastAge: timeout, PendingNonce: nonce + 1, TxNonce: nonce, TxTimeout: timeout,
			},
			want: txDecision{Failed: true},
		},
		{
			name: "canonical revert below confirmation depth is only mined",
			input: txDecisionInput{
				State: txStateSubmitted, Receipt: canonical(0, 10), ConfirmedTip: 8,
				HasBroadcast: true, BroadcastAge: timeout, PendingNonce: nonce + 1, TxNonce: nonce, TxTimeout: timeout,
			},
			want: txDecision{Mined: true},
		},
		{
			name: "noncanonical receipt regresses mined state",
			input: txDecisionInput{
				State: txStateMined, Receipt: nonCanonical(1, 10), ConfirmedTip: 8,
				HasBroadcast: true, BroadcastAge: time.Second, PendingNonce: nonce, TxNonce: nonce, TxTimeout: timeout,
			},
			want: txDecision{Regressed: true},
		},
		{
			name: "reorg plus timeout regresses and resends",
			input: txDecisionInput{
				State: txStateConfirmed, Receipt: nonCanonical(1, 10), ConfirmedTip: 8,
				HasBroadcast: true, BroadcastAge: timeout, PendingNonce: nonce, TxNonce: nonce, TxTimeout: timeout,
			},
			want: txDecision{Regressed: true, Resend: true},
		},
		{
			name: "noncanonical receipt before mined does not regress",
			input: txDecisionInput{
				State: txStateSubmitted, Receipt: nonCanonical(1, 10), ConfirmedTip: 8,
				HasBroadcast: true, BroadcastAge: time.Second, PendingNonce: nonce, TxNonce: nonce, TxTimeout: timeout,
			},
		},
		{
			name: "canonical receipt suppresses timeout resend",
			input: txDecisionInput{
				State: txStateSubmitted, Receipt: canonical(1, 10), ConfirmedTip: 9,
				HasBroadcast: true, BroadcastAge: timeout, PendingNonce: nonce, TxNonce: nonce, TxTimeout: timeout,
			},
			want: txDecision{Mined: true},
		},
		{
			name: "lower chain nonce does not resend",
			input: txDecisionInput{
				State: txStateSubmitted, HasBroadcast: true, BroadcastAge: timeout,
				PendingNonce: nonce - 1, TxNonce: nonce, TxTimeout: timeout,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := decideTxAction(test.input); got != test.want {
				t.Fatalf("decision mismatch: got %+v want %+v", got, test.want)
			}
		})
	}
}
