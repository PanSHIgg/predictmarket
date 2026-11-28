package worker

import (
	"fmt"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"

	"predictmarket/internal/bindings"
	"predictmarket/internal/chaincfg"
)

func whitelistTestManifest() *chaincfg.Manifest {
	address := func(n int) string { return fmt.Sprintf("0x%040x", n) }
	return &chaincfg.Manifest{
		ChainID:             31337,
		DeployedAtBlock:     1,
		SmartAccountFactory: address(0x100),
		Profiles: map[string]chaincfg.Profile{
			"BINARY": {
				Exchange:        address(0x101),
				CTF:             address(0x102),
				TradeCollateral: address(0x103),
			},
			"NEG_RISK": {
				Exchange:        address(0x104),
				CTF:             address(0x102),
				TradeCollateral: address(0x103),
				NegRiskAdapter:  address(0x105),
			},
		},
	}
}

func mustContractABI(t *testing.T, which string) abi.ABI {
	t.Helper()
	var result *abi.ABI
	var err error
	switch which {
	case "mock":
		result, err = bindings.MockUSDMetaData.GetAbi()
	case "ctf":
		result, err = bindings.ConditionalTokensMetaData.GetAbi()
	case "adapter":
		result, err = bindings.NegRiskAdapterMetaData.GetAbi()
	default:
		t.Fatalf("unknown abi %s", which)
	}
	if err != nil {
		t.Fatalf("parse %s ABI: %v", which, err)
	}
	return *result
}

func whitelistCalldata(t *testing.T, contractABI abi.ABI, rawName string, inputCount int) []byte {
	t.Helper()
	selector, err := selectorFor(contractABI, rawName, inputCount)
	if err != nil {
		t.Fatalf("selector %s/%d: %v", rawName, inputCount, err)
	}
	data := append([]byte{}, selector[:]...)
	return append(data, make([]byte, 64)...)
}

func TestRelayWhitelist(t *testing.T) {
	whitelist, err := buildRelayWhitelist(whitelistTestManifest())
	if err != nil {
		t.Fatalf("build whitelist: %v", err)
	}
	mockABI := mustContractABI(t, "mock")
	ctfABI := mustContractABI(t, "ctf")
	adapterABI := mustContractABI(t, "adapter")

	collateral := common.HexToAddress(whitelistTestManifest().Profiles["BINARY"].TradeCollateral)
	ctf := common.HexToAddress(whitelistTestManifest().Profiles["BINARY"].CTF)
	adapter := common.HexToAddress(whitelistTestManifest().Profiles["NEG_RISK"].NegRiskAdapter)
	unknown := common.HexToAddress("0x0000000000000000000000000000000000009999")

	tests := []struct {
		name    string
		target  common.Address
		data    []byte
		allowed bool
	}{
		{name: "collateral approve allowed", target: collateral, data: whitelistCalldata(t, mockABI, "approve", 2), allowed: true},
		{name: "ctf setApprovalForAll allowed", target: ctf, data: whitelistCalldata(t, ctfABI, "setApprovalForAll", 2), allowed: true},
		{name: "ctf splitPosition allowed", target: ctf, data: whitelistCalldata(t, ctfABI, "splitPosition", 5), allowed: true},
		{name: "ctf mergePositions allowed", target: ctf, data: whitelistCalldata(t, ctfABI, "mergePositions", 5), allowed: true},
		{name: "ctf redeemPositions allowed", target: ctf, data: whitelistCalldata(t, ctfABI, "redeemPositions", 4), allowed: true},
		{name: "adapter splitPosition allowed", target: adapter, data: whitelistCalldata(t, adapterABI, "splitPosition", 2), allowed: true},
		{name: "adapter mergePositions allowed", target: adapter, data: whitelistCalldata(t, adapterABI, "mergePositions", 2), allowed: true},
		{name: "adapter redeemPositions allowed", target: adapter, data: whitelistCalldata(t, adapterABI, "redeemPositions", 2), allowed: true},
		{name: "adapter convertPositions allowed", target: adapter, data: whitelistCalldata(t, adapterABI, "convertPositions", 3), allowed: true},

		{name: "approve denied on ctf", target: ctf, data: whitelistCalldata(t, mockABI, "approve", 2)},
		{name: "setApproval denied on collateral", target: collateral, data: whitelistCalldata(t, ctfABI, "setApprovalForAll", 2)},
		{name: "convert denied on ctf", target: ctf, data: whitelistCalldata(t, adapterABI, "convertPositions", 3)},
		{name: "ctf safeTransferFrom denied", target: ctf, data: whitelistCalldata(t, ctfABI, "safeTransferFrom", 5)},
		{name: "adapter five arg split denied", target: adapter, data: whitelistCalldata(t, adapterABI, "splitPosition", 5)},
		{name: "unknown target denied", target: unknown, data: whitelistCalldata(t, mockABI, "approve", 2)},
		{name: "short calldata denied", target: collateral, data: []byte{1, 2, 3}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := whitelist.validate(test.target, test.data)
			if test.allowed && err != nil {
				t.Fatalf("expected allowed call, got %v", err)
			}
			if !test.allowed && err == nil {
				t.Fatal("expected denied call")
			}
		})
	}
}
