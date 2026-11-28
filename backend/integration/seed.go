// Package integration contains the end-to-end harness exercising the indexer
// and worker against a real local Anvil chain and PostgreSQL. Tests in this
// package skip unless TEST_DATABASE_URL and TEST_RPC_URL are set.
package integration

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"predictmarket/internal/protocol"
	"predictmarket/internal/store"
	"predictmarket/internal/testchain"
)

// Unit is one collateral unit or one share in 6-decimal base units.
const Unit int64 = 1_000_000

// Actors are the integration personas backed by well-known Anvil keys.
type Actors struct {
	Deployer    common.Address
	MarketAdmin common.Address
	UmaAdmin    common.Address
	Operator    common.Address
	FeeReceiver common.Address
	Alice       common.Address
	Bob         common.Address
	AliceKey    *ecdsa.PrivateKey
	BobKey      *ecdsa.PrivateKey
	AdminKey    *ecdsa.PrivateKey
}

// LoadActors resolves the fixed account layout matching scripts usage:
// index 0 deployer/relayer, 1 market admin, 2 uma admin, 3 operator,
// 4 fee receiver, 8/9 Alice/Bob.
func LoadActors() (*Actors, error) {
	actors := &Actors{}
	keys := []struct {
		index int
		key   **ecdsa.PrivateKey
		addr  *common.Address
	}{
		{0, nil, &actors.Deployer},
		{1, &actors.AdminKey, &actors.MarketAdmin},
		{2, nil, &actors.UmaAdmin},
		{3, nil, &actors.Operator},
		{4, nil, &actors.FeeReceiver},
		{8, &actors.AliceKey, &actors.Alice},
		{9, &actors.BobKey, &actors.Bob},
	}
	for _, spec := range keys {
		key, addr, err := testchain.AnvilKey(spec.index)
		if err != nil {
			return nil, err
		}
		*spec.addr = addr
		if spec.key != nil {
			*spec.key = key
		}
	}
	return actors, nil
}

// SignedOrderPairs signs the canonical demo orders: Alice buys 10 YES at 0.60,
// Bob buys 6 NO with a 0.45 limit. The pair mints 6 shares at 0.60/0.40.
type SignedPair struct {
	Maker      protocol.SignedOrder
	Taker      protocol.SignedOrder
	MakerOrder testchain.OrderInput
	TakerOrder testchain.OrderInput
}

func signOrder(key *ecdsa.PrivateKey, chainID *big.Int, exchange common.Address, input testchain.OrderInput) (protocol.SignedOrder, error) {
	signature, hash, err := testchain.SignOrder(key, chainID, exchange, input)
	if err != nil {
		return protocol.SignedOrder{}, err
	}
	return protocol.SignedOrder{
		OrderHash: hash.Hex(),
		Order: protocol.Order{
			Salt:          input.Salt.String(),
			Maker:         input.Maker.Hex(),
			TokenID:       input.TokenID.String(),
			Side:          protocol.Side(input.Side),
			MakerAmount:   input.MakerAmount.String(),
			TakerAmount:   input.TakerAmount.String(),
			Deadline:      input.Deadline.String(),
			MaxFeeRateBps: input.MaxFeeRateBps,
		},
		Signature: "0x" + common.Bytes2Hex(signature),
	}, nil
}

// SignMintPair produces the MINT demo pair for one market.
func SignMintPair(actors *Actors, chainID *big.Int, exchange common.Address, market *testchain.CreatedMarket, deadline int64) (*SignedPair, error) {
	pair := &SignedPair{}
	pair.MakerOrder = testchain.OrderInput{
		Salt:          big.NewInt(1),
		Maker:         actors.Alice,
		TokenID:       market.YesTokenID,
		Side:          0, // buy YES 10 @ 0.60: quote 6.00
		MakerAmount:   big.NewInt(6 * Unit),
		TakerAmount:   big.NewInt(10 * Unit),
		Deadline:      big.NewInt(deadline),
		MaxFeeRateBps: 500,
	}
	pair.TakerOrder = testchain.OrderInput{
		Salt:          big.NewInt(2),
		Maker:         actors.Bob,
		TokenID:       market.NoTokenID,
		Side:          0, // buy NO 6 @ 0.45 limit: quote 2.70
		MakerAmount:   big.NewInt(27 * Unit / 10),
		TakerAmount:   big.NewInt(6 * Unit),
		Deadline:      big.NewInt(deadline),
		MaxFeeRateBps: 500,
	}
	var err error
	pair.Maker, err = signOrder(actors.AliceKey, chainID, exchange, pair.MakerOrder)
	if err != nil {
		return nil, fmt.Errorf("sign maker: %w", err)
	}
	pair.Taker, err = signOrder(actors.BobKey, chainID, exchange, pair.TakerOrder)
	if err != nil {
		return nil, fmt.Errorf("sign taker: %w", err)
	}
	return pair, nil
}

// MintIntent builds the settlement intent minting 6 shares at YES 0.60/NO 0.40.
func MintIntent(pair *SignedPair, conditionID common.Hash) protocol.SettlementIntent {
	return protocol.SettlementIntent{
		BatchID:     fmt.Sprintf("e2e-mint-%d", time.Now().UnixNano()),
		ConditionID: conditionID.Hex(),
		Taker:       pair.Taker,
		Fills: []protocol.MakerFill{
			{
				Maker:        pair.Maker,
				Shares:       big.NewInt(6 * Unit).String(),
				YesPriceTick: 60,
				Kind:         protocol.Mint,
			},
		},
	}
}

// InsertIntent serializes one settlement intent into the outbox the way the
// future API order writer will.
func InsertIntent(ctx context.Context, db *store.DB, chainID int64, exchange common.Address, intent protocol.SettlementIntent) error {
	payload, err := json.Marshal(intent)
	if err != nil {
		return fmt.Errorf("marshal intent: %w", err)
	}
	return store.InsertOutboxBatch(ctx, db.Pool, store.OutboxBatch{
		BatchID:     intent.BatchID,
		ChainID:     chainID,
		Exchange:    exchange.Hex(),
		ConditionID: intent.ConditionID,
		Intent:      payload,
	})
}
