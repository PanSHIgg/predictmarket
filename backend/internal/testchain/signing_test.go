package testchain

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// The vectors come from spec/fixtures/binary-mint.json, cross-checked offline
// by scripts/check-order-fixture.py and the contract test suite.
func TestSignOrderMatchesFixtureHash(t *testing.T) {
	key, _, err := AnvilKey(1)
	if err != nil {
		t.Fatal(err)
	}
	order := OrderInput{
		Salt:          big.NewInt(1),
		Maker:         common.HexToAddress("0x7E5F4552091A69125d5DfCb7b8C2659029395Bdf"),
		TokenID:       big.NewInt(101),
		Side:          0,
		MakerAmount:   big.NewInt(6000000),
		TakerAmount:   big.NewInt(10000000),
		Deadline:      big.NewInt(1893456000),
		MaxFeeRateBps: 500,
	}
	_, hash, err := SignOrder(key, big.NewInt(31337), common.HexToAddress("0x0000000000000000000000000000000000004031"), order)
	if err != nil {
		t.Fatal(err)
	}
	want := common.HexToHash("0xb2f81add735466d3530bf0f2a15f1dd239213ec910362e0ff142c6d69361a21b")
	if hash != want {
		t.Fatalf("order hash mismatch: got %s want %s", hash, want)
	}
}

func TestSignOrderMatchesFixtureTakerHash(t *testing.T) {
	key, _, err := AnvilKey(1)
	if err != nil {
		t.Fatal(err)
	}
	order := OrderInput{
		Salt:          big.NewInt(2),
		Maker:         common.HexToAddress("0x2B5AD5c4795c026514f8317c7a215E218DcCD6cF"),
		TokenID:       big.NewInt(102),
		Side:          0,
		MakerAmount:   big.NewInt(2700000),
		TakerAmount:   big.NewInt(6000000),
		Deadline:      big.NewInt(1893456000),
		MaxFeeRateBps: 500,
	}
	_, hash, err := SignOrder(key, big.NewInt(31337), common.HexToAddress("0x0000000000000000000000000000000000004031"), order)
	if err != nil {
		t.Fatal(err)
	}
	want := common.HexToHash("0x8f8c8ae49c87535a4ff892d37aecd3375a4355f580d1aeffc62d638a5a2cddde")
	if hash != want {
		t.Fatalf("order hash mismatch: got %s want %s", hash, want)
	}
}

func TestAnvilKeyAddresses(t *testing.T) {
	want0 := common.HexToAddress("0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266")
	_, addr0, err := AnvilKey(0)
	if err != nil {
		t.Fatal(err)
	}
	if addr0 != want0 {
		t.Fatalf("anvil key 0 address: got %s want %s", addr0, want0)
	}
}
