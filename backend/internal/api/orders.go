package api

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	ethmath "github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
	"github.com/jackc/pgx/v5"

	"predictmarket/internal/bindings"
	"predictmarket/internal/matcher"
	"predictmarket/internal/protocol"
	"predictmarket/internal/store"
)

var (
	orderMissing      = problem(http.StatusNotFound, "ORDER_NOT_FOUND", "Order was not found")
	walletMismatch    = problem(http.StatusForbidden, "WALLET_MISMATCH", "Funding account does not belong to this session")
	marketClosed      = problem(http.StatusConflict, "MARKET_NOT_OPEN", "Market is not open")
	writerUnavailable = problem(http.StatusServiceUnavailable, "WRITER_UNAVAILABLE", "Order writer is busy or unavailable")
)

type storedOrder struct {
	request                protocol.PlaceOrder
	state                  orderState
	owner, condition       string
	asset, token, exchange string
	deadline, reserved     int64
	limit                  uint8
}

func findOrder(ctx context.Context, q store.Querier, hash string) (storedOrder, error) {
	var rec storedOrder
	err := q.QueryRow(ctx, `SELECT request, state, owner, condition_id, asset, token_id, exchange, deadline, reserved, limit_tick
		FROM api_orders WHERE order_hash=$1`, hash).Scan(&rec.request, &rec.state, &rec.owner, &rec.condition,
		&rec.asset, &rec.token, &rec.exchange, &rec.deadline, &rec.reserved, &rec.limit)
	return rec, err
}

func ownOrder(ctx context.Context, q store.Querier, hash, owner string) (storedOrder, error) {
	rec, err := findOrder(ctx, q, hash)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && rec.owner != owner) {
		return rec, orderMissing
	}
	return rec, err
}

var orderTypes = apitypes.Types{
	"EIP712Domain": {
		{Name: "name", Type: "string"}, {Name: "version", Type: "string"},
		{Name: "chainId", Type: "uint256"}, {Name: "verifyingContract", Type: "address"},
	},
	"Order": {
		{Name: "salt", Type: "uint256"}, {Name: "maker", Type: "address"},
		{Name: "tokenId", Type: "uint256"}, {Name: "side", Type: "uint8"},
		{Name: "makerAmount", Type: "uint256"}, {Name: "takerAmount", Type: "uint256"},
		{Name: "deadline", Type: "uint256"}, {Name: "maxFeeRateBps", Type: "uint16"},
	},
}

type signedInput struct {
	digest   common.Hash
	sig      []byte
	token    *big.Int
	shares   *big.Int
	quote    *big.Int
	deadline *big.Int
}

func uint256(value string) (*big.Int, bool) {
	if value == "" || len(value) > 78 || value[0] < '0' || value[0] > '9' {
		return nil, false
	}
	n, ok := new(big.Int).SetString(value, 10)
	return n, ok && n.BitLen() <= 256 && n.String() == value
}

func parseSigned(req *protocol.PlaceOrder, domain signingDomain) (signedInput, error) {
	var in signedInput
	o := &req.Order
	if !validAddress(o.Maker) || (o.Side != protocol.Buy && o.Side != protocol.Sell) || o.MaxFeeRateBps > 10_000 {
		return in, badInput("Invalid maker, side or maximum fee rate")
	}
	o.Maker = strings.ToLower(o.Maker)
	values := apitypes.TypedDataMessage{"maker": o.Maker, "side": big.NewInt(int64(o.Side)), "maxFeeRateBps": big.NewInt(int64(o.MaxFeeRateBps))}
	fields := []struct{ name, value string }{
		{"salt", o.Salt}, {"tokenId", o.TokenID}, {"makerAmount", o.MakerAmount},
		{"takerAmount", o.TakerAmount}, {"deadline", o.Deadline},
	}
	for _, field := range fields {
		n, ok := uint256(field.value)
		if !ok {
			return in, badInput("Expected a decimal uint256 for " + field.name)
		}
		values[field.name] = n
	}
	in.token, in.deadline = values["tokenId"].(*big.Int), values["deadline"].(*big.Int)
	in.shares, in.quote = values["takerAmount"].(*big.Int), values["makerAmount"].(*big.Int)
	if o.Side == protocol.Sell {
		in.shares, in.quote = in.quote, in.shares
	}
	digest, _, err := apitypes.TypedDataAndHash(apitypes.TypedData{
		Types: orderTypes, PrimaryType: "Order", Message: values,
		Domain: apitypes.TypedDataDomain{Name: domain.Name, Version: domain.Version,
			ChainId: (*ethmath.HexOrDecimal256)(big.NewInt(domain.ChainID)), VerifyingContract: domain.VerifyingContract},
	})
	if err != nil {
		return in, err
	}
	in.digest = common.BytesToHash(digest)
	if in.sig, err = signature(req.Signature); err != nil {
		return in, problem(http.StatusUnprocessableEntity, "BAD_SIGNATURE", "Invalid order signature")
	}
	req.Signature = hexutil.Encode(in.sig)
	return in, nil
}

func newOrder(req protocol.PlaceOrder, in signedInput, m market, owner string) (storedOrder, matcher.PlaceOrder, error) {
	if req.TimeInForce != string(matcher.GTC) {
		return storedOrder{}, matcher.PlaceOrder{}, problem(http.StatusUnprocessableEntity, "BAD_TIF", "Only GTC orders are accepted")
	}
	if !in.shares.IsInt64() || in.shares.Int64() <= 0 || in.shares.Int64() > matcher.MaxOrderShares ||
		in.shares.Int64()%matcher.SizeStep != 0 {
		return storedOrder{}, matcher.PlaceOrder{}, problem(http.StatusUnprocessableEntity, "BAD_SHARES", "Shares are outside the supported range or size step")
	}
	shares := in.shares.Int64()
	perTick := shares / matcher.PriceScale
	if !in.quote.IsInt64() || in.quote.Int64()%perTick != 0 ||
		in.quote.Int64()/perTick < matcher.TickMin || in.quote.Int64()/perTick > matcher.TickMax {
		return storedOrder{}, matcher.PlaceOrder{}, problem(http.StatusUnprocessableEntity, "BAD_TICK", "Price must be an exact tick from 0.01 to 0.99")
	}
	tick := uint8(in.quote.Int64() / perTick)
	if !in.deadline.IsInt64() || in.deadline.Int64() > m.ClosesAt.Unix() {
		return storedOrder{}, matcher.PlaceOrder{}, problem(http.StatusUnprocessableEntity, "BAD_DEADLINE", "Order deadline must be at or before market close")
	}
	if req.Order.MaxFeeRateBps < m.FeeRateBps {
		return storedOrder{}, matcher.PlaceOrder{}, problem(http.StatusUnprocessableEntity, "FEE_LIMIT", "Market fee rate exceeds the signed limit")
	}
	token, outcome, yesTick := matcher.YES, "YES", tick
	switch req.Order.TokenID {
	case m.YesTokenID:
	case m.NoTokenID:
		token, outcome, yesTick = matcher.NO, "NO", matcher.PriceScale-tick
	default:
		return storedOrder{}, matcher.PlaceOrder{}, problem(http.StatusUnprocessableEntity, "BAD_TOKEN", "Token does not belong to this market")
	}
	hash := in.digest.Hex()
	o := storedOrder{
		request: req, owner: owner, condition: m.ConditionID, exchange: m.SigningDomain.VerifyingContract,
		deadline: in.deadline.Int64(), limit: tick, asset: m.TradeCollateral,
		state: orderState{OrderHash: hash, MarketID: m.MarketID, OutcomeLabel: outcome, Side: req.Order.Side,
			TimeInForce: req.TimeInForce, YesPriceTick: yesTick, TotalShares: decimal(shares)},
	}
	if req.Order.Side == protocol.Sell {
		o.asset, o.token = m.CTF, req.Order.TokenID
	}
	return o, matcher.PlaceOrder{
		OrderHash: hash, Maker: req.Order.Maker, Token: token, Side: req.Order.Side,
		Tick: tick, Shares: shares, DeadlineUnix: o.deadline, TimeInForce: matcher.GTC,
		Signed: protocol.SignedOrder{OrderHash: hash, Order: req.Order, Signature: req.Signature},
	}, nil
}

func decimal(value int64) string { return strconv.FormatInt(value, 10) }

func reserve(o protocol.Order, tick uint8, shares int64) (amount, fee int64) {
	if o.Side == protocol.Sell {
		return shares, 0
	}
	// MaxOrderShares * 10000 fits uint64, but not int64.
	fee = int64(uint64(shares) * uint64(o.MaxFeeRateBps) / 40000)
	return shares/matcher.PriceScale*int64(tick) + fee, fee
}

func (s *Server) liveAnchor(ctx context.Context) (anchor, int64, error) {
	head, err := s.chain.HeaderByNumber(ctx, nil)
	if err != nil {
		return anchor{}, 0, chainNotReady
	}
	return anchor{head.Number.Int64(), head.Hash()}, int64(head.Time), nil
}

func (s *Server) verifyOrder(
	ctx context.Context, q store.Querier, m market, a, live anchor, chainTime int64, o storedOrder, in signedInput, extra int64,
) error {
	now := max(time.Now().Unix(), chainTime)
	if now >= m.ClosesAt.Unix() {
		return marketClosed
	}
	if now >= o.deadline {
		return problem(http.StatusUnprocessableEntity, "EXPIRED", "Order deadline has passed")
	}
	opts := live.opts(ctx)
	exchange := s.chainAPI.exchanges[m.Kind]
	canceled, err := exchange.Cancelled(opts, in.digest)
	if err != nil {
		return err
	}
	filled, err := exchange.FilledShares(opts, in.digest)
	if err != nil {
		return err
	}
	expected := new(big.Int)
	if o.state.ConfirmedShares != "" {
		expected.SetString(o.state.ConfirmedShares, 10)
	}
	if canceled || filled.Cmp(expected) != 0 {
		return problem(http.StatusConflict, "ORDER_NOT_EXECUTABLE", "Signed order was already cancelled or filled on-chain")
	}
	payout, err := s.chainAPI.ctf[m.Kind].PayoutDenominator(opts, common.HexToHash(m.ConditionID))
	if err != nil {
		return err
	}
	if payout.Sign() != 0 {
		return marketClosed
	}
	maker := common.HexToAddress(o.request.Order.Maker)
	owner := common.HexToAddress(o.owner)
	if err := s.verifyMaker(opts, maker, owner, in); err != nil {
		return err
	}
	total, approved, err := reservations(ctx, q, o.request.Order.Maker, o.asset, o.token, o.exchange)
	if err != nil {
		return err
	}
	total.Add(total, big.NewInt(extra))
	approved.Add(approved, big.NewInt(extra))
	for _, block := range []anchor{a, live} {
		if err := s.checkAssets(block.opts(ctx), m.Kind, o, maker, in.token, total, approved); err != nil {
			return err
		}
		if a.hash == live.hash {
			break
		}
	}
	if err := s.checkAnchor(ctx, a); err != nil {
		return err
	}
	return s.checkAnchor(ctx, live)
}

func (s *Server) verifyMaker(opts *bind.CallOpts, maker, owner common.Address, order signedInput) error {
	ctx := opts.Context
	code, err := s.chain.CodeAtHash(ctx, maker, opts.BlockHash)
	if err != nil {
		return err
	}
	badSig := problem(http.StatusUnprocessableEntity, "BAD_SIGNATURE", "Invalid order signature")
	if len(code) == 0 {
		if maker != owner {
			return walletMismatch
		}
		signer, err := recoverSigner(order.digest[:], order.sig)
		if err != nil || signer != maker {
			return badSig
		}
		return nil
	}
	walletOwner, err := s.chainAPI.factory.OwnerOf(opts, maker)
	if err != nil {
		return err
	}
	if walletOwner != owner {
		return walletMismatch
	}
	account, err := bindings.NewSmartAccountCaller(maker, s.chain)
	if err != nil {
		return err
	}
	magic, err := account.IsValidSignature(opts, order.digest, order.sig)
	if err != nil {
		return err
	}
	if magic != [4]byte{0x16, 0x26, 0xba, 0x7e} {
		return badSig
	}
	return nil
}

func reservations(ctx context.Context, q store.Querier, account, asset, token, exchange string) (*big.Int, *big.Int, error) {
	var all, forExchange string
	err := q.QueryRow(ctx, `SELECT COALESCE(sum(reserved),0)::text,
		COALESCE(sum(reserved) FILTER (WHERE exchange=$4),0)::text
		FROM api_orders WHERE account=$1 AND asset=$2 AND token_id=$3 AND reserved>0`,
		account, asset, token, exchange).Scan(&all, &forExchange)
	if err != nil {
		return nil, nil, err
	}
	total, _ := new(big.Int).SetString(all, 10)
	approved, _ := new(big.Int).SetString(forExchange, 10)
	return total, approved, nil
}

func (s *Server) checkAssets(opts *bind.CallOpts, kind string, o storedOrder, maker common.Address, token, total, approved *big.Int) error {
	exchange := common.HexToAddress(o.exchange)
	balanceErr := problem(http.StatusUnprocessableEntity, "INSUFFICIENT_BALANCE", "Balance is insufficient after other order reservations")
	allowanceErr := problem(http.StatusUnprocessableEntity, "INSUFFICIENT_ALLOWANCE", "Exchange allowance is insufficient after other order reservations")
	if o.request.Order.Side == protocol.Buy {
		balance, err := s.chainAPI.collateral.BalanceOf(opts, maker)
		if err != nil {
			return err
		}
		if balance.Cmp(total) < 0 {
			return balanceErr
		}
		allowance, err := s.chainAPI.collateral.Allowance(opts, maker, exchange)
		if err != nil {
			return err
		}
		if allowance.Cmp(approved) < 0 {
			return allowanceErr
		}
	} else {
		ctf := s.chainAPI.ctf[kind]
		balance, err := ctf.BalanceOf(opts, maker, token)
		if err != nil {
			return err
		}
		if balance.Cmp(total) < 0 {
			return balanceErr
		}
		ok, err := ctf.IsApprovedForAll(opts, maker, exchange)
		if err != nil {
			return err
		}
		if !ok {
			return allowanceErr
		}
	}
	return nil
}

type placement struct {
	state   orderState
	created bool
	reject  string
}

func (s *Server) place(w http.ResponseWriter, r *http.Request) error {
	info, err := s.session(r.Context(), r)
	if err != nil {
		return err
	}
	var req protocol.PlaceOrder
	if err := decode(w, r, &req); err != nil {
		return err
	}
	condition, ok := conditionForMarket(req.MarketID)
	if !ok {
		return marketMissing
	}
	value, err := s.writer.submit(r.Context(), func(ctx context.Context, tx pgx.Tx, frames *[]streamFrame) (any, error) {
		a, err := s.confirmed(ctx, tx)
		if err != nil {
			return nil, err
		}
		m, err := s.marketByCondition(ctx, tx, a, condition)
		if err != nil {
			return nil, err
		}
		req.MarketID = m.MarketID
		in, err := parseSigned(&req, m.SigningDomain)
		if err != nil {
			return nil, err
		}
		existing, err := findOrder(ctx, tx, in.digest.Hex())
		switch {
		case err == nil:
			if existing.owner != info.Wallet {
				return nil, walletMismatch
			}
			if existing.request != req {
				return nil, problem(http.StatusConflict, "ORDER_HASH_CONFLICT", "Order hash is already bound to different submission parameters")
			}
			return placement{state: existing.state}, nil
		case !errors.Is(err, pgx.ErrNoRows):
			return nil, err
		}
		rec, order, err := newOrder(req, in, m, info.Wallet)
		if err != nil {
			return nil, err
		}
		live, chainTime, err := s.liveAnchor(ctx)
		if err != nil {
			return nil, err
		}
		needed, _ := reserve(req.Order, rec.limit, order.Shares)
		if err := s.verifyOrder(ctx, tx, m, a, live, chainTime, rec, in, needed); err != nil {
			return nil, err
		}
		out, err := s.writer.apply(ctx, tx, frames, matcher.Command{ConditionID: condition, Kind: protocol.PlaceCommand, Place: &order}, &rec, m)
		if err != nil {
			return nil, err
		}
		if out.Rejected != "" {
			return placement{reject: out.Rejected}, nil
		}
		stored, err := findOrder(ctx, tx, order.OrderHash)
		return placement{created: true, state: stored.state}, err
	})
	if err != nil {
		return err
	}
	result := value.(placement)
	if result.reject != "" {
		return problem(http.StatusUnprocessableEntity, result.reject, "Order was not accepted by the matcher")
	}
	status := http.StatusOK
	if result.created {
		status = http.StatusCreated
	}
	state := result.state
	pending, _ := strconv.ParseInt(state.PendingShares, 10, 64)
	confirmed, _ := strconv.ParseInt(state.ConfirmedShares, 10, 64)
	respond(w, status, orderResult{state.OrderHash, state, decimal(pending + confirmed), state.UnmatchedShares})
	return nil
}

func orderHash(r *http.Request) string { return strings.ToLower(r.PathValue("orderHash")) }

func (s *Server) getOrder(w http.ResponseWriter, r *http.Request) error {
	info, err := s.session(r.Context(), r)
	if err != nil {
		return err
	}
	rec, err := ownOrder(r.Context(), s.db.Pool, orderHash(r), info.Wallet)
	if err != nil {
		return err
	}
	respond(w, http.StatusOK, rec.state)
	return nil
}

func (s *Server) cancelOrder(w http.ResponseWriter, r *http.Request) error {
	info, err := s.session(r.Context(), r)
	if err != nil {
		return err
	}
	hash := orderHash(r)
	value, err := s.writer.submit(r.Context(), func(ctx context.Context, tx pgx.Tx, frames *[]streamFrame) (any, error) {
		o, err := ownOrder(ctx, tx, hash, info.Wallet)
		if err != nil {
			return nil, err
		}
		if o.state.OpenState != "CLOSED" && !o.state.Canceled {
			out, err := s.writer.apply(ctx, tx, frames, matcher.Command{ConditionID: o.condition, Kind: protocol.CancelCommand, OrderHash: hash}, nil, market{})
			if err != nil {
				return nil, err
			}
			if out.Rejected != "" {
				return nil, fmt.Errorf("cancel persisted order: %s", out.Rejected)
			}
			o, err = findOrder(ctx, tx, hash)
			if err != nil {
				return nil, err
			}
		}
		return o.state.PendingShares, nil
	})
	if err != nil {
		return err
	}
	respond(w, http.StatusOK, map[string]string{"pendingShares": value.(string)})
	return nil
}

func pageLimit(text string) (int, error) {
	if text == "" {
		return 50, nil
	}
	n, err := strconv.Atoi(text)
	if err != nil || n < 1 || n > 100 {
		return 0, badInput("limit must be between 1 and 100")
	}
	return n, nil
}

func (s *Server) listOrders(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	info, err := s.session(ctx, r)
	if err != nil {
		return err
	}
	query := r.URL.Query()
	limit, err := pageLimit(query.Get("limit"))
	if err != nil {
		return err
	}
	var cursor int64
	if value := query.Get("cursor"); value != "" {
		cursor, err = strconv.ParseInt(value, 10, 64)
		if err != nil || cursor < 1 {
			return badInput("Invalid order cursor")
		}
	}
	open := query.Get("open")
	if open != "" && open != "true" && open != "false" {
		return badInput("open must be true or false")
	}
	rows, err := s.db.Pool.Query(ctx, `SELECT created_seq, state FROM api_orders
		WHERE owner=$1 AND ($2='' OR market_id=$2) AND (NOT $3 OR state->>'openState'='OPEN')
		AND ($4::bigint=0 OR created_seq<$4) ORDER BY created_seq DESC LIMIT $5`,
		info.Wallet, query.Get("marketId"), open == "true", cursor, limit+1)
	if err != nil {
		return err
	}
	defer rows.Close()
	list := []orderState{}
	var last int64
	for rows.Next() {
		if len(list) == limit {
			w.Header().Set("X-Next-Cursor", decimal(last))
			break
		}
		var o orderState
		if err := rows.Scan(&last, &o); err != nil {
			return err
		}
		list = append(list, o)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	respond(w, http.StatusOK, list)
	return nil
}
