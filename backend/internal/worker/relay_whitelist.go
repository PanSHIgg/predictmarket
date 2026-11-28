package worker

import (
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"

	"predictmarket/internal/bindings"
	"predictmarket/internal/chaincfg"
)

// relayWhitelist is the worker's cheap preflight mirror of
// SmartAccountFactory.validateRelayCall. It intentionally checks only target
// and selector; argument-level validation and market state are left to the
// on-chain policy plus eth_call simulation, avoiding a second divergent policy.
type relayWhitelist struct {
	collateral         map[common.Address]bool
	ctf                map[common.Address]bool
	negRiskAdapter     map[common.Address]bool
	collateralSelector map[[4]byte]bool
	ctfSelector        map[[4]byte]bool
	adapterSelector    map[[4]byte]bool
}

func buildRelayWhitelist(manifest *chaincfg.Manifest) (*relayWhitelist, error) {
	whitelist := &relayWhitelist{
		collateral:         map[common.Address]bool{},
		ctf:                map[common.Address]bool{},
		negRiskAdapter:     map[common.Address]bool{},
		collateralSelector: map[[4]byte]bool{},
		ctfSelector:        map[[4]byte]bool{},
		adapterSelector:    map[[4]byte]bool{},
	}
	for name, profile := range manifest.Profiles {
		collateral, err := parseEthereumAddress(profile.TradeCollateral, "manifest.profiles."+name+".tradeCollateral")
		if err != nil {
			return nil, err
		}
		ctf, err := parseEthereumAddress(profile.CTF, "manifest.profiles."+name+".ctf")
		if err != nil {
			return nil, err
		}
		whitelist.collateral[collateral] = true
		whitelist.ctf[ctf] = true
		if profile.NegRiskAdapter != "" {
			adapter, err := parseEthereumAddress(profile.NegRiskAdapter, "manifest.profiles."+name+".negRiskAdapter")
			if err != nil {
				return nil, err
			}
			whitelist.negRiskAdapter[adapter] = true
		}
	}

	mockABI, err := bindings.MockUSDMetaData.GetAbi()
	if err != nil {
		return nil, fmt.Errorf("parse MockUSD ABI: %w", err)
	}
	ctfABI, err := bindings.ConditionalTokensMetaData.GetAbi()
	if err != nil {
		return nil, fmt.Errorf("parse ConditionalTokens ABI: %w", err)
	}
	adapterABI, err := bindings.NegRiskAdapterMetaData.GetAbi()
	if err != nil {
		return nil, fmt.Errorf("parse NegRiskAdapter ABI: %w", err)
	}

	if err := whitelist.addSelector(whitelist.collateralSelector, *mockABI, "approve", 2); err != nil {
		return nil, err
	}
	for _, method := range []struct {
		name   string
		inputs int
	}{
		{"setApprovalForAll", 2},
		{"splitPosition", 5},
		{"mergePositions", 5},
		{"redeemPositions", 4},
	} {
		if err := whitelist.addSelector(whitelist.ctfSelector, *ctfABI, method.name, method.inputs); err != nil {
			return nil, err
		}
	}
	for _, method := range []struct {
		name   string
		inputs int
	}{
		{"splitPosition", 2},
		{"mergePositions", 2},
		{"redeemPositions", 2},
		{"convertPositions", 3},
	} {
		if err := whitelist.addSelector(whitelist.adapterSelector, *adapterABI, method.name, method.inputs); err != nil {
			return nil, err
		}
	}
	return whitelist, nil
}

func (w *relayWhitelist) addSelector(dst map[[4]byte]bool, contractABI abi.ABI, rawName string, inputCount int) error {
	selector, err := selectorFor(contractABI, rawName, inputCount)
	if err != nil {
		return err
	}
	dst[selector] = true
	return nil
}

// selectorFor disambiguates overloaded Solidity methods by raw name and input
// count. This matters for NegRiskAdapter.splitPosition/mergePositions, whose
// two-argument adapter methods are exposed as splitPosition0/mergePositions0
// in the Go binding because upstream CTF-style overloads also exist.
func selectorFor(contractABI abi.ABI, rawName string, inputCount int) ([4]byte, error) {
	var selector [4]byte
	for _, method := range contractABI.Methods {
		if method.RawName != rawName || len(method.Inputs) != inputCount {
			continue
		}
		if len(method.ID) < 4 {
			return selector, fmt.Errorf("method %s has short selector", rawName)
		}
		copy(selector[:], method.ID[:4])
		return selector, nil
	}
	return selector, fmt.Errorf("method %s with %d inputs not found in ABI", rawName, inputCount)
}

func (w *relayWhitelist) validate(target common.Address, data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("relay calldata length %d is shorter than a selector", len(data))
	}
	var selector [4]byte
	copy(selector[:], data[:4])

	targetKnown := false
	if w.collateral[target] {
		targetKnown = true
		if w.collateralSelector[selector] {
			return nil
		}
	}
	if w.ctf[target] {
		targetKnown = true
		if w.ctfSelector[selector] {
			return nil
		}
	}
	if w.negRiskAdapter[target] {
		targetKnown = true
		if w.adapterSelector[selector] {
			return nil
		}
	}
	if !targetKnown {
		return fmt.Errorf("relay target %s is not collateral, ctf, or negRisk adapter", target)
	}
	return fmt.Errorf("relay selector 0x%x is not allowed for target %s", selector, target)
}
