package api

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/gorilla/websocket"

	"predictmarket/internal/bindings"
	"predictmarket/internal/indexer"
	"predictmarket/internal/protocol"
	"predictmarket/internal/store"
	"predictmarket/internal/testchain"
	"predictmarket/internal/testutil"
	"predictmarket/internal/worker"
)

const testOrigin = "http://127.0.0.1:3000"

type apiTestClient struct {
	*http.Client
	base string
}

func newTestClient(base string) *apiTestClient {
	jar, _ := cookiejar.New(nil)
	return &apiTestClient{&http.Client{Jar: jar, Timeout: 5 * time.Second}, base}
}

func callAPI[T any](t *testing.T, c *apiTestClient, method, path string, body any, status int) T {
	t.Helper()
	var raw []byte
	if body != nil {
		var err error
		raw, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}
	req, err := http.NewRequestWithContext(t.Context(), method, c.base+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", testOrigin)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != status {
		t.Fatalf("%s %s: want %d, got %d: %s (%v)", method, path, status, resp.StatusCode, data, err)
	}
	var out T
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("%s %s: parse %s: %v", method, path, data, err)
	}
	return out
}

func login(t *testing.T, c *apiTestClient, chain int64, key, wrongKey *ecdsa.PrivateKey) {
	t.Helper()
	addr := crypto.PubkeyToAddress(key.PublicKey).Hex()
	challenge := callAPI[struct{ Message string }](t, c, "POST", "/v1/auth/challenge",
		map[string]any{"wallet": addr, "chainId": chain}, http.StatusOK)
	sign := func(key *ecdsa.PrivateKey) map[string]string {
		sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		return map[string]string{"message": challenge.Message, "signature": hexutil.Encode(sig)}
	}
	if wrongKey != nil {
		callAPI[any](t, c, "POST", "/v1/auth/session", sign(wrongKey), http.StatusUnauthorized)
	}
	credentials := sign(key)
	info := callAPI[session](t, c, "POST", "/v1/auth/session", credentials, http.StatusOK)
	if !strings.EqualFold(info.Wallet, addr) {
		t.Fatalf("login wallet %s != %s", info.Wallet, addr)
	}
	callAPI[any](t, c, "POST", "/v1/auth/session", credentials, http.StatusUnauthorized)
}

func connectWS(t *testing.T, c *apiTestClient) *websocket.Conn {
	t.Helper()
	u, err := url.Parse(c.base + "/v1/ws")
	if err != nil {
		t.Fatal(err)
	}
	h := http.Header{"Origin": []string{testOrigin}}
	for _, cookie := range c.Jar.Cookies(u) {
		h.Add("Cookie", cookie.String())
	}
	u.Scheme = "ws"
	conn, _, err := websocket.DefaultDialer.DialContext(t.Context(), u.String(), h)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func readFrame(t *testing.T, conn *websocket.Conn, kind string) streamFrame {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	var frame streamFrame
	if err := conn.ReadJSON(&frame); err != nil {
		t.Fatal(err)
	}
	if kind != "" && frame.Kind != kind {
		t.Fatalf("want %q frame, got %+v", kind, frame)
	}
	return frame
}

func subscribeTest(t *testing.T, conn *websocket.Conn, topic, condition string) {
	t.Helper()
	msg := map[string]string{"op": "subscribe", "topic": topic}
	if condition != "" {
		msg["conditionId"] = condition
	}
	if err := conn.WriteJSON(msg); err != nil {
		t.Fatal(err)
	}
	ack := readFrame(t, conn, "subscribed")
	if ack.Subscription != topic || ack.ConditionID != condition || ack.Topic != "" {
		t.Fatalf("invalid subscription acknowledgement: %+v", ack)
	}
}

func signedPlace(t *testing.T, key *ecdsa.PrivateKey, maker common.Address, m market, salt int64, yes bool, quote, shares int64) protocol.PlaceOrder {
	t.Helper()
	return signedPlaceSide(t, key, maker, m, salt, protocol.Buy, yes, quote, shares)
}

func signedPlaceSide(t *testing.T, key *ecdsa.PrivateKey, maker common.Address, m market, salt int64, side protocol.Side, yes bool, quote, shares int64) protocol.PlaceOrder {
	t.Helper()
	tokenID := m.NoTokenID
	if yes {
		tokenID = m.YesTokenID
	}
	id, _ := new(big.Int).SetString(tokenID, 10)
	makerAmount, takerAmount := quote, shares
	if side == protocol.Sell {
		makerAmount, takerAmount = shares, quote
	}
	input := testchain.OrderInput{
		Salt: big.NewInt(salt), Maker: maker, TokenID: id, Side: uint8(side),
		MakerAmount: big.NewInt(makerAmount), TakerAmount: big.NewInt(takerAmount), Deadline: big.NewInt(m.ClosesAt.Unix()),
		MaxFeeRateBps: m.FeeRateBps,
	}
	sig, _, err := testchain.SignOrder(key, big.NewInt(m.SigningDomain.ChainID), common.HexToAddress(m.SigningDomain.VerifyingContract), input)
	if err != nil {
		t.Fatal(err)
	}
	return protocol.PlaceOrder{MarketID: m.MarketID, TimeInForce: "GTC", Signature: hexutil.Encode(sig), Order: protocol.Order{
		Salt: input.Salt.String(), Maker: maker.Hex(), TokenID: tokenID, Side: side,
		MakerAmount: input.MakerAmount.String(), TakerAmount: input.TakerAmount.String(), Deadline: input.Deadline.String(),
		MaxFeeRateBps: input.MaxFeeRateBps,
	}}
}

func eventually(t *testing.T, check func() bool) {
	t.Helper()
	until := time.Now().Add(15 * time.Second)
	for time.Now().Before(until) {
		if check() {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("timed out waiting for chain or API state")
}

func registerFixedEvent(t *testing.T, chain *testchain.Harness, admin *ecdsa.PrivateKey, closeAt int64) string {
	t.Helper()
	ctx := t.Context()
	p := chain.Manifest.Profiles["NEG_RISK"]
	registryAddress := common.HexToAddress(p.Registry)
	registry, err := bindings.NewFixedEventRegistry(registryAddress, chain.Client)
	if err != nil {
		t.Fatal(err)
	}
	exchange, err := bindings.NewDemoExchange(common.HexToAddress(p.Exchange), chain.Client)
	if err != nil {
		t.Fatal(err)
	}
	opts, err := chain.Transactor(admin)
	if err != nil {
		t.Fatal(err)
	}
	opts.Context = ctx
	call := &bind.CallOpts{Context: ctx}
	reward, err := registry.Reward(call)
	if err != nil {
		t.Fatal(err)
	}
	if reward.Sign() > 0 {
		total := new(big.Int).Mul(reward, big.NewInt(2))
		if err := chain.MintUSD(admin, opts.From, total); err != nil {
			t.Fatal(err)
		}
		if err := chain.ApproveCollateral(admin, registryAddress, total); err != nil {
			t.Fatal(err)
		}
	}
	key := crypto.Keccak256Hash([]byte("api test fixed event " + decimal(time.Now().UnixNano())))
	rules := crypto.Keccak256Hash([]byte("api test fixed event rules"))
	options := []bindings.FixedEventRegistryOptionInput{
		{Question: "Option A wins", ResolutionSource: "https://example.invalid", RulesHash: crypto.Keccak256Hash([]byte("option A rules"))},
		{Question: "Option B wins", ResolutionSource: "https://example.invalid", RulesHash: crypto.Keccak256Hash([]byte("option B rules"))},
	}
	tx, err := registry.CreateEvent(opts, key, rules, uint64(closeAt), options)
	if err != nil {
		t.Fatalf("create fixed event: %v", err)
	}
	if _, err := chain.WaitMined(ctx, tx); err != nil {
		t.Fatal(err)
	}
	id, err := registry.MarketForEventKey(call, key)
	if err != nil {
		t.Fatal(err)
	}
	questions, err := registry.GetQuestionIds(call, id)
	if err != nil || len(questions) != 2 {
		t.Fatalf("fixed event questions: %v %v", questions, err)
	}
	for i := len(questions) - 1; i >= 0; i-- {
		tx, err := exchange.RegisterMarket(opts, questions[i], 0, common.Address{})
		if err != nil {
			t.Fatalf("register option %d: %v", i, err)
		}
		if _, err := chain.WaitMined(ctx, tx); err != nil {
			t.Fatal(err)
		}
	}
	return common.Hash(id).Hex()
}

func TestAPIWithLocalChain(t *testing.T) {
	dbURL, rpcURL, manifestPath := os.Getenv("TEST_DATABASE_URL"), os.Getenv("TEST_RPC_URL"), os.Getenv("DEPLOYMENT_MANIFEST")
	if dbURL == "" || rpcURL == "" || manifestPath == "" {
		t.Skip("set TEST_DATABASE_URL, TEST_RPC_URL and DEPLOYMENT_MANIFEST for real PostgreSQL and Anvil")
	}
	rpc, err := url.Parse(rpcURL)
	if err != nil || (rpc.Hostname() != "localhost" && !net.ParseIP(rpc.Hostname()).IsLoopback()) {
		t.Fatal("TEST_RPC_URL must be a disposable loopback Anvil node")
	}
	unlock, err := testutil.LockChain()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(unlock)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	dbURL, err = testutil.IsolateDatabase(ctx, dbURL, "predictmarket_api_"+randomHex(6))
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	chain, err := testchain.Connect(ctx, rpcURL, manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(chain.Client.Close)
	manifest := chain.Manifest
	if manifest.ChainID != 31337 {
		t.Fatal("expected local Anvil chain ID 31337")
	}
	chainSnapshot, err := chain.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := chain.Revert(ctx, chainSnapshot); err != nil {
			t.Error(err)
		}
	})
	key := func(index int) (*ecdsa.PrivateKey, common.Address) {
		t.Helper()
		key, addr, err := testchain.AnvilKey(index)
		if err != nil {
			t.Fatal(err)
		}
		return key, addr
	}
	admin, _ := key(1)
	_, feeReceiver := key(4)
	makerKey, makerAddress := key(5)
	takerKey, takerAddress := key(6)
	aliceKey, aliceAddress := key(8)
	bobKey, bobAddress := key(9)
	_, relayer := key(0)
	closeAt := time.Now().Add(time.Hour).Unix()
	created, err := chain.CreateBinaryMarket(admin, uint64(time.Now().UnixNano()), uint64(closeAt), 500, feeReceiver)
	if err != nil {
		t.Fatal(err)
	}
	fixedID := registerFixedEvent(t, chain, admin, closeAt)
	exchange := common.HexToAddress(manifest.Profiles["BINARY"].Exchange)
	for _, actor := range []struct {
		key       *ecdsa.PrivateKey
		addr      common.Address
		allowance int64
	}{
		{aliceKey, aliceAddress, 7_000_000}, {bobKey, bobAddress, 20_000_000},
		{makerKey, makerAddress, 10_000_000}, {takerKey, takerAddress, 10_000_000},
	} {
		if err := chain.MintUSD(admin, actor.addr, big.NewInt(25_000_000)); err != nil {
			t.Fatal(err)
		}
		if err := chain.ApproveCollateral(actor.key, exchange, big.NewInt(actor.allowance)); err != nil {
			t.Fatal(err)
		}
	}
	fundedAt, err := chain.Client.BlockNumber(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := chain.MineEmptyBlocks(ctx, 3); err != nil {
		t.Fatal(err)
	}
	var watched []common.Address
	for _, address := range manifest.WatchedAddresses() {
		watched = append(watched, common.HexToAddress(address))
	}
	logger := log.New(io.Discard, "", 0)
	idx, err := indexer.New(db, indexer.NewEthSource(chain.Client, chain.Client.Client()), indexer.Config{
		ChainID: manifest.ChainID, StartBlock: uint64(manifest.DeployedAtBlock), WatchedAddresses: watched,
		PollInterval: 50 * time.Millisecond, Logger: logger,
	})
	if err != nil {
		t.Fatal(err)
	}
	idxDone := make(chan error, 1)
	go func() { idxDone <- idx.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := <-idxDone; err != nil && !errors.Is(err, context.Canceled) {
			t.Error(err)
		}
	})
	const depth = 2
	eventually(t, func() bool {
		tip, err := store.ConfirmedTip(ctx, db.Pool, manifest.ChainID, depth)
		return err == nil && tip >= int64(fundedAt)
	})
	cfg := Config{WebOrigin: testOrigin, ConfirmationDepth: depth, RelayerAddress: relayer.Hex(), RelayMaxGas: 3_000_000}
	startAPI := func() (string, func()) {
		t.Helper()
		appCtx, stop := context.WithCancel(ctx)
		app, err := New(appCtx, db, chain.Client, manifest, cfg)
		if err != nil {
			stop()
			t.Fatal(err)
		}
		server := httptest.NewServer(app.Handler())
		close := func() {
			stop()
			<-app.Done()
			server.Close()
		}
		t.Cleanup(close)
		return server.URL, close
	}
	base, stopAPI := startAPI()
	alice, bob, public := newTestClient(base), newTestClient(base), newTestClient(base)
	callAPI[any](t, public, "GET", "/readyz", nil, http.StatusOK)
	condition := created.ConditionID.Hex()
	marketID := "m-" + condition[2:]
	items := callAPI[struct{ Events []event }](t, public, "GET", "/v1/events?kind=BINARY&status=OPEN", nil, http.StatusOK)
	if len(items.Events) == 0 {
		t.Fatal("no confirmed markets")
	}
	m := callAPI[market](t, public, "GET", "/v1/markets/"+marketID, nil, http.StatusOK)
	if m.YesTokenID != created.YesTokenID.String() || m.Status != "OPEN" || m.FeeRateBps != 500 {
		t.Fatalf("market metadata does not match registration: %+v", m)
	}
	e := callAPI[event](t, public, "GET", "/v1/events/"+m.EventID, nil, http.StatusOK)
	if len(e.Markets) != 1 || e.Markets[0].MarketID != marketID || e.ResolutionSource == "" {
		t.Fatalf("invalid event metadata: %+v", e)
	}
	fixed := callAPI[struct{ Events []event }](t, public, "GET", "/v1/events?kind=NEGRISK&limit=100", nil, http.StatusOK)
	foundFixed := false
	for _, e := range fixed.Events {
		if e.AdapterMarketID != fixedID {
			continue
		}
		foundFixed = true
		if len(e.Markets) != 2 || e.Markets[0].OutcomeIndex != 0 || e.Markets[1].OutcomeIndex != 1 ||
			e.Markets[0].OutcomeLabel != "Option A wins" || e.ReportedOutcomes == nil || *e.ReportedOutcomes != 0 {
			t.Fatalf("invalid fixed event metadata: %+v", e)
		}
	}
	if !foundFixed {
		t.Fatalf("confirmed fixed event %s is missing", fixedID)
	}
	login(t, alice, manifest.ChainID, aliceKey, bobKey)
	login(t, bob, manifest.ChainID, bobKey, nil)
	pubs, private, other := connectWS(t, public), connectWS(t, alice), connectWS(t, bob)
	if err := pubs.WriteJSON(map[string]string{"op": "subscribe", "topic": "user"}); err != nil {
		t.Fatal(err)
	}
	if f := readFrame(t, pubs, "error"); f.Code != "UNAUTHENTICATED" {
		t.Fatalf("anonymous user subscription: %+v", f)
	}
	subscribeTest(t, pubs, "book", condition)
	subscribeTest(t, private, "user", "")
	subscribeTest(t, other, "user", "")
	initial := callAPI[book](t, public, "GET", "/v1/books/"+condition, nil, http.StatusOK)
	if initial.BookSeq != "0" || len(initial.Bids) != 0 || len(initial.Asks) != 0 {
		t.Fatalf("initial order book: %+v", initial)
	}

	bid := signedPlace(t, aliceKey, aliceAddress, m, 1, true, 6_000_000, 10_000_000)
	placed := callAPI[orderResult](t, alice, "POST", "/v1/orders", bid, http.StatusCreated)
	if placed.QueuedShares != "10000000" || placed.Status.ReservedFeeAmount != "125000" {
		t.Fatalf("incorrect order or fee reserve: %+v", placed)
	}
	delta := readFrame(t, pubs, "book.delta")
	updated := readFrame(t, private, "order.updated")
	if delta.BookSeq != "1" || len(delta.Changes) != 1 || delta.Changes[0] != (protocol.BookLevel{Side: "BID", Tick: 60, Shares: "10000000"}) ||
		updated.Order == nil || updated.Order.OrderHash != placed.OrderHash {
		t.Fatalf("unexpected committed events: %+v %+v", delta, updated)
	}
	snapshot := callAPI[book](t, public, "GET", "/v1/books/"+condition, nil, http.StatusOK)
	if snapshot.BookSeq != delta.BookSeq || len(snapshot.Bids) != 1 || snapshot.Bids[0].Shares != "10000000" {
		t.Fatalf("REST snapshot does not include the published delta: %+v", snapshot)
	}
	if err := other.WriteJSON(map[string]string{"op": "unsubscribe", "topic": "user"}); err != nil {
		t.Fatal(err)
	}
	readFrame(t, other, "unsubscribed") // Alice's update must not precede this.
	callAPI[orderResult](t, alice, "POST", "/v1/orders", bid, http.StatusOK)
	conflict := bid
	conflict.TimeInForce = "FAK"
	callAPI[any](t, alice, "POST", "/v1/orders", conflict, http.StatusConflict)
	more := signedPlace(t, aliceKey, aliceAddress, m, 2, true, 6_000_000, 10_000_000)
	rejected := callAPI[map[string]string](t, alice, "POST", "/v1/orders", more, http.StatusUnprocessableEntity)
	if rejected["code"] != "INSUFFICIENT_ALLOWANCE" {
		t.Fatalf("missing soft allowance check: %+v", rejected)
	}
	path := "/v1/orders/" + placed.OrderHash
	callAPI[any](t, bob, "GET", path, nil, http.StatusNotFound)
	callAPI[any](t, bob, "DELETE", path, nil, http.StatusNotFound)

	noBid := signedPlace(t, bobKey, bobAddress, m, 1, false, 2_700_000, 6_000_000)
	matched := callAPI[orderResult](t, bob, "POST", "/v1/orders", noBid, http.StatusCreated)
	if matched.MatchedShares != "6000000" || matched.QueuedShares != "0" {
		t.Fatalf("complementary buy did not match: %+v", matched)
	}
	openFills := callAPI[[]fillState](t, bob, "GET", "/v1/me/fills?orderHash="+matched.OrderHash, nil, http.StatusOK)
	if len(openFills) != 1 || openFills[0].Status != protocol.Matched || openFills[0].MatchKind != "MINT" {
		t.Fatalf("no fill was committed with the outbox: %+v", openFills)
	}
	canceled := callAPI[map[string]string](t, alice, "DELETE", path, nil, http.StatusOK)
	if canceled["pendingShares"] != "6000000" {
		t.Fatalf("cancel affected pending shares: %+v", canceled)
	}
	before := callAPI[orderState](t, alice, "GET", path, nil, http.StatusOK)
	callAPI[any](t, alice, "DELETE", path, nil, http.StatusOK)
	after := callAPI[orderState](t, alice, "GET", path, nil, http.StatusOK)
	if before.Revision != after.Revision || after.ClosedUnfilledShares != "4000000" {
		t.Fatalf("cancel is not idempotent: %+v => %+v", before, after)
	}

	// Revoking the second taker's allowance before broadcast must fail the
	// batch without discarding the funded maker's original resting order.
	maker, taker := newTestClient(base), newTestClient(base)
	login(t, maker, manifest.ChainID, makerKey, nil)
	login(t, taker, manifest.ChainID, takerKey, nil)
	makerBid := signedPlace(t, makerKey, makerAddress, m, 1, true, 1_200_000, 2_000_000)
	restoreOrder := callAPI[orderResult](t, maker, "POST", "/v1/orders", makerBid, http.StatusCreated)
	takerBid := signedPlace(t, takerKey, takerAddress, m, 1, false, 450_000, 1_000_000)
	failOrder := callAPI[orderResult](t, taker, "POST", "/v1/orders", takerBid, http.StatusCreated)
	if failOrder.MatchedShares != "1000000" {
		t.Fatalf("failed-settlement fixture did not match: %+v", failOrder)
	}
	if err := chain.ApproveCollateral(takerKey, exchange, big.NewInt(0)); err != nil {
		t.Fatal(err)
	}

	stopAPI()
	base, _ = startAPI()
	alice.base, bob.base, public.base = base, base, base
	maker.base, taker.base = base, base
	replayed := callAPI[orderState](t, alice, "GET", path, nil, http.StatusOK)
	if replayed != after {
		t.Fatalf("restarted API returned different order: %+v => %+v", after, replayed)
	}
	other = connectWS(t, bob)
	subscribeTest(t, other, "user", "")
	workerDone := make(chan error, 1)
	go func() {
		workerDone <- worker.Run(ctx, worker.Config{
			DatabaseURL: dbURL, RPCURL: rpcURL, ManifestPath: manifestPath,
			OperatorKey: testchain.AnvilKeys[3], RelayerKey: testchain.AnvilKeys[0], ConfirmationDepth: depth,
			SettlementPoll: 100 * time.Millisecond, RelayPoll: 100 * time.Millisecond, TxTimeout: 5 * time.Second, RelayMaxGas: cfg.RelayMaxGas,
		}, logger)
	}()
	t.Cleanup(func() {
		cancel()
		if err := <-workerDone; err != nil && !errors.Is(err, context.Canceled) {
			t.Error(err)
		}
	})
	mine := func() {
		t.Helper()
		if err := chain.MineEmptyBlocks(ctx, 1); err != nil {
			t.Fatal(err)
		}
	}
	eventually(t, func() bool {
		mine()
		fills := callAPI[[]fillState](t, bob, "GET", "/v1/me/fills?orderHash="+matched.OrderHash, nil, http.StatusOK)
		return len(fills) == 1 && fills[0].Status == protocol.Confirmed
	})
	var lastRevision int64
	for {
		frame := readFrame(t, other, "")
		if frame.Kind != "fill.updated" {
			continue
		}
		rev, err := strconv.ParseInt(frame.Revision, 10, 64)
		if err != nil || rev <= lastRevision || frame.Fill == nil || frame.Fill.OrderHash != matched.OrderHash {
			t.Fatalf("invalid fill revision or ownership: %+v", frame)
		}
		lastRevision = rev
		if frame.Fill.Status == protocol.Confirmed {
			if frame.Fill.FeeAmount != "72000" || !validHash(frame.Fill.TxHash) {
				t.Fatalf("incorrect on-chain fee or hash: %+v", frame.Fill)
			}
			break
		}
	}
	final := callAPI[orderState](t, alice, "GET", path, nil, http.StatusOK)
	if final.PendingShares != "0" || final.ConfirmedShares != "6000000" || final.OpenState != "CLOSED" || final.ReservedFeeAmount != "0" {
		t.Fatalf("terminal order accounting: %+v", final)
	}
	eventually(t, func() bool {
		mine()
		fills := callAPI[[]fillState](t, taker, "GET", "/v1/me/fills?orderHash="+failOrder.OrderHash, nil, http.StatusOK)
		return len(fills) == 1 && fills[0].Status == protocol.Failed && fills[0].FeeAmount == "0"
	})
	restored := callAPI[orderState](t, maker, "GET", "/v1/orders/"+restoreOrder.OrderHash, nil, http.StatusOK)
	if restored.PendingShares != "0" || restored.UnmatchedShares != "2000000" || restored.OpenState != "OPEN" {
		t.Fatalf("valid maker order did not recover: %+v", restored)
	}
	makerOrders := callAPI[[]orderState](t, maker, "GET", "/v1/me/orders?open=true&marketId="+marketID, nil, http.StatusOK)
	if len(makerOrders) != 1 || makerOrders[0] != restored {
		t.Fatalf("unexpected filtered order list: %+v", makerOrders)
	}
	pos := callAPI[[]accountPositions](t, alice, "GET", "/v1/me/positions", nil, http.StatusOK)
	if len(pos) != 2 || pos[0].ReservedCollateral != "0" || len(pos[0].Positions) == 0 {
		t.Fatalf("confirmed positions or reservations are missing: %+v", pos)
	}
	found := false
	for _, p := range pos[0].Positions {
		found = found || (p.MarketID == marketID && p.YesShares == "6000000")
	}
	if !found {
		t.Fatalf("minted YES shares were not visible: %+v", pos[0].Positions)
	}

	// Revocation must also stop an already-subscribed connection. A different
	// session for the same wallet can still place orders.
	bobNew := newTestClient(base)
	login(t, bobNew, manifest.ChainID, bobKey, nil)
	callAPI[any](t, bob, "DELETE", "/v1/auth/session", nil, http.StatusOK)
	callAPI[any](t, bob, "GET", "/v1/auth/session", nil, http.StatusUnauthorized)
	lowBid := signedPlace(t, bobKey, bobAddress, m, 2, false, 200_000, 1_000_000)
	callAPI[orderResult](t, bobNew, "POST", "/v1/orders", lowBid, http.StatusCreated)
	_ = other.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, _, err := other.ReadMessage(); !websocket.IsCloseError(err, websocket.ClosePolicyViolation) {
		t.Fatalf("revoked WS received data or was not closed: %v", err)
	}

	owner, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	smart := newTestClient(base)
	login(t, smart, manifest.ChainID, owner, nil)
	info := callAPI[walletView](t, smart, "GET", "/v1/me/wallet", nil, http.StatusOK)
	if info.Deployed || !info.SponsorshipAvailable || !validAddress(info.Account) {
		t.Fatalf("invalid counterfactual wallet: %+v", info)
	}
	deploy := callAPI[relayView](t, smart, "POST", "/v1/relay/deploy", nil, http.StatusAccepted)
	waitRelay := func(id string) {
		t.Helper()
		eventually(t, func() bool {
			mine()
			res := callAPI[relayView](t, smart, "GET", "/v1/relay/transactions/"+id, nil, http.StatusOK)
			if res.Status == store.RelayFailed {
				t.Fatalf("sponsored request failed: %+v", res)
			}
			return res.Status == store.RelayConfirmed
		})
	}
	waitRelay(deploy.RequestID)
	if again := callAPI[relayView](t, smart, "POST", "/v1/relay/deploy", nil, http.StatusOK); again.RequestID != deploy.RequestID {
		t.Fatalf("duplicate deploy changed request: %+v", again)
	}
	callAPI[any](t, alice, "GET", "/v1/relay/transactions/"+deploy.RequestID, nil, http.StatusNotFound)

	account := common.HexToAddress(info.Account)
	collateral := common.HexToAddress(m.TradeCollateral)
	if err := chain.MintUSD(admin, account, big.NewInt(5_000_000)); err != nil {
		t.Fatal(err)
	}
	abi, err := bindings.MockUSDMetaData.GetAbi()
	if err != nil {
		t.Fatal(err)
	}
	data, err := abi.Pack("approve", exchange, big.NewInt(5_000_000))
	if err != nil {
		t.Fatal(err)
	}
	nonce, deadline := big.NewInt(0), big.NewInt(closeAt)
	relayBody := func(target common.Address) map[string]string {
		t.Helper()
		sig, err := testchain.SignWalletCall(owner, big.NewInt(manifest.ChainID), account, target, data, nonce, deadline, relayer)
		if err != nil {
			t.Fatal(err)
		}
		return map[string]string{"account": account.Hex(), "target": target.Hex(), "data": hexutil.Encode(data),
			"nonce": nonce.String(), "deadline": deadline.String(), "relayer": relayer.Hex(), "signature": hexutil.Encode(sig)}
	}
	callAPI[any](t, smart, "POST", "/v1/relay/transactions", relayBody(bobAddress), http.StatusUnprocessableEntity)
	approval := relayBody(collateral)
	relay := callAPI[relayView](t, smart, "POST", "/v1/relay/transactions", approval, http.StatusAccepted)
	waitRelay(relay.RequestID)
	if again := callAPI[relayView](t, smart, "POST", "/v1/relay/transactions", approval, http.StatusOK); again.RequestID != relay.RequestID {
		t.Fatalf("duplicate WalletCall changed request: %+v", again)
	}
	smartBid := signedPlace(t, owner, account, m, 3, true, 300_000, 1_000_000)
	callAPI[orderResult](t, smart, "POST", "/v1/orders", smartBid, http.StatusCreated)
	callAPI[any](t, alice, "POST", "/v1/orders", smartBid, http.StatusForbidden)
	t.Log("confirmed CLOB MINT, WS, failed settlement recovery, and sponsored ERC-1271 order")

	t.Run("BinarySplitMergeTradeUMAAndRedeem", func(t *testing.T) {
		exerciseBinaryLifecycle(t, chain, db, depth, public, admin, feeReceiver,
			lifecycleTrader{alice, aliceKey, aliceAddress}, lifecycleTrader{bobNew, bobKey, bobAddress})
	})
}
