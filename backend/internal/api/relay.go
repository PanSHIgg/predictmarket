package api

import (
	"context"
	"errors"
	"math/big"
	"net/http"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/jackc/pgx/v5"

	"predictmarket/internal/bindings"
	"predictmarket/internal/store"
)

const relayLockID int64 = 0x70726564726c79

var (
	sponsorshipUnavailable = problem(http.StatusServiceUnavailable, "SPONSORSHIP_UNAVAILABLE", "Sponsorship is unavailable; the owner can submit directly on-chain")
	relayMissing           = problem(http.StatusNotFound, "RELAY_REQUEST_NOT_FOUND", "Relay request was not found")
)

type relayView struct {
	RequestID string `json:"requestId"`
	Kind      string `json:"kind"`
	Status    string `json:"status"`
	TxHash    string `json:"txHash,omitempty"`
	Reason    string `json:"reason,omitempty"`
	Revision  string `json:"revision"`
}

func (s *Server) hasSponsorship(ctx context.Context, q store.Querier, a anchor, owner string) (bool, error) {
	if s.config.RelayerAddress == "" {
		return false, nil
	}
	var pending, recent, recentOwner int64
	if err := q.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status IN ('QUEUED','SUBMITTED')),
		count(*) FILTER (WHERE created_at > now() - interval '1 minute'),
		count(*) FILTER (WHERE owner=$2 AND created_at > now() - interval '1 minute')
		FROM relay_requests WHERE chain_id=$1 AND (status IN ('QUEUED','SUBMITTED') OR created_at > now() - interval '1 minute')`,
		s.manifest.ChainID, owner).Scan(&pending, &recent, &recentOwner); err != nil {
		return false, err
	}
	if pending >= 64 || recent >= 60 || recentOwner >= 4 {
		return false, nil
	}
	balance, err := s.chain.BalanceAtHash(ctx, common.HexToAddress(s.config.RelayerAddress), a.hash)
	if err != nil {
		return false, err
	}
	price, err := s.chain.SuggestGasPrice(ctx)
	if err != nil {
		return false, err
	}
	required := new(big.Int).SetUint64(s.config.RelayMaxGas)
	required.Mul(required, price).Mul(required, big.NewInt(pending+1))
	return balance.Cmp(required) >= 0, nil
}

func relayByOwner(ctx context.Context, q store.Querier, chain int64, id, owner string) (relayView, error) {
	var view relayView
	err := q.QueryRow(ctx, `SELECT request_id, kind, status, COALESCE(tx_hash,''), COALESCE(fail_reason,''), revision::text
		FROM relay_requests WHERE chain_id=$1 AND request_id=$2 AND owner=$3`, chain, id, owner).
		Scan(&view.RequestID, &view.Kind, &view.Status, &view.TxHash, &view.Reason, &view.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return view, relayMissing
	}
	return view, err
}

func (s *Server) relayStatus(w http.ResponseWriter, r *http.Request) error {
	info, err := s.session(r.Context(), r)
	if err != nil {
		return err
	}
	view, err := relayByOwner(r.Context(), s.db.Pool, s.manifest.ChainID, r.PathValue("requestId"), info.Wallet)
	if err != nil {
		return err
	}
	respond(w, http.StatusOK, view)
	return nil
}

func (s *Server) admitRelay(w http.ResponseWriter, ctx context.Context, a anchor, req store.RelayRequest, check func() error) error {
	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, relayLockID); err != nil {
		return err
	}
	view, err := relayByOwner(ctx, tx, req.ChainID, req.RequestID, req.Owner)
	switch {
	case err == nil:
		respond(w, http.StatusOK, view)
		return nil
	case err != relayMissing:
		return err
	}
	if s.config.RelayerAddress == "" {
		return sponsorshipUnavailable
	}
	if err := check(); err != nil {
		return err
	}
	ok, err := s.hasSponsorship(ctx, tx, a, req.Owner)
	if err != nil {
		return err
	}
	if !ok {
		return sponsorshipUnavailable
	}
	if req.Kind == store.RelayKindCall {
		var occupied bool
		err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM relay_requests WHERE chain_id=$1 AND account=$2
			AND nonce=$3 AND kind='CALL' AND status IN ('QUEUED','SUBMITTED'))`, req.ChainID, req.Account, req.Nonce).Scan(&occupied)
		if err != nil {
			return err
		}
		if occupied {
			return problem(http.StatusConflict, "RELAY_NONCE_CONFLICT", "Another request is using this account nonce")
		}
	}
	if err := s.checkAnchor(ctx, a); err != nil {
		return err
	}
	if err := store.InsertRelayRequest(ctx, tx, req); err != nil {
		return err
	}
	view, err = relayByOwner(ctx, tx, req.ChainID, req.RequestID, req.Owner)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	respond(w, http.StatusAccepted, view)
	return nil
}

func (s *Server) relayDeploy(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	info, err := s.session(ctx, r)
	if err != nil {
		return err
	}
	if r.Body != http.NoBody && r.ContentLength != 0 {
		var empty struct{}
		if err := decode(w, r, &empty); err != nil {
			return err
		}
	}
	a, _, err := s.liveAnchor(ctx)
	if err != nil {
		return err
	}
	wallet, err := s.walletAt(a.opts(ctx), info.Wallet)
	if err != nil {
		return err
	}
	chain := s.manifest.ChainID
	id := crypto.Keccak256Hash([]byte("predictmarket.relay.deploy:" + decimal(chain) + ":" + wallet.Account)).Hex()
	request := store.RelayRequest{RequestID: id, Kind: store.RelayKindDeploy, ChainID: chain, Owner: info.Wallet, Account: wallet.Account}
	return s.admitRelay(w, ctx, a, request, func() error {
		if wallet.Deployed {
			return problem(http.StatusConflict, "ACCOUNT_ALREADY_DEPLOYED", "The wallet account is already deployed")
		}
		return nil
	})
}

func (s *Server) relayCall(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	info, err := s.session(ctx, r)
	if err != nil {
		return err
	}
	var req struct {
		Account   string `json:"account"`
		Target    string `json:"target"`
		Data      string `json:"data"`
		Nonce     string `json:"nonce"`
		Deadline  string `json:"deadline"`
		Relayer   string `json:"relayer"`
		Signature string `json:"signature"`
	}
	if err := decode(w, r, &req); err != nil {
		return err
	}
	if !validAddress(req.Account) || !validAddress(req.Target) || !validAddress(req.Relayer) {
		return badInput("Expected account, target and relayer addresses")
	}
	nonce, nonceOK := uint256(req.Nonce)
	deadline, deadlineOK := uint256(req.Deadline)
	data, dataErr := hexutil.Decode(req.Data)
	if !nonceOK || !deadlineOK || !nonce.IsInt64() || !deadline.IsInt64() || dataErr != nil || len(data) < 4 {
		return badInput("Invalid relay nonce, deadline or calldata")
	}
	sig, err := signature(req.Signature)
	badSig := problem(http.StatusUnprocessableEntity, "BAD_SIGNATURE", "Invalid WalletCall signature")
	if err != nil {
		return badSig
	}
	a, chainTime, err := s.liveAnchor(ctx)
	if err != nil {
		return err
	}
	opts := a.opts(ctx)
	wallet, err := s.walletAt(opts, info.Wallet)
	if err != nil {
		return err
	}
	if !strings.EqualFold(req.Account, wallet.Account) {
		return walletMismatch
	}
	if !wallet.Deployed {
		return problem(http.StatusConflict, "ACCOUNT_NOT_DEPLOYED", "The smart account must be deployed first")
	}
	account, err := bindings.NewSmartAccountCaller(common.HexToAddress(wallet.Account), s.chain)
	if err != nil {
		return err
	}
	target, relayer := common.HexToAddress(req.Target), common.HexToAddress(req.Relayer)
	digest, err := account.HashWalletCall(opts, target, crypto.Keccak256Hash(data), nonce, deadline, relayer)
	if err != nil {
		return err
	}
	signer, err := recoverSigner(digest[:], sig)
	if err != nil || signer != common.HexToAddress(info.Wallet) {
		return badSig
	}
	request := store.RelayRequest{RequestID: common.Hash(digest).Hex(), ChainID: s.manifest.ChainID, Kind: store.RelayKindCall,
		Owner: info.Wallet, Account: wallet.Account, Target: strings.ToLower(req.Target), Data: hexutil.Encode(data),
		Nonce: nonce.Int64(), Deadline: deadline.Int64(), Relayer: strings.ToLower(req.Relayer), Signature: hexutil.Encode(sig)}
	return s.admitRelay(w, ctx, a, request, func() error {
		if request.Relayer != s.config.RelayerAddress {
			return sponsorshipUnavailable
		}
		if wallet.Nonce != req.Nonce {
			return problem(http.StatusConflict, "RELAY_NONCE_MISMATCH", "Wallet nonce has changed")
		}
		if request.Deadline <= chainTime {
			return problem(http.StatusUnprocessableEntity, "EXPIRED", "WalletCall deadline has passed")
		}
		if err := s.chainAPI.factory.ValidateRelayCall(opts, target, data); err != nil {
			return problem(http.StatusUnprocessableEntity, "RELAY_CALL_NOT_ALLOWED", "Relay target, method or arguments are not allowed")
		}
		return nil
	})
}
