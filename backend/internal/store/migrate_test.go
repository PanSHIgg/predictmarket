package store

import (
	"context"
	"os"
	"predictmarket/internal/testutil"
	"testing"
	"time"
)

// testDatabaseURL gates PostgreSQL-backed tests; they skip when unset. The
// store tests drop the whole schema, so they run inside a package-private
// database: go test executes packages concurrently and a shared database would
// corrupt the indexer suite.
func testDatabaseURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	isolated, err := testutil.IsolateDatabase(context.Background(), url, "predictmarket_store_it")
	if err != nil {
		t.Fatalf("isolate database: %v", err)
	}
	return isolated
}

func TestMigrateAppliesCleanlyAndIsIdempotent(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := Open(ctx, testDatabaseURL(t))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	// Drop the project tables first so the test proves a clean apply; this
	// database is a disposable local instance.
	if _, err := db.Pool.Exec(ctx, `DROP TABLE IF EXISTS
		api_fills, api_batches, api_orders, api_books, api_commands, api_sessions, api_challenges,
		chain_blocks, chain_logs, chain_receipts, tracked_txs, indexer_checkpoints,
		outbox, settlement_results, relay_requests, worker_txs, signer_states, schema_migrations
		CASCADE`); err != nil {
		t.Fatalf("reset schema: %v", err)
	}
	if err := db.Migrate(ctx); err != nil {
		t.Fatalf("fresh migrate: %v", err)
	}
	if err := db.Migrate(ctx); err != nil {
		t.Fatalf("idempotent migrate: %v", err)
	}

	tables := []string{
		"api_fills", "api_batches", "api_orders", "api_books", "api_commands", "api_sessions", "api_challenges",
		"chain_blocks", "chain_logs", "chain_receipts", "tracked_txs", "indexer_checkpoints",
		"outbox", "settlement_results", "relay_requests", "worker_txs", "signer_states", "schema_migrations",
	}
	for _, table := range tables {
		var exists bool
		err := db.Pool.QueryRow(ctx, `SELECT EXISTS (
			SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = $1)`, table).Scan(&exists)
		if err != nil {
			t.Fatalf("check table %s: %v", table, err)
		}
		if !exists {
			t.Errorf("table %s missing after migration", table)
		}
	}
}
