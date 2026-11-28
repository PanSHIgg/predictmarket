package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/jackc/pgx/v5"
)

const (
	sessionCookie = "predictmarket_session"
	sessionTTL    = 12 * time.Hour
	challengeTTL  = 5 * time.Minute
)

var unauthenticated = problem(http.StatusUnauthorized, "UNAUTHENTICATED", "A wallet session is required")

type session struct {
	Wallet    string    `json:"wallet"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func (s *Server) challenge(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Wallet  string `json:"wallet"`
		ChainID int64  `json:"chainId"`
	}
	if err := decode(w, r, &req); err != nil {
		return err
	}
	if !validAddress(req.Wallet) || req.ChainID != s.manifest.ChainID {
		return badInput("Expected a wallet address on the configured chain")
	}
	nonce := randomHex(16)
	issued := time.Now().UTC().Truncate(time.Second)
	expiry := issued.Add(challengeTTL)
	address := common.HexToAddress(req.Wallet)
	message := fmt.Sprintf("%s wants you to sign in with your Ethereum account:\n%s\n\nSign in to PredictMarket.\n\nURI: %s\nVersion: 1\nChain ID: %d\nNonce: %s\nIssued At: %s\nExpiration Time: %s",
		s.origin.Host, address.Hex(), s.config.WebOrigin, req.ChainID, nonce, issued.Format(time.RFC3339), expiry.Format(time.RFC3339))
	hash := sha256.Sum256([]byte(message))
	if _, err := s.db.Pool.Exec(r.Context(), `INSERT INTO api_challenges (message_hash, wallet, expires_at, chain_id, origin)
		VALUES ($1, $2, $3, $4, $5)`, hash[:], strings.ToLower(address.Hex()), expiry, s.manifest.ChainID, s.config.WebOrigin); err != nil {
		return err
	}
	respond(w, http.StatusOK, struct {
		Message   string    `json:"message"`
		Nonce     string    `json:"nonce"`
		ExpiresAt time.Time `json:"expiresAt"`
	}{message, nonce, expiry})
	return nil
}

func (s *Server) createSession(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Message   string `json:"message"`
		Signature string `json:"signature"`
	}
	if err := decode(w, r, &req); err != nil {
		return err
	}
	if len(req.Message) == 0 || len(req.Message) > 4096 {
		return badInput("Expected the issued SIWE message")
	}
	invalid := problem(http.StatusUnauthorized, "INVALID_CHALLENGE", "Wallet signature or challenge is invalid, expired, or used")
	sig, err := signature(req.Signature)
	if err != nil {
		return invalid
	}
	wallet, err := recoverSigner(accounts.TextHash([]byte(req.Message)), sig)
	if err != nil {
		return invalid
	}
	ctx := r.Context()
	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	hash := sha256.Sum256([]byte(req.Message))
	var info session
	err = tx.QueryRow(ctx, `DELETE FROM api_challenges
		WHERE message_hash = $1 AND wallet = $2 AND chain_id=$3 AND origin=$4 AND expires_at > now() RETURNING wallet`,
		hash[:], strings.ToLower(wallet.Hex()), s.manifest.ChainID, s.config.WebOrigin).Scan(&info.Wallet)
	if errors.Is(err, pgx.ErrNoRows) {
		return invalid
	}
	if err != nil {
		return err
	}
	if old, ok := sessionToken(r); ok {
		if _, err := tx.Exec(ctx, `DELETE FROM api_sessions WHERE token_hash = $1`, old[:]); err != nil {
			return err
		}
	}
	token := randomHex(32)
	tokenHash := sha256.Sum256([]byte(token))
	info.ExpiresAt = time.Now().UTC().Add(sessionTTL).Truncate(time.Second)
	if _, err := tx.Exec(ctx, `INSERT INTO api_sessions (token_hash, wallet, expires_at, chain_id, origin)
		VALUES ($1, $2, $3, $4, $5)`, tokenHash[:], info.Wallet, info.ExpiresAt, s.manifest.ChainID, s.config.WebOrigin); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.setSessionCookie(w, token, info.ExpiresAt, int(sessionTTL.Seconds()))
	respond(w, http.StatusOK, info)
	return nil
}

func (s *Server) getSession(w http.ResponseWriter, r *http.Request) error {
	info, err := s.session(r.Context(), r)
	if err != nil {
		return err
	}
	respond(w, http.StatusOK, info)
	return nil
}

func (s *Server) endSession(w http.ResponseWriter, r *http.Request) error {
	if hash, ok := sessionToken(r); ok {
		if _, err := s.db.Pool.Exec(r.Context(), `DELETE FROM api_sessions WHERE token_hash = $1`, hash[:]); err != nil {
			return err
		}
	}
	s.setSessionCookie(w, "", time.Unix(1, 0), -1)
	respond(w, http.StatusOK, struct{}{})
	return nil
}

func (s *Server) setSessionCookie(w http.ResponseWriter, token string, expiry time.Time, age int) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/v1", Expires: expiry, MaxAge: age,
		HttpOnly: true, Secure: s.origin.Scheme == "https", SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) session(ctx context.Context, r *http.Request) (session, error) {
	var info session
	hash, ok := sessionToken(r)
	if !ok {
		return info, unauthenticated
	}
	err := s.db.Pool.QueryRow(ctx, `SELECT wallet, expires_at FROM api_sessions
		WHERE token_hash=$1 AND chain_id=$2 AND origin=$3 AND expires_at > now()`,
		hash[:], s.manifest.ChainID, s.config.WebOrigin).Scan(&info.Wallet, &info.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return info, unauthenticated
	}
	return info, err
}

func sessionToken(r *http.Request) ([32]byte, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil || len(cookie.Value) != 64 {
		return [32]byte{}, false
	}
	return sha256.Sum256([]byte(cookie.Value)), true
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func validAddress(value string) bool {
	return len(value) == 42 && strings.HasPrefix(value, "0x") &&
		common.IsHexAddress(value) && common.HexToAddress(value) != (common.Address{})
}

func validHash(value string) bool {
	raw, err := hexutil.Decode(value)
	return err == nil && len(raw) == common.HashLength
}

func signature(value string) ([]byte, error) {
	raw, err := hexutil.Decode(value)
	if err != nil || len(raw) != crypto.SignatureLength {
		return nil, errors.New("expected a 65-byte signature")
	}
	v := raw[64]
	if v == 27 || v == 28 {
		v -= 27
	}
	if !crypto.ValidateSignatureValues(v, new(big.Int).SetBytes(raw[:32]), new(big.Int).SetBytes(raw[32:64]), true) {
		return nil, errors.New("invalid signature values")
	}
	raw[64] = v + 27 // OpenZeppelin ECDSA expects the Ethereum recovery byte.
	return raw, nil
}

func recoverSigner(digest, signature []byte) (common.Address, error) {
	sig := append([]byte(nil), signature...)
	sig[64] -= 27
	public, err := crypto.SigToPub(digest, sig)
	if err != nil {
		return common.Address{}, err
	}
	return crypto.PubkeyToAddress(*public), nil
}
