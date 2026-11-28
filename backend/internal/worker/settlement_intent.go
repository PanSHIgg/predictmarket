package worker

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"

	"predictmarket/internal/bindings"
	"predictmarket/internal/protocol"
)

const (
	maxSettlementFills = 16 // mirrors DemoExchange.MAX_FILLS
	sizeStep           = 10_000
	priceScale         = 100
)

var (
	demoExchangeABIOnce sync.Once
	demoExchangeABI     abi.ABI
	demoExchangeABIErr  error
)

func parsedDemoExchangeABI() (abi.ABI, error) {
	demoExchangeABIOnce.Do(func() {
		parsed, err := bindings.DemoExchangeMetaData.GetAbi()
		if err != nil {
			demoExchangeABIErr = err
			return
		}
		demoExchangeABI = *parsed
	})
	return demoExchangeABI, demoExchangeABIErr
}

func parseSettlementIntent(raw []byte) (protocol.SettlementIntent, error) {
	var intent protocol.SettlementIntent
	if err := json.Unmarshal(raw, &intent); err != nil {
		return intent, fmt.Errorf("decode settlement intent JSON: %w", err)
	}
	return intent, nil
}

type convertedSignedOrder struct {
	order     bindings.IDemoExchangeOrder
	signature []byte
}

// buildMatchOrdersCalldata validates and converts the wire intent into the
// exact tuple encoding expected by DemoExchange.matchOrders. The generated
// binding structs are used deliberately so the tuple layout stays coupled to
// the abigen output, while transaction construction remains manual for
// persist-before-broadcast control.
func buildMatchOrdersCalldata(intent protocol.SettlementIntent, outboxConditionID string) ([]byte, error) {
	if len(intent.Fills) == 0 || len(intent.Fills) > maxSettlementFills {
		return nil, fmt.Errorf("fill count %d outside 1..%d", len(intent.Fills), maxSettlementFills)
	}
	conditionID, err := parseBytes32(intent.ConditionID, "intent.conditionId")
	if err != nil {
		return nil, err
	}
	outboxCondition, err := parseBytes32(outboxConditionID, "outbox.conditionId")
	if err != nil {
		return nil, err
	}
	if conditionID != outboxCondition {
		return nil, fmt.Errorf("outbox condition %s does not match intent condition %s", outboxConditionID, intent.ConditionID)
	}

	taker, err := convertSignedOrder(intent.Taker, "taker")
	if err != nil {
		return nil, err
	}
	fills := make([]bindings.IDemoExchangeMakerFill, len(intent.Fills))
	for i, wireFill := range intent.Fills {
		label := fmt.Sprintf("fills[%d]", i)
		if wireFill.YesPriceTick == 0 || wireFill.YesPriceTick >= priceScale {
			return nil, fmt.Errorf("%s.yesPriceTick %d outside 1..99", label, wireFill.YesPriceTick)
		}
		shares, err := parseUint256Decimal(wireFill.Shares, label+".shares")
		if err != nil {
			return nil, err
		}
		if shares.Sign() == 0 || new(big.Int).Mod(shares, big.NewInt(sizeStep)).Sign() != 0 {
			return nil, fmt.Errorf("%s.shares %s is zero or not a multiple of %d", label, wireFill.Shares, sizeStep)
		}
		if wireFill.Kind > protocol.Merge {
			return nil, fmt.Errorf("%s.kind %d is invalid", label, wireFill.Kind)
		}
		maker, err := convertSignedOrder(wireFill.Maker, label+".maker")
		if err != nil {
			return nil, err
		}
		derivedKind, err := deriveMatchKind(taker.order, maker.order)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", label, err)
		}
		if derivedKind != wireFill.Kind {
			return nil, fmt.Errorf("%s.kind is %d but orders derive %d", label, wireFill.Kind, derivedKind)
		}
		fills[i] = bindings.IDemoExchangeMakerFill{
			Maker:        maker.order,
			Signature:    maker.signature,
			Shares:       shares,
			YesPriceTick: wireFill.YesPriceTick,
		}
	}

	parsed, err := parsedDemoExchangeABI()
	if err != nil {
		return nil, fmt.Errorf("parse DemoExchange ABI: %w", err)
	}
	calldata, err := parsed.Pack("matchOrders", conditionID, taker.order, taker.signature, fills)
	if err != nil {
		return nil, fmt.Errorf("pack matchOrders: %w", err)
	}
	return calldata, nil
}

func convertSignedOrder(signed protocol.SignedOrder, label string) (convertedSignedOrder, error) {
	var converted convertedSignedOrder
	if signed.Order.Side != protocol.Buy && signed.Order.Side != protocol.Sell {
		return converted, fmt.Errorf("%s.order.side %d is invalid", label, signed.Order.Side)
	}
	var err error
	if converted.order.Salt, err = parseUint256Decimal(signed.Order.Salt, label+".order.salt"); err != nil {
		return converted, err
	}
	if converted.order.Maker, err = parseEthereumAddress(signed.Order.Maker, label+".order.maker"); err != nil {
		return converted, err
	}
	if converted.order.TokenId, err = parseUint256Decimal(signed.Order.TokenID, label+".order.tokenId"); err != nil {
		return converted, err
	}
	if converted.order.MakerAmount, err = parseUint256Decimal(signed.Order.MakerAmount, label+".order.makerAmount"); err != nil {
		return converted, err
	}
	if converted.order.TakerAmount, err = parseUint256Decimal(signed.Order.TakerAmount, label+".order.takerAmount"); err != nil {
		return converted, err
	}
	if converted.order.Deadline, err = parseUint256Decimal(signed.Order.Deadline, label+".order.deadline"); err != nil {
		return converted, err
	}
	converted.order.Side = uint8(signed.Order.Side)
	converted.order.MaxFeeRateBps = signed.Order.MaxFeeRateBps
	if converted.signature, err = parseHexBytes(signed.Signature, label+".signature"); err != nil {
		return converted, err
	}
	if len(converted.signature) == 0 {
		return converted, fmt.Errorf("%s.signature is empty", label)
	}
	return converted, nil
}

// deriveMatchKind mirrors DemoExchange._matchKind. The outbox kind is an
// expected-kind reconciliation field; rejecting a mismatch here avoids paying
// gas for an intent that would either revert or reconcile incorrectly downstream.
func deriveMatchKind(taker, maker bindings.IDemoExchangeOrder) (protocol.MatchKind, error) {
	sameToken := taker.TokenId.Cmp(maker.TokenId) == 0
	if taker.Side != maker.Side {
		if !sameToken {
			return 0, fmt.Errorf("opposite-side orders use different tokens")
		}
		return protocol.Complementary, nil
	}
	if sameToken {
		return 0, fmt.Errorf("same-side orders use the same token")
	}
	if taker.Side == uint8(protocol.Buy) {
		return protocol.Mint, nil
	}
	return protocol.Merge, nil
}

func parseUint256Decimal(value, field string) (*big.Int, error) {
	if value == "" {
		return nil, fmt.Errorf("%s is empty", field)
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return nil, fmt.Errorf("%s %q is not a decimal uint256", field, value)
		}
	}
	parsed, ok := new(big.Int).SetString(value, 10)
	if !ok {
		return nil, fmt.Errorf("%s %q is not a decimal uint256", field, value)
	}
	if parsed.BitLen() > 256 {
		return nil, fmt.Errorf("%s %q exceeds uint256", field, value)
	}
	return parsed, nil
}

func parseEthereumAddress(value, field string) (common.Address, error) {
	if len(value) != 42 || !strings.HasPrefix(strings.ToLower(value), "0x") || !common.IsHexAddress(value) {
		return common.Address{}, fmt.Errorf("%s %q is not a 0x-prefixed address", field, value)
	}
	return common.HexToAddress(value), nil
}

func parseBytes32(value, field string) ([32]byte, error) {
	var result [32]byte
	if len(value) != 66 || !strings.HasPrefix(strings.ToLower(value), "0x") {
		return result, fmt.Errorf("%s %q is not a 0x-prefixed bytes32", field, value)
	}
	decoded, err := hexutil.Decode(value)
	if err != nil || len(decoded) != 32 {
		return result, fmt.Errorf("%s %q is not valid hex bytes32", field, value)
	}
	copy(result[:], decoded)
	return result, nil
}

func parseHexBytes(value, field string) ([]byte, error) {
	if !strings.HasPrefix(strings.ToLower(value), "0x") {
		return nil, fmt.Errorf("%s is not 0x-prefixed hex", field)
	}
	decoded, err := hexutil.Decode(value)
	if err != nil {
		return nil, fmt.Errorf("%s is invalid hex: %w", field, err)
	}
	return decoded, nil
}
