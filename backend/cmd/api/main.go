package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum/ethclient"

	"predictmarket/internal/api"
	"predictmarket/internal/chaincfg"
	"predictmarket/internal/store"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	databaseURL, rpcURL := os.Getenv("DATABASE_URL"), os.Getenv("RPC_URL")
	if databaseURL == "" || rpcURL == "" {
		return errors.New("DATABASE_URL and RPC_URL are required")
	}
	path := os.Getenv("DEPLOYMENT_MANIFEST")
	if path == "" {
		path = ".local/contracts/deployment.json"
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) && !filepath.IsAbs(path) {
		parent := filepath.Join("..", path)
		if _, err := os.Stat(parent); err == nil {
			path = parent
		}
	}
	manifest, err := chaincfg.Load(path)
	if err != nil {
		return err
	}
	depth, err := strconv.ParseInt(env("CONFIRMATION_DEPTH", "2"), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid CONFIRMATION_DEPTH: %w", err)
	}
	gas, err := strconv.ParseUint(env("RELAY_MAX_GAS", "3000000"), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid RELAY_MAX_GAS: %w", err)
	}
	startup, cancelStartup := context.WithTimeout(ctx, 20*time.Second)
	defer cancelStartup()
	db, err := store.Open(startup, databaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	chain, err := ethclient.DialContext(startup, rpcURL)
	if err != nil {
		return err
	}
	defer chain.Close()
	lifetime, stop := context.WithCancel(ctx)
	defer stop()
	app, err := api.New(lifetime, db, chain, manifest, api.Config{
		WebOrigin: env("PREDICTMARKET_WEB_ORIGIN", "http://127.0.0.1:3000"), ConfirmationDepth: depth,
		RelayerAddress: os.Getenv("RELAYER_ADDRESS"), RelayMaxGas: gas,
	})
	if err != nil {
		return err
	}
	defer func() {
		stop()
		<-app.Done()
	}()

	server := &http.Server{Addr: env("PREDICTMARKET_API_ADDR", "127.0.0.1:8080"), Handler: app.Handler(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	exited := make(chan error, 1)
	log.Printf("API listening on %s", server.Addr)
	go func() { exited <- server.ListenAndServe() }()
	select {
	case <-ctx.Done():
	case err := <-exited:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-app.Done():
		if ctx.Err() == nil {
			err = errors.New("API order writer stopped")
		}
	}
	stop()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return errors.Join(err, server.Shutdown(shutdown))
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
