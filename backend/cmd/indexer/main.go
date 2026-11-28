package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"math/big"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"

	"predictmarket/internal/chaincfg"
	"predictmarket/internal/indexer"
	"predictmarket/internal/store"
)

const defaultManifestPath = ".local/contracts/deployment.json"

type processConfig struct {
	databaseURL  string
	rpcURL       string
	manifestPath string
	pollInterval time.Duration
	scope        string
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("indexer: %v", err)
	}
}

func run() error {
	cfg, err := configFromEnv()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	manifest, err := chaincfg.Load(cfg.manifestPath)
	if err != nil {
		return fmt.Errorf("load deployment manifest %s: %w", cfg.manifestPath, err)
	}
	rpcClient, err := rpc.DialContext(ctx, cfg.rpcURL)
	if err != nil {
		return fmt.Errorf("dial rpc: %w", err)
	}
	ethClient := ethclient.NewClient(rpcClient)
	defer ethClient.Close()

	rpcChainID, err := ethClient.ChainID(ctx)
	if err != nil {
		return fmt.Errorf("read rpc chain id: %w", err)
	}
	if rpcChainID.Cmp(big.NewInt(manifest.ChainID)) != 0 {
		return fmt.Errorf("chain id mismatch: manifest=%d rpc=%s", manifest.ChainID, rpcChainID.String())
	}

	db, err := store.Open(ctx, cfg.databaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	watched := manifest.WatchedAddresses()
	addresses := make([]common.Address, 0, len(watched))
	for _, text := range watched {
		addresses = append(addresses, common.HexToAddress(text))
	}
	chainIndexer, err := indexer.New(db, indexer.NewEthSource(ethClient, rpcClient), indexer.Config{
		ChainID:          manifest.ChainID,
		Scope:            cfg.scope,
		StartBlock:       uint64(manifest.DeployedAtBlock),
		PollInterval:     cfg.pollInterval,
		WatchedAddresses: addresses,
		Logger:           log.Default(),
	})
	if err != nil {
		return err
	}
	log.Printf("indexer config: manifest=%s chain_id=%d deployment_block=%d scope=%q poll_interval=%s watched_addresses=%d",
		cfg.manifestPath, manifest.ChainID, manifest.DeployedAtBlock, cfg.scope, cfg.pollInterval, len(addresses))
	if err := chainIndexer.Run(ctx); err != nil {
		return fmt.Errorf("run: %w", err)
	}
	log.Print("indexer stopped")
	return nil
}

func configFromEnv() (processConfig, error) {
	cfg := processConfig{
		databaseURL:  os.Getenv("DATABASE_URL"),
		rpcURL:       os.Getenv("RPC_URL"),
		manifestPath: os.Getenv("DEPLOYMENT_MANIFEST"),
		scope:        os.Getenv("INDEXER_SCOPE"),
		pollInterval: 500 * time.Millisecond,
	}
	if cfg.databaseURL == "" {
		return processConfig{}, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.rpcURL == "" {
		return processConfig{}, fmt.Errorf("RPC_URL is required")
	}
	if cfg.manifestPath == "" {
		cfg.manifestPath = findDefaultManifest()
	}
	if cfg.scope == "" {
		cfg.scope = "default"
	}
	if value := os.Getenv("INDEXER_POLL_INTERVAL_MS"); value != "" {
		milliseconds, err := strconv.ParseInt(value, 10, 64)
		if err != nil || milliseconds <= 0 {
			return processConfig{}, fmt.Errorf("INDEXER_POLL_INTERVAL_MS must be a positive integer, got %q", value)
		}
		if milliseconds > int64(math.MaxInt64)/int64(time.Millisecond) {
			return processConfig{}, fmt.Errorf("INDEXER_POLL_INTERVAL_MS %q overflows duration", value)
		}
		cfg.pollInterval = time.Duration(milliseconds) * time.Millisecond
	}
	return cfg, nil
}

// findDefaultManifest walks upward from the process working directory so the
// documented repo-root relative default also works when running from backend/.
func findDefaultManifest() string {
	cwd, err := os.Getwd()
	if err == nil {
		for dir := cwd; ; dir = filepath.Dir(dir) {
			candidate := filepath.Join(dir, ".local", "contracts", "deployment.json")
			if _, statErr := os.Stat(candidate); statErr == nil {
				return candidate
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
		}
	}
	return defaultManifestPath
}
