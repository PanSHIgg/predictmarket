// Package api implements the v1 HTTP and WebSocket server and owns the order
// writer. It never signs a transaction or writes the indexer's chain view.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/jackc/pgx/v5"

	"predictmarket/internal/chaincfg"
	"predictmarket/internal/store"
)

type Config struct {
	WebOrigin         string
	ConfirmationDepth int64
	RelayerAddress    string
	RelayMaxGas       uint64
}

type Server struct {
	ctx      context.Context
	db       *store.DB
	chain    *ethclient.Client
	manifest *chaincfg.Manifest
	config   Config
	origin   *url.URL
	chainAPI chainContracts
	writer   *orderWriter
	stream   *hub
	requests atomic.Uint64
}

func New(ctx context.Context, db *store.DB, chain *ethclient.Client, manifest *chaincfg.Manifest, config Config) (*Server, error) {
	origin, err := url.Parse(config.WebOrigin)
	if err != nil || (origin.Scheme != "http" && origin.Scheme != "https") || origin.Hostname() == "" ||
		origin.Path != "" || origin.User != nil || origin.RawQuery != "" || origin.ForceQuery || origin.Fragment != "" {
		return nil, errors.New("web origin must be a single http(s) origin without a path")
	}
	if config.ConfirmationDepth < 0 {
		return nil, errors.New("confirmation depth must not be negative")
	}
	if db.Pool.Config().MaxConns < 2 {
		return nil, errors.New("the API needs at least two database connections")
	}
	if config.RelayerAddress != "" && (!validAddress(config.RelayerAddress) || config.RelayMaxGas == 0) {
		return nil, errors.New("sponsorship needs a non-zero relayer address and gas limit")
	}
	config.RelayerAddress = strings.ToLower(config.RelayerAddress)
	startup, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	id, err := chain.ChainID(startup)
	if err != nil {
		return nil, fmt.Errorf("read RPC chain id: %w", err)
	}
	if !id.IsInt64() || id.Int64() != manifest.ChainID || manifest.ChainID <= 0 {
		return nil, fmt.Errorf("RPC chain id %s differs from manifest chain id %d", id, manifest.ChainID)
	}
	contracts, err := loadContracts(chain, manifest)
	if err != nil {
		return nil, err
	}
	s := &Server{ctx: ctx, db: db, chain: chain, manifest: manifest, config: config, origin: origin, chainAPI: contracts, stream: newHub()}
	s.writer, err = startWriter(startup, ctx, s)
	if err != nil {
		return nil, err
	}
	return s, nil
}

// Done closes after cancellation has stopped the writer and released its lock.
func (s *Server) Done() <-chan struct{} { return s.writer.done }

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	route := func(pattern string, handle func(http.ResponseWriter, *http.Request) error) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/ws" {
				ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
				defer cancel()
				r = r.WithContext(ctx)
			}
			if err := handle(w, r); err != nil {
				writeError(w, err)
			}
		})
	}
	route("GET /healthz", func(w http.ResponseWriter, _ *http.Request) error {
		respond(w, http.StatusOK, map[string]string{"status": "ok"})
		return nil
	})
	route("GET /readyz", s.ready)
	route("GET /v1/chain", s.chainInfo)
	route("GET /v1/events", s.listEvents)
	route("GET /v1/events/{eventId}", s.getEvent)
	route("GET /v1/markets/{marketId}", s.getMarket)
	route("GET /v1/books/{conditionId}", s.getBook)
	route("POST /v1/auth/challenge", s.challenge)
	route("POST /v1/auth/session", s.createSession)
	route("GET /v1/auth/session", s.getSession)
	route("DELETE /v1/auth/session", s.endSession)
	route("POST /v1/orders", s.place)
	route("GET /v1/orders/{orderHash}", s.getOrder)
	route("DELETE /v1/orders/{orderHash}", s.cancelOrder)
	route("GET /v1/me/orders", s.listOrders)
	route("GET /v1/me/fills", s.listFills)
	route("GET /v1/me/positions", s.positions)
	route("GET /v1/me/wallet", s.walletInfo)
	route("POST /v1/relay/deploy", s.relayDeploy)
	route("POST /v1/relay/transactions", s.relayCall)
	route("GET /v1/relay/transactions/{requestId}", s.relayStatus)
	route("GET /v1/ws", s.websocket)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", fmt.Sprintf("%x-%x", time.Now().UnixNano(), s.requests.Add(1)))
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Add("Vary", "Origin")
		origin := r.Header.Get("Origin")
		if origin != "" && origin == s.config.WebOrigin {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Expose-Headers", "X-Request-Id, X-Next-Cursor")
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !s.allowedOrigin(r) {
			writeError(w, problem(http.StatusForbidden, "BAD_ORIGIN", "Request origin is not allowed"))
			return
		}
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func (s *Server) allowedOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	return origin == "" || origin == s.config.WebOrigin
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) error {
	if !s.writer.ready.Load() || s.ctx.Err() != nil {
		return problem(http.StatusServiceUnavailable, "NOT_READY", "Order writer is not ready")
	}
	a, err := s.confirmed(r.Context(), s.db.Pool)
	if err != nil || s.checkAnchor(r.Context(), a) != nil {
		return problem(http.StatusServiceUnavailable, "NOT_READY", "Confirmed chain state is not ready")
	}
	respond(w, http.StatusOK, map[string]string{"status": "ready"})
	return nil
}

func (s *Server) snapshot(ctx context.Context) (pgx.Tx, error) {
	return s.db.Pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
}

type apiError struct {
	status  int
	code    string
	message string
}

func (e *apiError) Error() string { return e.code + ": " + e.message }

func problem(status int, code, message string) *apiError {
	return &apiError{status: status, code: code, message: message}
}

func badInput(message string) *apiError {
	return problem(http.StatusBadRequest, "BAD_REQUEST", message)
}

func writeError(w http.ResponseWriter, err error) {
	var p *apiError
	if !errors.As(err, &p) {
		log.Printf("API request %s: %v", w.Header().Get("X-Request-Id"), err)
		p = problem(http.StatusInternalServerError, "INTERNAL_ERROR", "The request could not be completed")
	}
	respond(w, p.status, map[string]string{"code": p.code, "message": p.message, "requestId": w.Header().Get("X-Request-Id")})
}

func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func decode(w http.ResponseWriter, r *http.Request, value any) error {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		return problem(http.StatusUnsupportedMediaType, "BAD_CONTENT_TYPE", "Expected application/json")
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		return badInput("Expected one valid JSON object")
	}
	return nil
}
