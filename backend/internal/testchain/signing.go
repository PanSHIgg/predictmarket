// Package testchain provides test-only helpers for the integration harness:
// EIP-712 order and wallet-call signing matching the deployed contracts, plus
// well-known Anvil development accounts. None of this runs in production paths.
package testchain

import (
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	ethmath "github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
)

// Well-known Anvil development accounts. These keys are public test vectors
// and must never be used outside local chains.
var AnvilKeys = []string{
	"0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80",
	"0x59c6995e998f97a5a0044966f0945389dc9e86dae88c7a8412f4603b6b78690d",
	"0x5de4111afa1a4b94908f83103eb1f1706367c2e68ca870fc3fb9a804cdab365a",
	"0x7c852118294e51e653712a81e05800f419141751be58f605c371e15141b007a6",
	"0x47e179ec197488593b187f80a00eb0da91f1b9d0b13f8733639f19c30a34926a",
	"0x8b3a350cf5c34c9194ca85829a2df0ec3153be0318b5e2d3348e872092edffba",
	"0x92db14e403b83dfe3df233f83dfa3a0d7096f21ca9b0d6d6b8d88b2b4ec1564e",
	"0x4bbbf85ce3377467afe5d46f804f221813b2bb87f24d81f60f1fcdbf7cbf4356",
	"0xdbda1821b80551c9d65939329250298aa3472ba22feea921c0cf5d620ea67b97",
	"0x2a871d0798f97d79848a013d4936a73bf4cc922c825d33c1cf7073dff6d409c6",
}

// AnvilKey parses one of the development keys by index.
func AnvilKey(index int) (*ecdsa.PrivateKey, common.Address, error) {
	if index < 0 || index >= len(AnvilKeys) {
		return nil, common.Address{}, fmt.Errorf("anvil key index %d out of range", index)
	}
	key, err := crypto.HexToECDSA(strings.TrimPrefix(AnvilKeys[index], "0x"))
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("parse anvil key %d: %w", index, err)
	}
	return key, crypto.PubkeyToAddress(key.PublicKey), nil
}

// OrderInput is the signing view of a v2 exchange order.
type OrderInput struct {
	Salt          *big.Int
	Maker         common.Address
	TokenID       *big.Int
	Side          uint8
	MakerAmount   *big.Int
	TakerAmount   *big.Int
	Deadline      *big.Int
	MaxFeeRateBps uint16
}

var orderTypes = apitypes.Types{
	"EIP712Domain": {
		{Name: "name", Type: "string"},
		{Name: "version", Type: "string"},
		{Name: "chainId", Type: "uint256"},
		{Name: "verifyingContract", Type: "address"},
	},
	"Order": {
		{Name: "salt", Type: "uint256"},
		{Name: "maker", Type: "address"},
		{Name: "tokenId", Type: "uint256"},
		{Name: "side", Type: "uint8"},
		{Name: "makerAmount", Type: "uint256"},
		{Name: "takerAmount", Type: "uint256"},
		{Name: "deadline", Type: "uint256"},
		{Name: "maxFeeRateBps", Type: "uint16"},
	},
}

// SignOrder produces the EIP-712 v2 order signature matching DemoExchange.
func SignOrder(key *ecdsa.PrivateKey, chainID *big.Int, exchange common.Address, order OrderInput) (signature []byte, hash common.Hash, err error) {
	typedData := apitypes.TypedData{
		Types:       orderTypes,
		PrimaryType: "Order",
		Domain: apitypes.TypedDataDomain{
			Name:              "PredictMarket CTF Exchange",
			Version:           "2",
			ChainId:           (*ethmath.HexOrDecimal256)(chainID),
			VerifyingContract: exchange.Hex(),
		},
		Message: apitypes.TypedDataMessage{
			"salt":          order.Salt,
			"maker":         order.Maker.Hex(),
			"tokenId":       order.TokenID,
			"side":          new(big.Int).SetUint64(uint64(order.Side)),
			"makerAmount":   order.MakerAmount,
			"takerAmount":   order.TakerAmount,
			"deadline":      order.Deadline,
			"maxFeeRateBps": new(big.Int).SetUint64(uint64(order.MaxFeeRateBps)),
		},
	}
	return signTypedData(key, typedData)
}

var walletCallTypes = apitypes.Types{
	"EIP712Domain": {
		{Name: "name", Type: "string"},
		{Name: "version", Type: "string"},
		{Name: "chainId", Type: "uint256"},
		{Name: "verifyingContract", Type: "address"},
	},
	"WalletCall": {
		{Name: "target", Type: "address"},
		{Name: "dataHash", Type: "bytes32"},
		{Name: "nonce", Type: "uint256"},
		{Name: "deadline", Type: "uint256"},
		{Name: "relayer", Type: "address"},
	},
}

// SignWalletCall produces the EIP-712 WalletCall signature matching
// SmartAccount.executeRelayed. The verifying contract is the smart account.
func SignWalletCall(key *ecdsa.PrivateKey, chainID *big.Int, account common.Address, target common.Address, data []byte, nonce, deadline *big.Int, relayer common.Address) ([]byte, error) {
	dataHash := crypto.Keccak256Hash(data)
	typedData := apitypes.TypedData{
		Types:       walletCallTypes,
		PrimaryType: "WalletCall",
		Domain: apitypes.TypedDataDomain{
			Name:              "PredictMarket Smart Account",
			Version:           "1",
			ChainId:           (*ethmath.HexOrDecimal256)(chainID),
			VerifyingContract: account.Hex(),
		},
		Message: apitypes.TypedDataMessage{
			"target":   target.Hex(),
			"dataHash": dataHash.Hex(),
			"nonce":    nonce,
			"deadline": deadline,
			"relayer":  relayer.Hex(),
		},
	}
	signature, _, err := signTypedData(key, typedData)
	return signature, err
}

func signTypedData(key *ecdsa.PrivateKey, typedData apitypes.TypedData) ([]byte, common.Hash, error) {
	digest, _, err := apitypes.TypedDataAndHash(typedData)
	if err != nil {
		return nil, common.Hash{}, fmt.Errorf("hash typed data: %w", err)
	}
	signature, err := crypto.Sign(digest, key)
	if err != nil {
		return nil, common.Hash{}, fmt.Errorf("sign typed data: %w", err)
	}
	if signature[64] < 27 {
		signature[64] += 27
	}
	return signature, common.BytesToHash(digest), nil
}
