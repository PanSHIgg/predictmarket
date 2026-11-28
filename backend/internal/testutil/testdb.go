// Package testutil holds cross-package helpers for integration tests.
package testutil

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5"
)

// IsolateDatabase rewrites the database name of a postgres URL so concurrently
// running test packages never share tables, creating the database when needed.
// Packages pointed at distinct names may drop, truncate, or migrate their own
// schema freely. The input must be URL-shaped (postgres://...); duplicate
// creation races are tolerated.
func IsolateDatabase(ctx context.Context, baseURL, database string) (string, error) {
	conn, err := pgx.Connect(ctx, baseURL)
	if err != nil {
		return "", fmt.Errorf("connect admin database: %w", err)
	}
	defer conn.Close(ctx)

	var exists bool
	if err := conn.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)`, database).Scan(&exists); err != nil {
		return "", fmt.Errorf("check database %s: %w", database, err)
	}
	if !exists {
		// Identifiers cannot be parameterized; test database names are fixed
		// alphabetic literals supplied by the test packages themselves.
		if strings.ContainsAny(database, `"; `) {
			return "", fmt.Errorf("database name %q contains unsafe characters", database)
		}
		if _, err := conn.Exec(ctx, `CREATE DATABASE `+database); err != nil && !strings.Contains(err.Error(), "already exists") {
			return "", fmt.Errorf("create database %s: %w", database, err)
		}
	}

	parsed, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("parse database url: %w", err)
	}
	if parsed.Path == "" || parsed.Path == "/" {
		return "", fmt.Errorf("database url %q has no database path", baseURL)
	}
	parsed.Path = "/" + database
	return parsed.String(), nil
}
