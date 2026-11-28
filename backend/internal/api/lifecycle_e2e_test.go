package api

import (
	"crypto/ecdsa"
	"math/big"
	"net/http"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"predictmarket/internal/bindings"
	"predictmarket/internal/protocol"
	"predictmarket/internal/store"
	"predictmarket/internal/testchain"
)

type lifecycleTrader struct {
	client  *apiTestClient
	key     *ecdsa.PrivateKey
	address common.Address
}

func exerciseBinaryLifecycle(t *testing.T, chain *testchain.Harness, db *store.DB, depth int64, public *apiTestClient,
	admin *ecdsa.PrivateKey, feeReceiver common.Address, alice, bob lifecycleTrader,
) {
	t.Helper()
	ctx := t.Context()
	profile := chain.Manifest.Profiles["BINARY"]
	ctfAddress := common.HexToAddress(profile.CTF)
	collateral := common.HexToAddress(profile.TradeCollateral)
	exchange := common.HexToAddress(profile.Exchange)
	ctf, err := bindings.NewConditionalTokens(ctfAddress, chain.Client)
	if err != nil {
		t.Fatal(err)
	}
	head, err := chain.Client.HeaderByNumber(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	closeAt := max(time.Now().Unix(), int64(head.Time)) + 300
	created, err := chain.CreateBinaryMarket(admin, uint64(time.Now().UnixNano()), uint64(closeAt), 500, feeReceiver)
	if err != nil {
		t.Fatal(err)
	}
	partition := []*big.Int{big.NewInt(1), big.NewInt(2)}
	mined := func(tx *types.Transaction, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := chain.WaitMined(ctx, tx); err != nil {
			t.Fatal(err)
		}
	}
	opts := func(key *ecdsa.PrivateKey) *bind.TransactOpts {
		t.Helper()
		tx, err := chain.Transactor(key)
		if err != nil {
			t.Fatal(err)
		}
		tx.Context = ctx
		return tx
	}
	balance := func(account common.Address) *big.Int {
		t.Helper()
		cash, err := chain.USDBalance(account)
		if err != nil {
			t.Fatal(err)
		}
		return cash
	}
	checkCash := func(account common.Address, before *big.Int, want int64) {
		t.Helper()
		if diff := new(big.Int).Sub(balance(account), before); diff.Cmp(big.NewInt(want)) != 0 {
			t.Fatalf("cash change for %s: got %s, want %d", account, diff, want)
		}
	}
	waitIndexed := func() {
		t.Helper()
		height, err := chain.Client.BlockNumber(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err := chain.MineEmptyBlocks(ctx, int(depth)+1); err != nil {
			t.Fatal(err)
		}
		eventually(t, func() bool {
			tip, err := store.ConfirmedTip(ctx, db.Pool, chain.Manifest.ChainID, depth)
			return err == nil && tip >= int64(height)
		})
	}
	marketID := "m-" + created.ConditionID.Hex()[2:]
	marketPath := "/v1/markets/" + marketID
	checkPositions := func(who lifecycleTrader, yes, no string, redeemable bool) {
		t.Helper()
		accounts := callAPI[[]accountPositions](t, who.client, "GET", "/v1/me/positions", nil, http.StatusOK)
		for _, acct := range accounts {
			if common.HexToAddress(acct.Account) != who.address {
				continue
			}
			for _, p := range acct.Positions {
				if p.MarketID != marketID {
					continue
				}
				if p.YesShares != yes || p.NoShares != no || p.Redeemable != redeemable {
					t.Fatalf("wrong confirmed position: %+v; want YES=%s NO=%s redeemable=%t", p, yes, no, redeemable)
				}
				return
			}
			if yes == "0" && no == "0" && !redeemable {
				return
			}
		}
		t.Fatalf("missing confirmed position for %s: %s/%s", who.address, yes, no)
	}

	aliceCash, bobCash, ctfCash, initialFees := balance(alice.address), balance(bob.address), balance(ctfAddress), balance(feeReceiver)
	for _, entry := range []struct {
		trader lifecycleTrader
		split  int64
	}{{alice, 5_000_000}, {bob, 3_000_000}} {
		if err := chain.ApproveCollateral(entry.trader.key, ctfAddress, big.NewInt(entry.split)); err != nil {
			t.Fatal(err)
		}
		if err := chain.SplitPosition(entry.trader.key, created.ConditionID, big.NewInt(entry.split)); err != nil {
			t.Fatal(err)
		}
		if err := chain.ApprovePositions(entry.trader.key, exchange); err != nil {
			t.Fatal(err)
		}
	}
	waitIndexed()
	m := callAPI[market](t, public, "GET", marketPath, nil, http.StatusOK)
	checkPositions(alice, "5000000", "5000000", false)
	checkPositions(bob, "3000000", "3000000", false)
	checkCash(alice.address, aliceCash, -5_000_000)
	checkCash(bob.address, bobCash, -3_000_000)
	mined(ctf.MergePositions(opts(alice.key), collateral, [32]byte{}, created.ConditionID, partition, big.NewInt(1_000_000)))
	waitIndexed()
	checkPositions(alice, "4000000", "4000000", false)
	checkCash(alice.address, aliceCash, -4_000_000)
	t.Logf("created %s; split 5 + 3 MockUSD; manually merged 1 YES/NO pair", marketID)

	trade := func(makerReq, takerReq protocol.PlaceOrder, kind, shares, fee string, tick uint8) {
		t.Helper()
		resting := callAPI[orderResult](t, alice.client, "POST", "/v1/orders", makerReq, http.StatusCreated)
		if resting.QueuedShares != shares {
			t.Fatalf("%s maker did not rest: %+v", kind, resting)
		}
		matched := callAPI[orderResult](t, bob.client, "POST", "/v1/orders", takerReq, http.StatusCreated)
		if matched.MatchedShares != shares {
			t.Fatalf("%s taker did not cross: %+v", kind, matched)
		}
		var fill fillState
		eventually(t, func() bool {
			if err := chain.MineEmptyBlocks(ctx, 1); err != nil {
				t.Fatal(err)
			}
			fills := callAPI[[]fillState](t, bob.client, "GET", "/v1/me/fills?orderHash="+matched.OrderHash, nil, http.StatusOK)
			if len(fills) != 1 {
				t.Fatalf("missing %s fill: %+v", kind, fills)
			}
			fill = fills[0]
			if fill.Status == protocol.Failed {
				t.Fatalf("%s failed: %+v", kind, fill)
			}
			return fill.Status == protocol.Confirmed
		})
		if fill.MatchKind != kind || fill.Shares != shares || fill.FeeAmount != fee || fill.YesPriceTick != tick || !validHash(fill.TxHash) {
			t.Fatalf("incorrect %s confirmed fill: %+v", kind, fill)
		}
		t.Logf("CLOB %s confirmed in %s; shares=%s, fee=%s minor units", kind, fill.TxHash, shares, fee)
	}
	trade(
		signedPlaceSide(t, alice.key, alice.address, m, 1, protocol.Sell, true, 600_000, 1_000_000),
		signedPlace(t, bob.key, bob.address, m, 1, true, 650_000, 1_000_000),
		"COMPLEMENTARY", "1000000", "12000", 60,
	)
	trade(
		signedPlaceSide(t, alice.key, alice.address, m, 2, protocol.Sell, true, 1_240_000, 2_000_000),
		signedPlaceSide(t, bob.key, bob.address, m, 2, protocol.Sell, false, 700_000, 2_000_000),
		"MERGE", "2000000", "23560", 62,
	)
	checkPositions(alice, "1000000", "4000000", false)
	checkPositions(bob, "4000000", "1000000", false)
	checkCash(ctfAddress, ctfCash, 5_000_000)

	adapterAddress := common.HexToAddress(profile.UmaCtfAdapter)
	oracleAddress := common.HexToAddress(chain.Manifest.Uma.OptimisticOracle)
	adapter, err := bindings.NewMarketUmaCtfAdapter(adapterAddress, chain.Client)
	if err != nil {
		t.Fatal(err)
	}
	oracle, err := bindings.NewOptimisticOracleV2(oracleAddress, chain.Client)
	if err != nil {
		t.Fatal(err)
	}
	call := &bind.CallOpts{Context: ctx}
	question, err := adapter.GetQuestion(call, created.QuestionID)
	if err != nil {
		t.Fatal(err)
	}
	identifier, err := adapter.YESORNOIDENTIFIER(call)
	if err != nil {
		t.Fatal(err)
	}
	request, err := oracle.GetRequest(call, adapterAddress, identifier, question.RequestTimestamp, question.AncillaryData)
	if err != nil {
		t.Fatal(err)
	}
	proposer, proposerAddress, err := testchain.AnvilKey(7)
	if err != nil {
		t.Fatal(err)
	}
	bond := new(big.Int).Add(request.RequestSettings.Bond, request.FinalFee)
	if err := chain.MintUSD(admin, proposerAddress, bond); err != nil {
		t.Fatal(err)
	}
	if err := chain.ApproveCollateral(proposer, oracleAddress, bond); err != nil {
		t.Fatal(err)
	}
	price := big.NewInt(1_000_000_000_000_000_000)
	if _, err := oracle.ProposePrice(opts(proposer), adapterAddress, identifier, question.RequestTimestamp, question.AncillaryData, price); err == nil {
		t.Fatal("UMA proposal unexpectedly accepted before close")
	}
	advance := func(target uint64) {
		t.Helper()
		if err := chain.AnvilRPC(ctx, "evm_setNextBlockTimestamp", target); err != nil {
			t.Fatal(err)
		}
		if err := chain.MineEmptyBlocks(ctx, 1); err != nil {
			t.Fatal(err)
		}
		waitIndexed()
	}
	phase := func(want string) market {
		t.Helper()
		m := callAPI[market](t, public, "GET", marketPath, nil, http.StatusOK)
		if m.Resolution.Phase != want {
			t.Fatalf("confirmed resolution = %+v, want %s", m.Resolution, want)
		}
		return m
	}
	advance(uint64(closeAt + 1))
	phase("AWAITING_PROPOSAL")
	mined(oracle.ProposePrice(opts(proposer), adapterAddress, identifier, question.RequestTimestamp, question.AncillaryData, price))
	waitIndexed()
	proposed := phase("PROPOSED")
	if proposed.Resolution.ProposedOutcome != "YES" || proposed.Resolution.LivenessEndsAt == nil {
		t.Fatalf("incomplete confirmed proposal: %+v", proposed.Resolution)
	}
	advance(uint64(proposed.Resolution.LivenessEndsAt.Unix() + 1))
	mined(adapter.Resolve(opts(proposer), created.QuestionID))
	waitIndexed()
	resolved := phase("RESOLVED")
	if resolved.Resolution.WinningOutcome != "YES" || resolved.Resolution.YesPayout != "1" || resolved.Resolution.NoPayout != "0" {
		t.Fatalf("incorrect confirmed payout: %+v", resolved.Resolution)
	}
	checkPositions(alice, "1000000", "4000000", true)
	checkPositions(bob, "4000000", "1000000", true)
	t.Log("UMA rejected early proposal; confirmed YES proposal and liveness; published 1/0 payout")

	mined(ctf.RedeemPositions(opts(alice.key), collateral, [32]byte{}, created.ConditionID, partition))
	mined(ctf.RedeemPositions(opts(bob.key), collateral, [32]byte{}, created.ConditionID, partition))
	waitIndexed()
	checkPositions(alice, "0", "0", false)
	checkPositions(bob, "0", "0", false)
	checkCash(alice.address, aliceCash, -1_160_000)
	checkCash(bob.address, bobCash, 1_124_440)
	checkCash(feeReceiver, initialFees, 35_560)
	checkCash(ctfAddress, ctfCash, 0)
	t.Log("redeemed 1 + 4 MockUSD, burned positions, and reconciled cash and 0.035560 MockUSD fees")
}
