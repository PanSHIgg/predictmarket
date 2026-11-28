package worker

import (
	"encoding/hex"
	"math/big"
	"strings"
	"testing"

	"predictmarket/internal/protocol"
)

const testConditionID = "0x0000000000000000000000000000000000000000000000000000000000000001"

func validTestIntent() protocol.SettlementIntent {
	return protocol.SettlementIntent{
		BatchID:     "batch-test",
		ConditionID: testConditionID,
		Taker: protocol.SignedOrder{
			OrderHash: "0x8f8c8ae49c87535a4ff892d37aecd3375a4355f580d1aeffc62d638a5a2cddde",
			Order: protocol.Order{
				Salt:          "2",
				Maker:         "0x2B5AD5c4795c026514f8317c7a215E218DcCD6cF",
				TokenID:       "102",
				Side:          protocol.Buy,
				MakerAmount:   "2700000",
				TakerAmount:   "6000000",
				Deadline:      "1893456000",
				MaxFeeRateBps: 500,
			},
			Signature: "0x66658e04e0a839a64bbb2f4ec6e79d12479e22eeb9be10f2871c33c67a7464862561834b174b0b95af95ef8122b602fb8ca308b7bb46e58b75aaae04f66592db1b",
		},
		Fills: []protocol.MakerFill{
			{
				Maker: protocol.SignedOrder{
					OrderHash: "0xb2f81add735466d3530bf0f2a15f1dd239213ec910362e0ff142c6d69361a21b",
					Order: protocol.Order{
						Salt:          "1",
						Maker:         "0x7E5F4552091A69125d5DfCb7b8C2659029395Bdf",
						TokenID:       "101",
						Side:          protocol.Buy,
						MakerAmount:   "6000000",
						TakerAmount:   "10000000",
						Deadline:      "1893456000",
						MaxFeeRateBps: 500,
					},
					Signature: "0x9e73bfeca312689dadb2668bee523917352813284d5e1e791b7962d8b5eb72892f80f31dff6e4f04edad337c69a6135cd0ecd1b7539906ba27283c401b3ebef31b",
				},
				Shares:       "6000000",
				YesPriceTick: 60,
				Kind:         protocol.Mint,
			},
		},
	}
}

func mutateIntent(t *testing.T, mutate func(*protocol.SettlementIntent)) protocol.SettlementIntent {
	t.Helper()
	intent := validTestIntent()
	mutate(&intent)
	return intent
}

func TestBuildMatchOrdersCalldataValidFixtureShape(t *testing.T) {
	calldata, err := buildMatchOrdersCalldata(validTestIntent(), testConditionID)
	if err != nil {
		t.Fatalf("valid intent rejected: %v", err)
	}
	if len(calldata) < 4 {
		t.Fatalf("calldata too short: %d", len(calldata))
	}
	if got := hex.EncodeToString(calldata[:4]); got != "5fd8df21" {
		t.Fatalf("matchOrders selector: got %s want 5fd8df21", got)
	}
}

func TestBuildMatchOrdersCalldataValidation(t *testing.T) {
	overflow := new(big.Int).Lsh(big.NewInt(1), 256).String()
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)).String()

	tests := []struct {
		name      string
		mutate    func(*protocol.SettlementIntent)
		condition string
		wantErr   string
	}{
		{
			name: "max uint256 boundary accepted",
			mutate: func(intent *protocol.SettlementIntent) {
				intent.Taker.Order.Salt = maxUint256
			},
			condition: testConditionID,
		},
		{
			name: "uint256 overflow rejected",
			mutate: func(intent *protocol.SettlementIntent) {
				intent.Taker.Order.Salt = overflow
			},
			condition: testConditionID,
			wantErr:   "exceeds uint256",
		},
		{
			name: "non decimal rejected",
			mutate: func(intent *protocol.SettlementIntent) {
				intent.Taker.Order.TokenID = "12x"
			},
			condition: testConditionID,
			wantErr:   "decimal uint256",
		},
		{
			name: "negative decimal rejected",
			mutate: func(intent *protocol.SettlementIntent) {
				intent.Taker.Order.Deadline = "-1"
			},
			condition: testConditionID,
			wantErr:   "decimal uint256",
		},
		{
			name: "bad maker address rejected",
			mutate: func(intent *protocol.SettlementIntent) {
				intent.Taker.Order.Maker = "0x1234"
			},
			condition: testConditionID,
			wantErr:   "maker",
		},
		{
			name: "bad signature hex rejected",
			mutate: func(intent *protocol.SettlementIntent) {
				intent.Taker.Signature = "0xzz"
			},
			condition: testConditionID,
			wantErr:   "signature",
		},
		{
			name: "zero shares rejected",
			mutate: func(intent *protocol.SettlementIntent) {
				intent.Fills[0].Shares = "0"
			},
			condition: testConditionID,
			wantErr:   "shares",
		},
		{
			name: "share step rejected",
			mutate: func(intent *protocol.SettlementIntent) {
				intent.Fills[0].Shares = "10001"
			},
			condition: testConditionID,
			wantErr:   "multiple",
		},
		{
			name: "zero tick rejected",
			mutate: func(intent *protocol.SettlementIntent) {
				intent.Fills[0].YesPriceTick = 0
			},
			condition: testConditionID,
			wantErr:   "yesPriceTick",
		},
		{
			name: "hundred tick rejected",
			mutate: func(intent *protocol.SettlementIntent) {
				intent.Fills[0].YesPriceTick = 100
			},
			condition: testConditionID,
			wantErr:   "yesPriceTick",
		},
		{
			name:      "condition mismatch rejected",
			mutate:    func(intent *protocol.SettlementIntent) {},
			condition: "0x0000000000000000000000000000000000000000000000000000000000000002",
			wantErr:   "does not match",
		},
		{
			name: "empty fills rejected",
			mutate: func(intent *protocol.SettlementIntent) {
				intent.Fills = nil
			},
			condition: testConditionID,
			wantErr:   "fill count",
		},
		{
			name: "too many fills rejected",
			mutate: func(intent *protocol.SettlementIntent) {
				fill := intent.Fills[0]
				intent.Fills = make([]protocol.MakerFill, maxSettlementFills+1)
				for i := range intent.Fills {
					intent.Fills[i] = fill
				}
			},
			condition: testConditionID,
			wantErr:   "fill count",
		},
		{
			name: "kind mismatch rejected",
			mutate: func(intent *protocol.SettlementIntent) {
				intent.Fills[0].Kind = protocol.Merge
			},
			condition: testConditionID,
			wantErr:   "derive",
		},
		{
			name: "incompatible same side same token rejected",
			mutate: func(intent *protocol.SettlementIntent) {
				intent.Fills[0].Maker.Order.TokenID = intent.Taker.Order.TokenID
			},
			condition: testConditionID,
			wantErr:   "same token",
		},
		{
			name: "invalid side rejected",
			mutate: func(intent *protocol.SettlementIntent) {
				intent.Taker.Order.Side = protocol.Side(7)
			},
			condition: testConditionID,
			wantErr:   "side",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			intent := mutateIntent(t, test.mutate)
			calldata, err := buildMatchOrdersCalldata(intent, test.condition)
			if test.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if len(calldata) == 0 {
					t.Fatal("empty calldata")
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error containing %q", test.wantErr)
			}
			if !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("error %q does not contain %q", err, test.wantErr)
			}
		})
	}
}

func TestParseUint256DecimalStrictness(t *testing.T) {
	for _, value := range []string{"", " 1", "+1", "1.0", "0x10", "١٢٣"} {
		if _, err := parseUint256Decimal(value, "field"); err == nil {
			t.Fatalf("value %q unexpectedly accepted", value)
		}
	}
	for _, value := range []string{"0", "0001", "42"} {
		if _, err := parseUint256Decimal(value, "field"); err != nil {
			t.Fatalf("value %q rejected: %v", value, err)
		}
	}
}

func TestAddGasMargin(t *testing.T) {
	tests := []struct {
		in   uint64
		want uint64
	}{
		{in: 100, want: 120},
		{in: 101, want: 122},
		{in: 1, want: 2},
		{in: 0, want: 0},
	}
	for _, test := range tests {
		if got := addGasMargin(test.in); got != test.want {
			t.Fatalf("addGasMargin(%d)=%d want %d", test.in, got, test.want)
		}
	}
}
