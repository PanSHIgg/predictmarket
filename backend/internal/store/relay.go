package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// Relay request kinds.
const (
	RelayKindDeploy = "DEPLOY"
	RelayKindCall   = "CALL"
)

// Relay request statuses.
const (
	RelayQueued    = "QUEUED"
	RelaySubmitted = "SUBMITTED"
	RelayConfirmed = "CONFIRMED"
	RelayFailed    = "FAILED"
)

// RelayRequest is one sponsored wallet operation.
type RelayRequest struct {
	RequestID string
	ChainID   int64
	Kind      string
	Owner     string
	Account   string
	Target    string
	Data      string
	Nonce     int64
	Deadline  int64
	Relayer   string
	Signature string
	Status    string
	TxHash    string
	Revision  int64
}

func scanRelay(row pgx.Row) (*RelayRequest, error) {
	var request RelayRequest
	var target, data, signature, txHash *string
	var nonce, deadline *int64
	var relayer *string
	err := row.Scan(&request.RequestID, &request.ChainID, &request.Kind, &request.Owner, &request.Account,
		&target, &data, &nonce, &deadline, &relayer, &signature, &request.Status, &txHash, &request.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if target != nil {
		request.Target = *target
	}
	if data != nil {
		request.Data = *data
	}
	if nonce != nil {
		request.Nonce = *nonce
	}
	if deadline != nil {
		request.Deadline = *deadline
	}
	if relayer != nil {
		request.Relayer = *relayer
	}
	if signature != nil {
		request.Signature = *signature
	}
	if txHash != nil {
		request.TxHash = *txHash
	}
	return &request, nil
}

const relayColumns = `request_id, chain_id, kind, owner, account, target, data, nonce, deadline, relayer, signature, status, tx_hash, revision`

// InsertRelayRequest is the API-side admission write; idempotent per request id.
func InsertRelayRequest(ctx context.Context, q Querier, request RelayRequest) error {
	_, err := q.Exec(ctx, `INSERT INTO relay_requests
		(request_id, chain_id, kind, owner, account, target, data, nonce, deadline, relayer, signature)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (request_id) DO NOTHING`,
		request.RequestID, request.ChainID, request.Kind, hexlower(request.Owner), hexlower(request.Account),
		nullableHex(request.Target), nullableString(request.Data), nonceIfCall(request.Kind, request.Nonce),
		nonceIfCall(request.Kind, request.Deadline), nullableHex(request.Relayer), nullableString(request.Signature))
	if err != nil {
		return fmt.Errorf("insert relay request %s: %w", request.RequestID, err)
	}
	return nil
}

// ClaimRelayRequest atomically leases the oldest queued request.
func ClaimRelayRequest(ctx context.Context, q Querier, chainID int64, lease time.Duration) (*RelayRequest, error) {
	row := q.QueryRow(ctx, `UPDATE relay_requests SET leased_until = now() + $2::interval, updated_at = now()
		WHERE request_id = (
			SELECT request_id FROM relay_requests
			WHERE chain_id = $1 AND status = 'QUEUED'
			ORDER BY created_at LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING `+relayColumns,
		chainID, fmt.Sprintf("%f seconds", lease.Seconds()))
	request, err := scanRelay(row)
	if err != nil {
		return nil, fmt.Errorf("claim relay request: %w", err)
	}
	return request, nil
}

// GetRelayRequest loads one request regardless of status.
func GetRelayRequest(ctx context.Context, q Querier, chainID int64, requestID string) (*RelayRequest, error) {
	row := q.QueryRow(ctx, `SELECT `+relayColumns+` FROM relay_requests
		WHERE chain_id = $1 AND request_id = $2`, chainID, requestID)
	request, err := scanRelay(row)
	if err != nil {
		return nil, fmt.Errorf("get relay request %s: %w", requestID, err)
	}
	return request, nil
}

// ListActiveRelayRequests returns requests the worker still owes a terminal
// status for: queued or submitted but not yet confirmed/failed.
func ListActiveRelayRequests(ctx context.Context, q Querier, chainID int64) ([]RelayRequest, error) {
	rows, err := q.Query(ctx, `SELECT `+relayColumns+` FROM relay_requests
		WHERE chain_id = $1 AND status IN ('QUEUED', 'SUBMITTED') ORDER BY created_at`, chainID)
	if err != nil {
		return nil, fmt.Errorf("list active relay requests: %w", err)
	}
	defer rows.Close()
	var result []RelayRequest
	for rows.Next() {
		var request RelayRequest
		var target, data, signature, txHash *string
		var nonce, deadline *int64
		var relayer *string
		if err := rows.Scan(&request.RequestID, &request.ChainID, &request.Kind, &request.Owner, &request.Account,
			&target, &data, &nonce, &deadline, &relayer, &signature, &request.Status, &txHash, &request.Revision); err != nil {
			return nil, fmt.Errorf("scan relay request: %w", err)
		}
		if target != nil {
			request.Target = *target
		}
		if data != nil {
			request.Data = *data
		}
		if nonce != nil {
			request.Nonce = *nonce
		}
		if deadline != nil {
			request.Deadline = *deadline
		}
		if relayer != nil {
			request.Relayer = *relayer
		}
		if signature != nil {
			request.Signature = *signature
		}
		if txHash != nil {
			request.TxHash = *txHash
		}
		result = append(result, request)
	}
	return result, rows.Err()
}

// UpdateRelayStatus moves a request to a new status with a monotonic revision.
// Status may regress after a reorg; the revision never does.
func UpdateRelayStatus(ctx context.Context, q Querier, chainID int64, requestID, status, txHash, failReason string) error {
	_, err := q.Exec(ctx, `UPDATE relay_requests SET
			status = $3,
			tx_hash = COALESCE($4, tx_hash),
			fail_reason = $5,
			revision = revision + 1,
			updated_at = now()
		WHERE chain_id = $1 AND request_id = $2`,
		chainID, requestID, status, nullableHex(txHash), nullableString(failReason))
	if err != nil {
		return fmt.Errorf("update relay request %s to %s: %w", requestID, status, err)
	}
	return nil
}

// nonceIfCall keeps zero-valued nonces and deadlines for CALL requests (the
// first wallet nonce is legitimately 0) while DEPLOY rows store NULL.
func nonceIfCall(kind string, value int64) any {
	if kind != RelayKindCall {
		return nil
	}
	return value
}
