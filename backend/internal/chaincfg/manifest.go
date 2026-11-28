// Package chaincfg loads the validated local deployment manifest produced by
// scripts/export-contracts.py. Addresses are lowercase hex strings exactly as
// exported; the manifest is the single source of truth for contract topology.
package chaincfg

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Profile struct {
	Exchange           string `json:"exchange"`
	CTF                string `json:"ctf"`
	TradeCollateral    string `json:"tradeCollateral"`
	PositionCollateral string `json:"positionCollateral"`
	Registry           string `json:"registry"`
	UmaCtfAdapter      string `json:"umaCtfAdapter"`
	NegRiskAdapter     string `json:"negRiskAdapter,omitempty"`
	NegRiskOperator    string `json:"negRiskOperator,omitempty"`
}

type UmaSection struct {
	Finder           string `json:"finder"`
	Registry         string `json:"registry"`
	VotingToken      string `json:"votingToken"`
	Store            string `json:"store"`
	Voting           string `json:"voting"`
	OptimisticOracle string `json:"optimisticOracle"`
}

type Manifest struct {
	ChainID             int64              `json:"chainId"`
	DeployedAtBlock     int64              `json:"deployedAtBlock"`
	SmartAccountFactory string             `json:"smartAccountFactory"`
	Uma                 UmaSection         `json:"uma"`
	Profiles            map[string]Profile `json:"profiles"`
}

// Load reads and validates a deployment manifest.
func Load(path string) (*Manifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	var manifest Manifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}
	if manifest.ChainID == 0 || manifest.DeployedAtBlock < 0 {
		return nil, fmt.Errorf("manifest missing chainId or deployedAtBlock")
	}
	binary, ok := manifest.Profiles["BINARY"]
	if !ok || !isAddress(binary.Exchange) || !isAddress(binary.CTF) || !isAddress(binary.TradeCollateral) {
		return nil, fmt.Errorf("manifest missing valid BINARY profile")
	}
	negrisk, ok := manifest.Profiles["NEG_RISK"]
	if !ok || !isAddress(negrisk.Exchange) || !isAddress(negrisk.NegRiskAdapter) {
		return nil, fmt.Errorf("manifest missing valid NEG_RISK profile")
	}
	if !isAddress(manifest.SmartAccountFactory) {
		return nil, fmt.Errorf("manifest missing valid smartAccountFactory")
	}
	return &manifest, nil
}

// WatchedAddresses returns every contract address the indexer follows. The
// static watchlist covers the CTF, both exchanges, collateral tokens, the
// NegRisk adapter and operator, the smart account factory, and the UMA oracle
// stack; dynamic smart accounts are reached through factory events and
// tracked-transaction receipts.
func (m *Manifest) WatchedAddresses() []string {
	seen := map[string]bool{}
	var result []string
	add := func(value string) {
		value = strings.ToLower(value)
		if isAddress(value) && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	for _, profile := range m.Profiles {
		add(profile.Exchange)
		add(profile.CTF)
		add(profile.TradeCollateral)
		add(profile.PositionCollateral)
		add(profile.Registry)
		add(profile.UmaCtfAdapter)
		add(profile.NegRiskAdapter)
		add(profile.NegRiskOperator)
	}
	add(m.SmartAccountFactory)
	add(m.Uma.Finder)
	add(m.Uma.Registry)
	add(m.Uma.VotingToken)
	add(m.Uma.Store)
	add(m.Uma.Voting)
	add(m.Uma.OptimisticOracle)
	return result
}

// ExchangeForCondition is not derivable from the manifest alone; the outbox
// row carries the exchange address chosen by the order writer.

func isAddress(value string) bool {
	if len(value) != 42 || !strings.HasPrefix(value, "0x") {
		return false
	}
	for _, char := range value[2:] {
		if (char < '0' || char > '9') && (char < 'a' || char > 'f') && (char < 'A' || char > 'F') {
			return false
		}
	}
	return true
}
