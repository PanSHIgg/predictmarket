// Package worker implements the settlement and sponsored-relay execution
// pipelines for the local PredictMarket deployment.
package worker

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"

	"predictmarket/internal/chaincfg"
	"predictmarket/internal/store"
)

const (
	pipelineSettlement = "settlement"
	pipelineRelay      = "relay"
)

type pipelineRunner interface {
	run(context.Context) error
}

// Run opens the shared store and RPC client, validates the deployment manifest
// against the chain, and runs every configured pipeline until shutdown. The
// process is deliberately single-instance. For that reason neither pipeline
// steals expired leases while running: rows are reclaimed through startup
// recovery (IN_FLIGHT settlement batches and active relay requests). Adding
// lease stealing would create a second writer only in the exact crash/network
// partition scenarios the nonce ledger is designed to make safe, so correctness
// is favored over automatic multi-instance failover.
func Run(ctx context.Context, cfg Config, logger *log.Logger) error {
	if logger == nil {
		logger = log.Default()
	}
	db, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	client, err := ethclient.DialContext(ctx, cfg.RPCURL)
	if err != nil {
		return fmt.Errorf("dial rpc: %w", err)
	}
	defer client.Close()

	manifest, err := chaincfg.Load(cfg.ManifestPath)
	if err != nil {
		return err
	}
	chainID, err := client.ChainID(ctx)
	if err != nil {
		return fmt.Errorf("read chain id: %w", err)
	}
	if !chainID.IsInt64() || chainID.Int64() != manifest.ChainID {
		return fmt.Errorf("manifest chain %d does not match rpc chain %s", manifest.ChainID, chainID)
	}

	type namedRunner struct {
		name   string
		runner pipelineRunner
	}
	runners := make([]namedRunner, 0, 2)

	if cfg.OperatorKey != "" {
		key, err := parsePrivateKey(cfg.OperatorKey)
		if err != nil {
			return fmt.Errorf("OPERATOR_PRIVATE_KEY: %w", err)
		}
		exec := newExecutor(db, client, manifest.ChainID, pipelineSettlement, key, cfg.TxTimeout, cfg.ConfirmationDepth, logger)
		runners = append(runners, namedRunner{
			name:   pipelineSettlement,
			runner: newSettlementPipeline(db, exec, manifest, cfg.SettlementPoll, logger),
		})
		logger.Printf("settlement pipeline enabled signer=%s", crypto.PubkeyToAddress(key.PublicKey))
	} else {
		logger.Print("OPERATOR_PRIVATE_KEY missing; settlement pipeline disabled")
	}

	if cfg.RelayerKey != "" {
		key, err := parsePrivateKey(cfg.RelayerKey)
		if err != nil {
			return fmt.Errorf("RELAYER_PRIVATE_KEY: %w", err)
		}
		whitelist, err := buildRelayWhitelist(manifest)
		if err != nil {
			return fmt.Errorf("build relay whitelist: %w", err)
		}
		exec := newExecutor(db, client, manifest.ChainID, pipelineRelay, key, cfg.TxTimeout, cfg.ConfirmationDepth, logger)
		runners = append(runners, namedRunner{
			name:   pipelineRelay,
			runner: newRelayPipeline(db, exec, manifest, whitelist, cfg.RelayPoll, cfg.RelayMaxGas, logger),
		})
		logger.Printf("relay pipeline enabled signer=%s maxGas=%d", crypto.PubkeyToAddress(key.PublicKey), cfg.RelayMaxGas)
	} else {
		logger.Print("RELAYER_PRIVATE_KEY missing; relay pipeline disabled")
	}

	if len(runners) == 0 {
		logger.Print("no worker pipelines configured; waiting for shutdown")
		<-ctx.Done()
		return nil
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	type result struct {
		name string
		err  error
	}
	results := make(chan result, len(runners))
	var wg sync.WaitGroup
	for _, runner := range runners {
		runner := runner
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- result{name: runner.name, err: runner.runner.run(runCtx)}
		}()
	}

	var firstErr error
	select {
	case <-ctx.Done():
	case outcome := <-results:
		if outcome.err != nil {
			firstErr = fmt.Errorf("%s pipeline: %w", outcome.name, outcome.err)
		} else if ctx.Err() == nil {
			firstErr = fmt.Errorf("%s pipeline exited unexpectedly", outcome.name)
		}
	}
	cancel()
	wg.Wait()
	if firstErr != nil {
		return firstErr
	}
	return nil
}

func parsePrivateKey(value string) (*ecdsa.PrivateKey, error) {
	trimmed := strings.TrimSpace(value)
	trimmed = strings.TrimPrefix(trimmed, "0x")
	trimmed = strings.TrimPrefix(trimmed, "0X")
	key, err := crypto.HexToECDSA(trimmed)
	if err != nil {
		return nil, err
	}
	return key, nil
}
