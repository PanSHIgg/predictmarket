package worker

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config is the worker process configuration. Private keys stay as opaque
// strings here and are never logged; missing keys disable only their pipeline.
type Config struct {
	DatabaseURL       string
	RPCURL            string
	ManifestPath      string
	OperatorKey       string
	RelayerKey        string
	ConfirmationDepth int64
	SettlementPoll    time.Duration
	RelayPoll         time.Duration
	TxTimeout         time.Duration
	RelayMaxGas       uint64
}

// LoadConfigFromEnv reads the worker environment and applies local-chain
// defaults. WORKER_TX_TIMEOUT accepts either a Go duration ("60s") or a plain
// integer number of seconds for backwards-compatible shell configuration.
func LoadConfigFromEnv() (Config, error) {
	cfg := Config{
		DatabaseURL:       strings.TrimSpace(os.Getenv("DATABASE_URL")),
		RPCURL:            strings.TrimSpace(os.Getenv("RPC_URL")),
		ManifestPath:      manifestPathFromEnv(),
		OperatorKey:       strings.TrimSpace(os.Getenv("OPERATOR_PRIVATE_KEY")),
		RelayerKey:        strings.TrimSpace(os.Getenv("RELAYER_PRIVATE_KEY")),
		ConfirmationDepth: 2,
		SettlementPoll:    time.Second,
		RelayPoll:         time.Second,
		TxTimeout:         60 * time.Second,
		RelayMaxGas:       3_000_000,
	}
	if cfg.DatabaseURL == "" {
		return cfg, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.RPCURL == "" {
		return cfg, fmt.Errorf("RPC_URL is required")
	}
	var err error
	if cfg.ConfirmationDepth, err = int64Env("CONFIRMATION_DEPTH", cfg.ConfirmationDepth); err != nil {
		return cfg, err
	}
	if cfg.ConfirmationDepth < 0 {
		return cfg, fmt.Errorf("CONFIRMATION_DEPTH must be non-negative")
	}
	if cfg.SettlementPoll, err = millisEnv("WORKER_SETTLE_POLL_MS", cfg.SettlementPoll); err != nil {
		return cfg, err
	}
	if cfg.RelayPoll, err = millisEnv("WORKER_RELAY_POLL_MS", cfg.RelayPoll); err != nil {
		return cfg, err
	}
	if cfg.TxTimeout, err = durationEnv("WORKER_TX_TIMEOUT", cfg.TxTimeout); err != nil {
		return cfg, err
	}
	if cfg.RelayMaxGas, err = uint64Env("RELAY_MAX_GAS", cfg.RelayMaxGas); err != nil {
		return cfg, err
	}
	if cfg.SettlementPoll <= 0 || cfg.RelayPoll <= 0 {
		return cfg, fmt.Errorf("worker poll intervals must be positive")
	}
	if cfg.TxTimeout <= 0 {
		return cfg, fmt.Errorf("WORKER_TX_TIMEOUT must be positive")
	}
	if cfg.RelayMaxGas == 0 {
		return cfg, fmt.Errorf("RELAY_MAX_GAS must be positive")
	}
	return cfg, nil
}

// manifestPathFromEnv keeps .local/contracts/deployment.json as the documented
// default while also allowing the binary to be started from backend/ during
// local development, mirroring the indexer entrypoint's upward search.
func manifestPathFromEnv() string {
	if value := strings.TrimSpace(os.Getenv("DEPLOYMENT_MANIFEST")); value != "" {
		return value
	}
	const fallback = ".local/contracts/deployment.json"
	cwd, err := os.Getwd()
	if err != nil {
		return fallback
	}
	for dir := cwd; ; dir = filepath.Dir(dir) {
		candidate := filepath.Join(dir, ".local", "contracts", "deployment.json")
		if _, statErr := os.Stat(candidate); statErr == nil {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return fallback
		}
	}
}

func int64Env(name string, fallback int64) (int64, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", name, err)
	}
	return parsed, nil
}

func uint64Env(name string, fallback uint64) (uint64, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be an unsigned integer: %w", name, err)
	}
	return parsed, nil
}

func millisEnv(name string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be milliseconds as an integer: %w", name, err)
	}
	if parsed > math.MaxInt64/int64(time.Millisecond) || parsed < math.MinInt64/int64(time.Millisecond) {
		return 0, fmt.Errorf("%s overflows duration", name)
	}
	return time.Duration(parsed) * time.Millisecond, nil
}

func durationEnv(name string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}
	if parsed, err := time.ParseDuration(value); err == nil {
		return parsed, nil
	}
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration or integer seconds", name)
	}
	if seconds > math.MaxInt64/int64(time.Second) || seconds < math.MinInt64/int64(time.Second) {
		return 0, fmt.Errorf("%s overflows duration", name)
	}
	return time.Duration(seconds) * time.Second, nil
}
