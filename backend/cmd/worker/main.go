package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"predictmarket/internal/worker"
)

func main() {
	logger := log.New(os.Stderr, "worker: ", log.LstdFlags|log.Lmicroseconds)
	cfg, err := worker.LoadConfigFromEnv()
	if err != nil {
		logger.Fatalf("configuration: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := worker.Run(ctx, cfg, logger); err != nil {
		logger.Fatalf("run: %v", err)
	}
	logger.Print("shutdown complete")
}
