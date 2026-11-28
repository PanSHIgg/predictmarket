package matcher

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"testing"

	"predictmarket/internal/protocol"
)

const testCondition = "cond-test"

func units(n int64) int64 { return n * SizeStep }

type testHarness struct {
	t   *testing.T
	e   *Engine
	seq uint64
	at  int64
}

func newTestHarness(t *testing.T, conditions ...string) *testHarness {
	t.Helper()
	if len(conditions) == 0 {
		conditions = []string{testCondition}
	}
	return &testHarness{t: t, e: NewEngine(conditions...), at: 1_000}
}

func (h *testHarness) apply(cmd Command) Output {
	h.t.Helper()
	out, err := h.e.Apply(cmd)
	if err != nil {
		h.t.Fatalf("Apply(%d %s) error: %v", cmd.Seq, cmd.Kind, err)
	}
	if out.Seq != cmd.Seq {
		h.t.Fatalf("output seq %d, want %d", out.Seq, cmd.Seq)
	}
	return out
}

func (h *testHarness) nextCommand(conditionID string, kind protocol.CommandKind) Command {
	h.seq++
	return Command{
		Seq:         h.seq,
		AtUnix:      h.at,
		ConditionID: conditionID,
		Kind:        kind,
	}
}

func (h *testHarness) place(conditionID string, p *PlaceOrder) Output {
	h.t.Helper()
	cmd := h.nextCommand(conditionID, protocol.PlaceCommand)
	cmd.Place = p
	return h.apply(cmd)
}

func (h *testHarness) cancel(conditionID, orderHash string) Output {
	h.t.Helper()
	cmd := h.nextCommand(conditionID, protocol.CancelCommand)
	cmd.OrderHash = orderHash
	return h.apply(cmd)
}

func (h *testHarness) expire(conditionID string) Output {
	h.t.Helper()
	return h.apply(h.nextCommand(conditionID, protocol.ExpireCommand))
}

func (h *testHarness) settle(conditionID, batchID string, status protocol.SettlementStatus, restores []Restore) Output {
	h.t.Helper()
	cmd := h.nextCommand(conditionID, protocol.SettlementCommand)
	cmd.Settlement = &SettlementResultInput{BatchID: batchID, Status: status, Restores: restores}
	return h.apply(cmd)
}

func (h *testHarness) advance(seconds int64) {
	h.at += seconds
}

func makePlace(hash, maker string, token TokenSide, side protocol.Side, tick uint8, shareUnits int64, deadline int64, tif TIF) *PlaceOrder {
	if maker == "" {
		maker = "maker-" + hash
	}
	tokenID := "101"
	if token == NO {
		tokenID = "102"
	}
	shares := units(shareUnits)
	// Keep the signed payload consistent with the contract's limit-tick
	// derivation: quotePerTick = shares/100 and quote/quotePerTick == tick.
	// shares is always SizeStep-aligned, so shares/100 is an integer.
	quote := (shares / PriceScale) * int64(tick)
	makerAmount := int64(0)
	takerAmount := int64(0)
	if side == protocol.Buy {
		makerAmount = quote
		takerAmount = shares
	} else {
		makerAmount = shares
		takerAmount = quote
	}
	return &PlaceOrder{
		OrderHash:    hash,
		Maker:        maker,
		Token:        token,
		Side:         side,
		Tick:         tick,
		Shares:       shares,
		DeadlineUnix: deadline,
		TimeInForce:  tif,
		Signed: protocol.SignedOrder{
			OrderHash: hash,
			Order: protocol.Order{
				Salt:          hash,
				Maker:         maker,
				TokenID:       tokenID,
				Side:          side,
				MakerAmount:   strconv.FormatInt(makerAmount, 10),
				TakerAmount:   strconv.FormatInt(takerAmount, 10),
				Deadline:      strconv.FormatInt(deadline, 10),
				MaxFeeRateBps: 0,
			},
			Signature: "sig-" + hash,
		},
	}
}

func (h *testHarness) order(hash string, token TokenSide, side protocol.Side, tick uint8, shareUnits int64, tif TIF) *PlaceOrder {
	return makePlace(hash, "", token, side, tick, shareUnits, h.at+10_000, tif)
}

func requireAccepted(t *testing.T, out Output) {
	t.Helper()
	if out.Rejected != "" {
		t.Fatalf("command rejected with %q", out.Rejected)
	}
}

func requireRejected(t *testing.T, out Output, reason string) {
	t.Helper()
	if out.Rejected != reason {
		t.Fatalf("rejection %q, want %q", out.Rejected, reason)
	}
}

func updateFor(t *testing.T, out Output, hash string) OrderUpdate {
	t.Helper()
	for _, update := range out.OrderUpdates {
		if update.OrderHash == hash {
			return update
		}
	}
	t.Fatalf("missing order update for %s; updates=%v", hash, out.OrderUpdates)
	return OrderUpdate{}
}

func hasUpdate(out Output, hash string) bool {
	for _, update := range out.OrderUpdates {
		if update.OrderHash == hash {
			return true
		}
	}
	return false
}

func requireDeltaLevel(t *testing.T, out Output, side BookSide, tick uint8, shares int64) {
	t.Helper()
	if out.Delta == nil {
		t.Fatalf("missing book delta; want %s/%d=%d", side, tick, shares)
	}
	for _, change := range out.Delta.Changes {
		if change.Side == side.String() && change.Tick == tick {
			if change.Shares != strconv.FormatInt(shares, 10) {
				t.Fatalf("delta %s/%d shares %s, want %d", side, tick, change.Shares, shares)
			}
			return
		}
	}
	t.Fatalf("missing delta level %s/%d in %+v", side, tick, out.Delta.Changes)
}

func requireFill(t *testing.T, intent *protocol.SettlementIntent, index int, makerHash string, shares int64, yesTick uint8, kind protocol.MatchKind) {
	t.Helper()
	if intent == nil {
		t.Fatalf("missing settlement intent")
	}
	if len(intent.Fills) <= index {
		t.Fatalf("intent has %d fills, want index %d", len(intent.Fills), index)
	}
	fill := intent.Fills[index]
	if fill.Maker.OrderHash != makerHash {
		t.Fatalf("fill %d maker %q, want %q", index, fill.Maker.OrderHash, makerHash)
	}
	if fill.Shares != strconv.FormatInt(shares, 10) {
		t.Fatalf("fill %d shares %q, want %d", index, fill.Shares, shares)
	}
	if fill.YesPriceTick != yesTick {
		t.Fatalf("fill %d yes tick %d, want %d", index, fill.YesPriceTick, yesTick)
	}
	if fill.Kind != kind {
		t.Fatalf("fill %d kind %d, want %d", index, fill.Kind, kind)
	}
}

func fullRestores(e *Engine, batchID string) []Restore {
	batch := e.batches[batchID]
	if batch == nil {
		return nil
	}
	restores := make([]Restore, 0, len(batch.pending))
	for _, hash := range sortedBatchHashes(batch) {
		restores = append(restores, Restore{OrderHash: hash, Shares: batch.pending[hash]})
	}
	return restores
}

func TestSaturatingAddBounds(t *testing.T) {
	cases := []struct {
		name string
		a    int64
		b    int64
		want int64
	}{
		{name: "ordinary addition remains exact", a: 40, b: 2, want: 42},
		{name: "positive overflow clamps high", a: math.MaxInt64 - 1, b: 2, want: math.MaxInt64},
		{name: "positive boundary remains exact", a: math.MaxInt64 - 1, b: 1, want: math.MaxInt64},
		{name: "negative overflow clamps low", a: math.MinInt64 + 1, b: -2, want: math.MinInt64},
		{name: "negative boundary remains exact", a: math.MinInt64 + 1, b: -1, want: math.MinInt64},
		{name: "opposite signs use normal arithmetic", a: math.MaxInt64, b: -1, want: math.MaxInt64 - 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := saturatingAdd(tc.a, tc.b); got != tc.want {
				t.Fatalf("saturatingAdd(%d,%d)=%d, want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestNormalizationMatrix(t *testing.T) {
	cases := []struct {
		name     string
		token    TokenSide
		side     protocol.Side
		tick     uint8
		wantSide BookSide
		wantTick uint8
	}{
		{name: "buy YES stays bid", token: YES, side: protocol.Buy, tick: 33, wantSide: BID, wantTick: 33},
		{name: "sell YES stays ask", token: YES, side: protocol.Sell, tick: 33, wantSide: ASK, wantTick: 33},
		{name: "buy NO becomes complemented ask", token: NO, side: protocol.Buy, tick: 33, wantSide: ASK, wantTick: 67},
		{name: "sell NO becomes complemented bid", token: NO, side: protocol.Sell, tick: 33, wantSide: BID, wantTick: 67},
		{name: "buy NO low boundary", token: NO, side: protocol.Buy, tick: 1, wantSide: ASK, wantTick: 99},
		{name: "sell NO high boundary", token: NO, side: protocol.Sell, tick: 99, wantSide: BID, wantTick: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newTestHarness(t)
			hash := "n-" + tc.name
			out := h.place(testCondition, h.order(hash, tc.token, tc.side, tc.tick, 2, GTC))
			requireAccepted(t, out)
			if out.Delta == nil || len(out.Delta.Changes) != 1 {
				t.Fatalf("normalization should produce exactly one YES-book level, delta=%+v", out.Delta)
			}
			requireDeltaLevel(t, out, tc.wantSide, tc.wantTick, units(2))
			order := h.e.orders[hash]
			if order.normSide != tc.wantSide || order.normTick != tc.wantTick {
				t.Fatalf("normalized to %s/%d, want %s/%d", order.normSide, order.normTick, tc.wantSide, tc.wantTick)
			}
		})
	}
}

func TestSamePriceFIFO(t *testing.T) {
	h := newTestHarness(t)
	for _, hash := range []string{"m1", "m2", "m3"} {
		requireAccepted(t, h.place(testCondition, h.order(hash, YES, protocol.Sell, 50, 10, GTC)))
	}

	out := h.place(testCondition, h.order("t1", YES, protocol.Buy, 60, 15, GTC))
	requireAccepted(t, out)
	if len(out.Intents) == 0 || len(out.Intents[0].Fills) != 2 {
		t.Fatalf("fill count %+v, want 2", out.Intents[0])
	}
	requireFill(t, out.Intents[0], 0, "m1", units(10), 50, protocol.Complementary)
	requireFill(t, out.Intents[0], 1, "m2", units(5), 50, protocol.Complementary)

	m1 := updateFor(t, out, "m1")
	if m1.UnmatchedShares != 0 || m1.PendingShares != units(10) || !m1.Frozen || !m1.InBook {
		t.Fatalf("m1 placeholder/accounting mismatch: %+v", m1)
	}
	m2 := updateFor(t, out, "m2")
	if m2.UnmatchedShares != units(5) || m2.PendingShares != units(5) || !m2.Frozen {
		t.Fatalf("m2 partial accounting mismatch: %+v", m2)
	}

	confirm := h.settle(testCondition, out.Intents[0].BatchID, protocol.Confirmed, nil)
	requireAccepted(t, confirm)
	if confirm.Delta != nil {
		t.Fatalf("confirmation changed only pending/confirmed custody and must not move depth: %+v", confirm.Delta)
	}
	out2 := h.place(testCondition, h.order("t2", YES, protocol.Buy, 60, 10, GTC))
	requireAccepted(t, out2)
	requireFill(t, out2.Intents[0], 0, "m2", units(5), 50, protocol.Complementary)
	requireFill(t, out2.Intents[0], 1, "m3", units(5), 50, protocol.Complementary)
}

func TestPricePriority(t *testing.T) {
	h := newTestHarness(t)
	requireAccepted(t, h.place(testCondition, h.order("late-worse", YES, protocol.Sell, 55, 5, GTC)))
	requireAccepted(t, h.place(testCondition, h.order("early-better", YES, protocol.Sell, 50, 5, GTC)))
	out := h.place(testCondition, h.order("taker", YES, protocol.Buy, 60, 3, GTC))
	requireAccepted(t, out)
	if len(out.Intents[0].Fills) != 1 {
		t.Fatalf("fill count %d, want 1", len(out.Intents[0].Fills))
	}
	requireFill(t, out.Intents[0], 0, "early-better", units(3), 50, protocol.Complementary)
}

func TestPartialFillWalksPriceLevels(t *testing.T) {
	h := newTestHarness(t)
	requireAccepted(t, h.place(testCondition, h.order("ask50", YES, protocol.Sell, 50, 4, GTC)))
	requireAccepted(t, h.place(testCondition, h.order("ask52", YES, protocol.Sell, 52, 6, GTC)))
	out := h.place(testCondition, h.order("taker", YES, protocol.Buy, 55, 7, GTC))
	requireAccepted(t, out)
	if len(out.Intents[0].Fills) != 2 {
		t.Fatalf("fill count %d, want 2", len(out.Intents[0].Fills))
	}
	requireFill(t, out.Intents[0], 0, "ask50", units(4), 50, protocol.Complementary)
	requireFill(t, out.Intents[0], 1, "ask52", units(3), 52, protocol.Complementary)
}

func TestMatchKindsAndBoundaries(t *testing.T) {
	cases := []struct {
		name       string
		makerToken TokenSide
		makerSide  protocol.Side
		makerTick  uint8
		takerToken TokenSide
		takerSide  protocol.Side
		takerTick  uint8
		wantMatch  bool
		wantKind   protocol.MatchKind
	}{
		{name: "complementary typical cross", makerToken: YES, makerSide: protocol.Sell, makerTick: 50, takerToken: YES, takerSide: protocol.Buy, takerTick: 51, wantMatch: true, wantKind: protocol.Complementary},
		{name: "complementary equality", makerToken: YES, makerSide: protocol.Sell, makerTick: 50, takerToken: YES, takerSide: protocol.Buy, takerTick: 50, wantMatch: true, wantKind: protocol.Complementary},
		{name: "complementary misses by one tick", makerToken: YES, makerSide: protocol.Sell, makerTick: 51, takerToken: YES, takerSide: protocol.Buy, takerTick: 50, wantMatch: false, wantKind: protocol.Complementary},
		{name: "mint typical", makerToken: YES, makerSide: protocol.Buy, makerTick: 60, takerToken: NO, takerSide: protocol.Buy, takerTick: 45, wantMatch: true, wantKind: protocol.Mint},
		{name: "mint sum exactly one hundred", makerToken: YES, makerSide: protocol.Buy, makerTick: 60, takerToken: NO, takerSide: protocol.Buy, takerTick: 40, wantMatch: true, wantKind: protocol.Mint},
		{name: "mint misses boundary by one tick", makerToken: YES, makerSide: protocol.Buy, makerTick: 60, takerToken: NO, takerSide: protocol.Buy, takerTick: 39, wantMatch: false, wantKind: protocol.Mint},
		{name: "mint with NO maker uses complemented maker tick", makerToken: NO, makerSide: protocol.Buy, makerTick: 40, takerToken: YES, takerSide: protocol.Buy, takerTick: 60, wantMatch: true, wantKind: protocol.Mint},
		{name: "merge typical", makerToken: YES, makerSide: protocol.Sell, makerTick: 50, takerToken: NO, takerSide: protocol.Sell, takerTick: 45, wantMatch: true, wantKind: protocol.Merge},
		{name: "merge with NO maker uses complemented maker tick", makerToken: NO, makerSide: protocol.Sell, makerTick: 60, takerToken: YES, takerSide: protocol.Sell, takerTick: 40, wantMatch: true, wantKind: protocol.Merge},
		{name: "merge sum exactly one hundred", makerToken: YES, makerSide: protocol.Sell, makerTick: 40, takerToken: NO, takerSide: protocol.Sell, takerTick: 60, wantMatch: true, wantKind: protocol.Merge},
		{name: "merge misses boundary by one tick", makerToken: YES, makerSide: protocol.Sell, makerTick: 40, takerToken: NO, takerSide: protocol.Sell, takerTick: 61, wantMatch: false, wantKind: protocol.Merge},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newTestHarness(t)
			requireAccepted(t, h.place(testCondition, h.order("maker", tc.makerToken, tc.makerSide, tc.makerTick, 5, GTC)))
			out := h.place(testCondition, h.order("taker", tc.takerToken, tc.takerSide, tc.takerTick, 2, GTC))
			requireAccepted(t, out)
			if !tc.wantMatch {
				if len(out.Intents) != 0 {
					t.Fatalf("unexpected intent: %+v", out.Intents[0])
				}
				return
			}
			if len(out.Intents) == 0 || len(out.Intents[0].Fills) != 1 {
				t.Fatalf("intent fill mismatch: %+v", out.Intents[0])
			}
			maker := h.e.orders["maker"]
			requireFill(t, out.Intents[0], 0, "maker", units(2), maker.normTick, tc.wantKind)
		})
	}
}

func TestTakerGetsMakerPriceImprovement(t *testing.T) {
	h := newTestHarness(t)
	requireAccepted(t, h.place(testCondition, h.order("maker", YES, protocol.Sell, 55, 5, GTC)))
	out := h.place(testCondition, h.order("taker", YES, protocol.Buy, 70, 2, GTC))
	requireAccepted(t, out)
	requireFill(t, out.Intents[0], 0, "maker", units(2), 55, protocol.Complementary)
}

func TestDuplicatesAndIdempotentRepeats(t *testing.T) {
	t.Run("duplicate place is rejected", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("dup", YES, protocol.Sell, 50, 5, GTC)))
		out := h.place(testCondition, h.order("dup", YES, protocol.Sell, 50, 5, GTC))
		requireRejected(t, out, RejectDuplicate)
		if out.Delta != nil || len(out.OrderUpdates) != 0 {
			t.Fatalf("duplicate should be a no-op, got %+v", out)
		}
	})

	t.Run("repeat cancel is idempotent", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("c", YES, protocol.Sell, 50, 5, GTC)))
		first := h.cancel(testCondition, "c")
		requireAccepted(t, first)
		if update := updateFor(t, first, "c"); !update.Closed || !update.Canceled {
			t.Fatalf("first cancel did not close: %+v", update)
		}
		second := h.cancel(testCondition, "c")
		requireAccepted(t, second)
		if second.Delta != nil || len(second.OrderUpdates) != 1 || !second.OrderUpdates[0].Closed {
			t.Fatalf("repeat cancel should be a no-op status echo: %+v", second)
		}
	})

	t.Run("repeat batch finality is unknown batch", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("m", YES, protocol.Sell, 50, 5, GTC)))
		matched := h.place(testCondition, h.order("t", YES, protocol.Buy, 60, 2, GTC))
		batchID := matched.Intents[0].BatchID
		requireAccepted(t, h.settle(testCondition, batchID, protocol.Confirmed, nil))
		repeated := h.settle(testCondition, batchID, protocol.Confirmed, nil)
		requireRejected(t, repeated, RejectUnknownBatch)
	})
}

func TestBatchFreezing(t *testing.T) {
	t.Run("new taker skips frozen better price and takes worse price", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("good", YES, protocol.Sell, 50, 5, GTC)))
		first := h.place(testCondition, h.order("t1", YES, protocol.Buy, 60, 2, GTC))
		requireAccepted(t, first)
		requireAccepted(t, h.place(testCondition, h.order("worse", YES, protocol.Sell, 55, 2, GTC)))
		second := h.place(testCondition, h.order("t2", YES, protocol.Buy, 60, 2, GTC))
		requireAccepted(t, second)
		if len(second.Intents[0].Fills) != 1 {
			t.Fatalf("fill count %d, want 1", len(second.Intents[0].Fills))
		}
		requireFill(t, second.Intents[0], 0, "worse", units(2), 55, protocol.Complementary)
	})

	t.Run("frozen-only liquidity does not match", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("m", YES, protocol.Sell, 50, 5, GTC)))
		requireAccepted(t, h.place(testCondition, h.order("t1", YES, protocol.Buy, 60, 2, GTC)))
		out := h.place(testCondition, h.order("t2", YES, protocol.Buy, 60, 2, GTC))
		requireAccepted(t, out)
		if len(out.Intents) != 0 {
			t.Fatalf("frozen liquidity unexpectedly matched: %+v", out.Intents[0])
		}
		if update := updateFor(t, out, "t2"); update.UnmatchedShares != units(2) || !update.InBook {
			t.Fatalf("unmatched taker should rest: %+v", update)
		}
	})

	t.Run("confirmation unfreezes residual maker liquidity", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("m", YES, protocol.Sell, 50, 5, GTC)))
		first := h.place(testCondition, h.order("t1", YES, protocol.Buy, 60, 2, GTC))
		// Keep this probe of plain unfreezing below the ask tick. A 60-tick bid
		// would intentionally cross the frozen ask and now belongs to the separate
		// uncross tests rather than to this regression scenario.
		requireAccepted(t, h.place(testCondition, h.order("resting-buy", YES, protocol.Buy, 45, 1, GTC)))
		requireAccepted(t, h.settle(testCondition, first.Intents[0].BatchID, protocol.Confirmed, nil))
		out := h.place(testCondition, h.order("t3", YES, protocol.Buy, 60, 2, GTC))
		requireAccepted(t, out)
		requireFill(t, out.Intents[0], 0, "m", units(2), 50, protocol.Complementary)
	})

	t.Run("cancel removes frozen unmatched residual but not pending", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("m", YES, protocol.Sell, 50, 10, GTC)))
		first := h.place(testCondition, h.order("t", YES, protocol.Buy, 60, 4, GTC))
		cancel := h.cancel(testCondition, "m")
		requireAccepted(t, cancel)
		requireDeltaLevel(t, cancel, ASK, 50, 0)
		update := updateFor(t, cancel, "m")
		if update.UnmatchedShares != 0 || update.PendingShares != units(4) || update.ClosedUnfilledShares != units(6) || !update.Frozen || !update.InBook || update.Closed {
			t.Fatalf("frozen cancel accounting mismatch: %+v", update)
		}
		confirmed := h.settle(testCondition, first.Intents[0].BatchID, protocol.Confirmed, nil)
		requireAccepted(t, confirmed)
		final := updateFor(t, confirmed, "m")
		if final.ConfirmedShares != units(4) || !final.Closed || final.InBook {
			t.Fatalf("post-confirm terminal state mismatch: %+v", final)
		}
	})
}

func TestUncrossConfirmationTakerRoles(t *testing.T) {
	t.Run("later accepted bid aggresses at the maker ask price", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("uncross-ask", YES, protocol.Sell, 50, 10, GTC)))
		first := h.place(testCondition, h.order("uncross-first-buy", YES, protocol.Buy, 60, 1, GTC))
		requireAccepted(t, first)
		requireAccepted(t, h.place(testCondition, h.order("uncross-bid", YES, protocol.Buy, 60, 5, GTC)))

		confirmed := h.settle(testCondition, first.Intents[0].BatchID, protocol.Confirmed, nil)
		requireAccepted(t, confirmed)
		if len(confirmed.Intents) != 1 {
			t.Fatalf("uncross intent count %d, want 1: %+v", len(confirmed.Intents), confirmed.Intents)
		}
		uncross := confirmed.Intents[0]
		if uncross.BatchID != "batch-4" {
			t.Fatalf("uncross batch id %q, want batch-4", uncross.BatchID)
		}
		if uncross.Taker.OrderHash != "uncross-bid" {
			t.Fatalf("uncross taker %q, want later accepted bid", uncross.Taker.OrderHash)
		}
		requireFill(t, uncross, 0, "uncross-ask", units(5), 50, protocol.Complementary)
	})

	t.Run("later accepted ask aggresses at the maker bid price", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("uncross-bid", YES, protocol.Buy, 60, 10, GTC)))
		first := h.place(testCondition, h.order("uncross-first-sell", YES, protocol.Sell, 55, 1, GTC))
		requireAccepted(t, first)
		requireAccepted(t, h.place(testCondition, h.order("uncross-ask", YES, protocol.Sell, 55, 5, GTC)))

		confirmed := h.settle(testCondition, first.Intents[0].BatchID, protocol.Confirmed, nil)
		requireAccepted(t, confirmed)
		if len(confirmed.Intents) != 1 {
			t.Fatalf("uncross intent count %d, want 1: %+v", len(confirmed.Intents), confirmed.Intents)
		}
		uncross := confirmed.Intents[0]
		if uncross.BatchID != "batch-4" {
			t.Fatalf("uncross batch id %q, want batch-4", uncross.BatchID)
		}
		if uncross.Taker.OrderHash != "uncross-ask" {
			t.Fatalf("uncross taker %q, want later accepted ask", uncross.Taker.OrderHash)
		}
		requireFill(t, uncross, 0, "uncross-bid", units(5), 60, protocol.Complementary)
	})
}

func TestUncrossAfterFailedFullRestore(t *testing.T) {
	h := newTestHarness(t)
	requireAccepted(t, h.place(testCondition, h.order("restore-ask", YES, protocol.Sell, 50, 5, GTC)))
	matched := h.place(testCondition, h.order("restore-bid", YES, protocol.Buy, 60, 5, GTC))
	requireAccepted(t, matched)
	batchID := matched.Intents[0].BatchID

	failed := h.settle(testCondition, batchID, protocol.Failed, fullRestores(h.e, batchID))
	requireAccepted(t, failed)
	if len(failed.Intents) != 1 {
		t.Fatalf("full restore uncross intent count %d, want 1: %+v", len(failed.Intents), failed.Intents)
	}
	uncross := failed.Intents[0]
	if uncross.BatchID != "batch-3" {
		t.Fatalf("uncross batch id %q, want batch-3", uncross.BatchID)
	}
	if uncross.Taker.OrderHash != "restore-bid" {
		t.Fatalf("uncross taker %q, want original taker restore-bid", uncross.Taker.OrderHash)
	}
	requireFill(t, uncross, 0, "restore-ask", units(5), 50, protocol.Complementary)
	for _, hash := range []string{"restore-ask", "restore-bid"} {
		update := updateFor(t, failed, hash)
		if update.UnmatchedShares != 0 || update.PendingShares != units(5) || !update.Frozen || !update.InBook {
			t.Fatalf("restored participant %s was not refrozen by uncross: %+v", hash, update)
		}
	}
}

func TestUncrossMultipleBatchesInOneSettlement(t *testing.T) {
	h := newTestHarness(t)
	requireAccepted(t, h.place(testCondition, h.order("multi-ask-50", YES, protocol.Sell, 50, 1, GTC)))
	requireAccepted(t, h.place(testCondition, h.order("multi-ask-55", YES, protocol.Sell, 55, 1, GTC)))
	requireAccepted(t, h.place(testCondition, h.order("multi-ask-58", YES, protocol.Sell, 58, 1, GTC)))
	setup := h.place(testCondition, h.order("multi-setup-buy", YES, protocol.Buy, 60, 3, GTC))
	requireAccepted(t, setup)
	requireFill(t, setup.Intents[0], 0, "multi-ask-50", units(1), 50, protocol.Complementary)
	requireFill(t, setup.Intents[0], 1, "multi-ask-55", units(1), 55, protocol.Complementary)
	requireFill(t, setup.Intents[0], 2, "multi-ask-58", units(1), 58, protocol.Complementary)

	// The later bids rest while all makers are frozen. A full failure restore
	// reactivates three independent maker pairs simultaneously. Each better later
	// bid consumes only one pair before freezing; the restored setup bid remains
	// active for the third pair, exercising batch-<seq>, -2, and -3 numbering.
	requireAccepted(t, h.place(testCondition, h.order("multi-late-bid-62", YES, protocol.Buy, 62, 1, GTC)))
	requireAccepted(t, h.place(testCondition, h.order("multi-late-bid-61", YES, protocol.Buy, 61, 1, GTC)))
	failed := h.settle(testCondition, setup.Intents[0].BatchID, protocol.Failed, fullRestores(h.e, setup.Intents[0].BatchID))
	requireAccepted(t, failed)
	if len(failed.Intents) != 3 {
		t.Fatalf("uncross intent count %d, want 3: %+v", len(failed.Intents), failed.Intents)
	}
	first, second, third := failed.Intents[0], failed.Intents[1], failed.Intents[2]
	if first.BatchID != "batch-7" || second.BatchID != "batch-7-2" || third.BatchID != "batch-7-3" {
		t.Fatalf("uncross batch ids %q/%q/%q, want batch-7, batch-7-2, and batch-7-3", first.BatchID, second.BatchID, third.BatchID)
	}
	if first.Taker.OrderHash != "multi-late-bid-62" || second.Taker.OrderHash != "multi-late-bid-61" || third.Taker.OrderHash != "multi-setup-buy" {
		t.Fatalf("uncross taker order mismatch: first=%q second=%q third=%q", first.Taker.OrderHash, second.Taker.OrderHash, third.Taker.OrderHash)
	}
	requireFill(t, first, 0, "multi-ask-50", units(1), 50, protocol.Complementary)
	requireFill(t, second, 0, "multi-ask-55", units(1), 55, protocol.Complementary)
	requireFill(t, third, 0, "multi-ask-58", units(1), 58, protocol.Complementary)
	if residual := updateFor(t, failed, "multi-setup-buy"); residual.UnmatchedShares != units(2) || residual.PendingShares != units(1) || !residual.Frozen {
		t.Fatalf("third uncross taker residual accounting mismatch: %+v", residual)
	}
}

func TestUncrossRefreezesParticipantsAndLeavesInactiveCross(t *testing.T) {
	h := newTestHarness(t)
	requireAccepted(t, h.place(testCondition, h.order("freeze-ask", YES, protocol.Sell, 50, 10, GTC)))
	setup := h.place(testCondition, h.order("freeze-setup-buy", YES, protocol.Buy, 60, 1, GTC))
	requireAccepted(t, setup)
	requireAccepted(t, h.place(testCondition, h.order("freeze-high-bid", YES, protocol.Buy, 60, 1, GTC)))
	requireAccepted(t, h.place(testCondition, h.order("freeze-low-bid", YES, protocol.Buy, 55, 1, GTC)))

	confirmed := h.settle(testCondition, setup.Intents[0].BatchID, protocol.Confirmed, nil)
	requireAccepted(t, confirmed)
	if len(confirmed.Intents) != 1 {
		t.Fatalf("uncross intent count %d, want exactly one before participants refreeze: %+v", len(confirmed.Intents), confirmed.Intents)
	}
	requireFill(t, confirmed.Intents[0], 0, "freeze-ask", units(1), 50, protocol.Complementary)

	ask := h.e.orders["freeze-ask"]
	lowBid := h.e.orders["freeze-low-bid"]
	if ask.unmatched != units(8) || !ask.frozen || lowBid.unmatched != units(1) || lowBid.frozen {
		t.Fatalf("post-uncross freeze state mismatch: ask=%+v lowBid=%+v", ask, lowBid)
	}
	if ask.normTick > lowBid.normTick {
		t.Fatalf("fixture lost its displayed crossed prices: ask=%d bid=%d", ask.normTick, lowBid.normTick)
	}
	if bestActiveOrder(h.e.books[testCondition], ASK) != nil {
		t.Fatalf("frozen ask residual incorrectly remained active")
	}
	if bestBid := bestActiveOrder(h.e.books[testCondition], BID); bestBid != lowBid {
		t.Fatalf("active best bid %v, want unfrozen low bid", bestBid)
	}
	// The displayed book is still crossed, but the loop correctly terminates
	// because the ask residual is frozen by the uncross batch and is not active.
	requireDeltaLevel(t, confirmed, ASK, 50, units(8))
	requireDeltaLevel(t, confirmed, BID, 60, 0)
}

func TestUncrossBatchCapRefreezesTaker(t *testing.T) {
	h := newTestHarness(t)
	for i := 0; i < MaxFillsPerBatch+1; i++ {
		hash := fmt.Sprintf("cap-uncross-m%02d", i)
		requireAccepted(t, h.place(testCondition, h.order(hash, YES, protocol.Sell, 50, 1, GTC)))
	}
	setup := h.place(testCondition, h.order("cap-uncross-taker", YES, protocol.Buy, 60, 30, GTC))
	requireAccepted(t, setup)
	if len(setup.Intents[0].Fills) != MaxFillsPerBatch {
		t.Fatalf("setup fill count %d, want %d", len(setup.Intents[0].Fills), MaxFillsPerBatch)
	}

	// Failure restoration reactivates the first sixteen makers in addition to
	// the capped taker residual. The uncross batch itself hits MaxFillsPerBatch,
	// so the taker freezes again before reaching the seventeenth maker.
	failed := h.settle(testCondition, setup.Intents[0].BatchID, protocol.Failed, fullRestores(h.e, setup.Intents[0].BatchID))
	requireAccepted(t, failed)
	if len(failed.Intents) != 1 {
		t.Fatalf("capped uncross intent count %d, want 1: %+v", len(failed.Intents), failed.Intents)
	}
	uncross := failed.Intents[0]
	if uncross.Taker.OrderHash != "cap-uncross-taker" || len(uncross.Fills) != MaxFillsPerBatch {
		t.Fatalf("capped uncross batch mismatch: taker=%q fills=%d", uncross.Taker.OrderHash, len(uncross.Fills))
	}
	for _, fill := range uncross.Fills {
		if fill.Maker.OrderHash == "cap-uncross-m16" {
			t.Fatalf("17th maker entered the capped uncross batch: %+v", fill)
		}
	}
	residual := h.e.orders["cap-uncross-taker"]
	seventeenth := h.e.orders["cap-uncross-m16"]
	if residual.unmatched != units(14) || residual.pending != units(16) || !residual.frozen {
		t.Fatalf("capped uncross residual mismatch: %+v", residual)
	}
	if seventeenth.unmatched != units(1) || seventeenth.frozen {
		t.Fatalf("17th maker should remain active outside the capped uncross batch: %+v", seventeenth)
	}
	if bestActiveOrder(h.e.books[testCondition], BID) != nil {
		t.Fatalf("capped uncross taker incorrectly remained active")
	}
	if bestAsk := bestActiveOrder(h.e.books[testCondition], ASK); bestAsk != seventeenth {
		t.Fatalf("active best ask %v, want untouched 17th maker", bestAsk)
	}
}

func TestUncrossScanSkipsFrozenLiquidity(t *testing.T) {
	h := newTestHarness(t)
	requireAccepted(t, h.place(testCondition, h.order("skip-frozen-ask", YES, protocol.Sell, 50, 10, GTC)))
	frozenBatch := h.place(testCondition, h.order("skip-first-buy", YES, protocol.Buy, 60, 1, GTC))
	requireAccepted(t, frozenBatch)
	requireAccepted(t, h.place(testCondition, h.order("skip-resting-buy", YES, protocol.Buy, 60, 5, GTC)))

	requireAccepted(t, h.place(testCondition, h.order("skip-other-ask", YES, protocol.Sell, 70, 1, GTC)))
	otherBatch := h.place(testCondition, h.order("skip-other-buy", YES, protocol.Buy, 70, 1, GTC))
	requireAccepted(t, otherBatch)
	settleOther := h.settle(testCondition, otherBatch.Intents[0].BatchID, protocol.Confirmed, nil)
	requireAccepted(t, settleOther)
	if len(settleOther.Intents) != 0 {
		t.Fatalf("settlement uncrossed through a still-frozen ask: %+v", settleOther.Intents)
	}
	if bid := h.e.orders["skip-resting-buy"]; !isActiveOrder(bid) || bid.unmatched != units(5) {
		t.Fatalf("resting bid should remain active and untouched while the cross is frozen: %+v", bid)
	}

	settleFrozen := h.settle(testCondition, frozenBatch.Intents[0].BatchID, protocol.Confirmed, nil)
	requireAccepted(t, settleFrozen)
	if len(settleFrozen.Intents) != 1 {
		t.Fatalf("uncross intent count after unfreezing %d, want 1: %+v", len(settleFrozen.Intents), settleFrozen.Intents)
	}
	if settleFrozen.Intents[0].Taker.OrderHash != "skip-resting-buy" {
		t.Fatalf("uncross taker %q, want skip-resting-buy", settleFrozen.Intents[0].Taker.OrderHash)
	}
	requireFill(t, settleFrozen.Intents[0], 0, "skip-frozen-ask", units(5), 50, protocol.Complementary)
}

func TestBatchFailureRestores(t *testing.T) {
	t.Run("placeholder rule: maker failure restore revives original FIFO position", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("m1", YES, protocol.Sell, 50, 5, GTC)))
		first := h.place(testCondition, h.order("t1", YES, protocol.Buy, 60, 5, GTC))
		requireAccepted(t, first)
		// m2 arrives while m1 is a zero-share in-flight placeholder. Restoration
		// must put m1 ahead of m2 again, not behind it. The taker is zero-restored
		// here specifically so this FIFO fixture does not create the crossing bid
		// that §13.1 would immediately uncross; full-restore uncross is covered
		// separately below.
		requireAccepted(t, h.place(testCondition, h.order("m2", YES, protocol.Sell, 50, 5, GTC)))
		restores := []Restore{{OrderHash: "m1", Shares: units(5)}, {OrderHash: "t1", Shares: 0}}
		failed := h.settle(testCondition, first.Intents[0].BatchID, protocol.Failed, restores)
		requireAccepted(t, failed)
		if len(failed.Intents) != 0 {
			t.Fatalf("isolated maker restore unexpectedly uncrossed: %+v", failed.Intents)
		}
		requireDeltaLevel(t, failed, ASK, 50, units(10))
		if update := updateFor(t, failed, "m1"); update.UnmatchedShares != units(5) || update.Frozen || !update.InBook {
			t.Fatalf("m1 was not revived: %+v", update)
		}

		second := h.place(testCondition, h.order("t2", YES, protocol.Buy, 60, 7, GTC))
		requireAccepted(t, second)
		if len(second.Intents[0].Fills) != 2 {
			t.Fatalf("fill count %d, want 2", len(second.Intents[0].Fills))
		}
		requireFill(t, second.Intents[0], 0, "m1", units(5), 50, protocol.Complementary)
		requireFill(t, second.Intents[0], 1, "m2", units(2), 50, protocol.Complementary)
	})

	t.Run("partial restore splits pending between unmatched and closedUnfilled", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("m", YES, protocol.Sell, 50, 10, GTC)))
		matched := h.place(testCondition, h.order("t", YES, protocol.Buy, 60, 4, GTC))
		// Restore only the maker's pending shares. A positive restore of the
		// crossing taker as well would be valid but would immediately enter the
		// §13.1 uncross batch, obscuring the basic bucket-splitting assertion.
		restores := []Restore{{OrderHash: "m", Shares: units(2)}, {OrderHash: "t", Shares: 0}}
		failed := h.settle(testCondition, matched.Intents[0].BatchID, protocol.Failed, restores)
		requireAccepted(t, failed)
		if len(failed.Intents) != 0 {
			t.Fatalf("maker-only restore unexpectedly uncrossed: %+v", failed.Intents)
		}
		m := updateFor(t, failed, "m")
		if m.UnmatchedShares != units(8) || m.ClosedUnfilledShares != units(2) || m.PendingShares != 0 || m.Frozen {
			t.Fatalf("maker partial restore mismatch: %+v", m)
		}
		taker := updateFor(t, failed, "t")
		if taker.UnmatchedShares != 0 || taker.ClosedUnfilledShares != units(4) || taker.InBook || !taker.Closed {
			t.Fatalf("zero-restored taker terminal state mismatch: %+v", taker)
		}
	})

	t.Run("zero restore closes consumed taker but leaves maker residual", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("m", YES, protocol.Sell, 50, 10, GTC)))
		matched := h.place(testCondition, h.order("t", YES, protocol.Buy, 60, 4, GTC))
		restores := []Restore{{OrderHash: "m", Shares: 0}, {OrderHash: "t", Shares: 0}}
		failed := h.settle(testCondition, matched.Intents[0].BatchID, protocol.Failed, restores)
		requireAccepted(t, failed)
		m := updateFor(t, failed, "m")
		if m.UnmatchedShares != units(6) || m.ClosedUnfilledShares != units(4) || m.Closed {
			t.Fatalf("maker zero restore mismatch: %+v", m)
		}
		taker := updateFor(t, failed, "t")
		if taker.UnmatchedShares != 0 || taker.ClosedUnfilledShares != units(4) || !taker.Closed {
			t.Fatalf("taker zero restore mismatch: %+v", taker)
		}
	})

	t.Run("zero restore closes a fully consumed maker", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("m", YES, protocol.Sell, 50, 5, GTC)))
		matched := h.place(testCondition, h.order("t", YES, protocol.Buy, 60, 5, GTC))
		failed := h.settle(testCondition, matched.Intents[0].BatchID, protocol.Failed, []Restore{{OrderHash: "m", Shares: 0}, {OrderHash: "t", Shares: 0}})
		requireAccepted(t, failed)
		m := updateFor(t, failed, "m")
		if !m.Closed || m.InBook || m.UnmatchedShares != 0 || m.ClosedUnfilledShares != units(5) {
			t.Fatalf("fully consumed maker zero-restore terminal state mismatch: %+v", m)
		}
	})

	t.Run("bad restore shapes are rejected without consuming batch", func(t *testing.T) {
		cases := []struct {
			name     string
			restores []Restore
		}{
			{name: "missing maker", restores: []Restore{{OrderHash: "t", Shares: units(4)}}},
			{name: "extra participant", restores: []Restore{{OrderHash: "m", Shares: units(4)}, {OrderHash: "t", Shares: units(4)}, {OrderHash: "x", Shares: 0}}},
			{name: "duplicate participant", restores: []Restore{{OrderHash: "m", Shares: units(4)}, {OrderHash: "m", Shares: 0}}},
			{name: "restore exceeds pending", restores: []Restore{{OrderHash: "m", Shares: units(5)}, {OrderHash: "t", Shares: units(4)}}},
			{name: "negative restore", restores: []Restore{{OrderHash: "m", Shares: -SizeStep}, {OrderHash: "t", Shares: units(4)}}},
			{name: "unaligned restore", restores: []Restore{{OrderHash: "m", Shares: SizeStep / 2}, {OrderHash: "t", Shares: units(4)}}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				h := newTestHarness(t)
				requireAccepted(t, h.place(testCondition, h.order("m", YES, protocol.Sell, 50, 10, GTC)))
				matched := h.place(testCondition, h.order("t", YES, protocol.Buy, 60, 4, GTC))
				out := h.settle(testCondition, matched.Intents[0].BatchID, protocol.Failed, tc.restores)
				requireRejected(t, out, RejectBadRestores)
				if _, stillInFlight := h.e.batches[matched.Intents[0].BatchID]; !stillInFlight {
					t.Fatalf("bad restore consumed batch")
				}
			})
		}
	})

	t.Run("confirmed with restores and nonterminal status are rejected", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("m", YES, protocol.Sell, 50, 10, GTC)))
		matched := h.place(testCondition, h.order("t", YES, protocol.Buy, 60, 4, GTC))
		out := h.settle(testCondition, matched.Intents[0].BatchID, protocol.Confirmed, []Restore{{OrderHash: "m", Shares: 0}})
		requireRejected(t, out, RejectBadRestores)
		out = h.settle(testCondition, matched.Intents[0].BatchID, protocol.Submitted, nil)
		requireRejected(t, out, RejectBadStatus)
	})
}

func TestExpiration(t *testing.T) {
	t.Run("expire command sweeps at exact deadline boundary", func(t *testing.T) {
		h := newTestHarness(t)
		deadline := h.at + 5
		requireAccepted(t, h.place(testCondition, makePlace("victim", "", YES, protocol.Sell, 50, 5, deadline, GTC)))
		h.advance(4)
		before := h.expire(testCondition)
		requireAccepted(t, before)
		if before.Delta != nil {
			t.Fatalf("order expired before deadline boundary: %+v", before.Delta)
		}
		h.advance(1)
		atBoundary := h.expire(testCondition)
		requireAccepted(t, atBoundary)
		requireDeltaLevel(t, atBoundary, ASK, 50, 0)
		update := updateFor(t, atBoundary, "victim")
		if update.UnmatchedShares != 0 || update.ClosedUnfilledShares != units(5) || !update.Closed {
			t.Fatalf("expiry accounting mismatch: %+v", update)
		}
	})

	t.Run("GTD uses the same explicit deadline machinery as GTC", func(t *testing.T) {
		h := newTestHarness(t)
		deadline := h.at + 2
		requireAccepted(t, h.place(testCondition, makePlace("gtd", "", YES, protocol.Sell, 50, 2, deadline, GTD)))
		h.advance(2)
		out := h.expire(testCondition)
		requireAccepted(t, out)
		if update := updateFor(t, out, "gtd"); !update.Closed || update.ClosedUnfilledShares != units(2) {
			t.Fatalf("GTD expiry mismatch: %+v", update)
		}
	})

	t.Run("lazy sweep survives even when command is rejected", func(t *testing.T) {
		h := newTestHarness(t)
		deadline := h.at + 5
		requireAccepted(t, h.place(testCondition, makePlace("victim", "", YES, protocol.Sell, 50, 5, deadline, GTC)))
		h.advance(6)
		invalid := h.order("bad", YES, protocol.Buy, 0, 1, GTC)
		out := h.place(testCondition, invalid)
		requireRejected(t, out, RejectBadTick)
		requireDeltaLevel(t, out, ASK, 50, 0)
		if !hasUpdate(out, "victim") || hasUpdate(out, "bad") {
			t.Fatalf("rejected output should carry only sweep updates: %+v", out.OrderUpdates)
		}
	})

	t.Run("expiry removes frozen unmatched but not pending", func(t *testing.T) {
		h := newTestHarness(t)
		deadline := h.at + 5
		requireAccepted(t, h.place(testCondition, makePlace("m", "", YES, protocol.Sell, 50, 10, deadline, GTC)))
		matched := h.place(testCondition, h.order("t", YES, protocol.Buy, 60, 4, GTC))
		h.advance(6)
		expired := h.expire(testCondition)
		requireAccepted(t, expired)
		m := updateFor(t, expired, "m")
		if m.UnmatchedShares != 0 || m.PendingShares != units(4) || m.ClosedUnfilledShares != units(6) || !m.Frozen || !m.InBook || m.Closed {
			t.Fatalf("frozen expiry mismatch: %+v", m)
		}
		confirmed := h.settle(testCondition, matched.Intents[0].BatchID, protocol.Confirmed, nil)
		requireAccepted(t, confirmed)
		final := updateFor(t, confirmed, "m")
		if final.ConfirmedShares != units(4) || !final.Closed {
			t.Fatalf("pending shares must still settle after expiry: %+v", final)
		}
	})
}

func TestFOKAndFAK(t *testing.T) {
	t.Run("FOK sufficient liquidity fills atomically and never rests", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("m", YES, protocol.Sell, 50, 10, GTC)))
		out := h.place(testCondition, h.order("fok", YES, protocol.Buy, 60, 6, FOK))
		requireAccepted(t, out)
		if len(out.Intents) == 0 || len(out.Intents[0].Fills) != 1 {
			t.Fatalf("FOK intent mismatch: %+v", out.Intents[0])
		}
		update := updateFor(t, out, "fok")
		if update.UnmatchedShares != 0 || update.PendingShares != units(6) || update.InBook || !update.Frozen {
			t.Fatalf("FOK post-match state mismatch: %+v", update)
		}
		confirmed := h.settle(testCondition, out.Intents[0].BatchID, protocol.Confirmed, nil)
		requireAccepted(t, confirmed)
		if final := updateFor(t, confirmed, "fok"); !final.Closed || final.InBook {
			t.Fatalf("FOK final state mismatch: %+v", final)
		}
	})

	t.Run("FOK insufficient liquidity is complete no-op", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("m", YES, protocol.Sell, 50, 5, GTC)))
		bookSeqBefore := h.e.books[testCondition].bookSeq
		out := h.place(testCondition, h.order("fok", YES, protocol.Buy, 60, 6, FOK))
		requireRejected(t, out, RejectFOKUnfilled)
		if out.Delta != nil || len(out.Intents) != 0 || len(out.OrderUpdates) != 0 {
			t.Fatalf("FOK rejection should have no effect: %+v", out)
		}
		if h.e.books[testCondition].bookSeq != bookSeqBefore {
			t.Fatalf("FOK rejection advanced bookSeq")
		}
		if _, exists := h.e.orders["fok"]; exists {
			t.Fatalf("FOK rejection consumed order hash")
		}
	})

	t.Run("FAK fills available quantity and closes residual", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("m", YES, protocol.Sell, 50, 4, GTC)))
		out := h.place(testCondition, h.order("fak", YES, protocol.Buy, 60, 7, FAK))
		requireAccepted(t, out)
		requireFill(t, out.Intents[0], 0, "m", units(4), 50, protocol.Complementary)
		update := updateFor(t, out, "fak")
		if update.UnmatchedShares != 0 || update.PendingShares != units(4) || update.ClosedUnfilledShares != units(3) || update.InBook || update.Closed {
			t.Fatalf("FAK partial accounting mismatch: %+v", update)
		}
		confirmed := h.settle(testCondition, out.Intents[0].BatchID, protocol.Confirmed, nil)
		requireAccepted(t, confirmed)
		if final := updateFor(t, confirmed, "fak"); !final.Closed || final.PendingShares != 0 || final.ConfirmedShares != units(4) {
			t.Fatalf("FAK final accounting mismatch: %+v", final)
		}
	})

	t.Run("FAK without liquidity closes immediately", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("m", YES, protocol.Sell, 50, 4, GTC)))
		out := h.place(testCondition, h.order("fak", YES, protocol.Buy, 40, 7, FAK))
		requireAccepted(t, out)
		if len(out.Intents) != 0 || out.Delta != nil {
			t.Fatalf("no-fill FAK should not affect book: %+v", out)
		}
		update := updateFor(t, out, "fak")
		if update.UnmatchedShares != 0 || update.ClosedUnfilledShares != units(7) || !update.Closed {
			t.Fatalf("FAK close mismatch: %+v", update)
		}
	})
}

func TestFullBatchCapAndFrozenResidual(t *testing.T) {
	h := newTestHarness(t)
	for i := 0; i < MaxFillsPerBatch+1; i++ {
		hash := fmt.Sprintf("m%02d", i)
		requireAccepted(t, h.place(testCondition, h.order(hash, YES, protocol.Sell, 50, 1, GTC)))
	}
	out := h.place(testCondition, h.order("taker", YES, protocol.Buy, 60, 20, GTC))
	requireAccepted(t, out)
	if len(out.Intents) == 0 || len(out.Intents[0].Fills) != MaxFillsPerBatch {
		t.Fatalf("fill count %d, want %d", len(out.Intents[0].Fills), MaxFillsPerBatch)
	}
	for _, fill := range out.Intents[0].Fills {
		if fill.Maker.OrderHash == "m16" {
			t.Fatalf("17th fill entered batch: %+v", fill)
		}
	}
	taker := updateFor(t, out, "taker")
	if taker.UnmatchedShares != units(4) || taker.PendingShares != units(16) || !taker.Frozen || !taker.InBook {
		t.Fatalf("capped taker residual mismatch: %+v", taker)
	}
	if hasUpdate(out, "m16") {
		t.Fatalf("untouched 17th maker should not appear in order updates: %+v", out.OrderUpdates)
	}
	seventeenth := h.e.orders["m16"]
	if seventeenth.unmatched != units(1) || seventeenth.pending != 0 || seventeenth.frozen {
		t.Fatalf("17th maker should remain untouched: %+v", seventeenth)
	}
	requireDeltaLevel(t, out, ASK, 50, units(1))
	requireDeltaLevel(t, out, BID, 60, units(4))
	if len(out.Delta.Changes) != 2 || out.Delta.Changes[0].Side != "BID" || out.Delta.Changes[1].Side != "ASK" {
		t.Fatalf("delta changes are not in documented deterministic side order: %+v", out.Delta.Changes)
	}
}

func TestBooksAreIndependentByCondition(t *testing.T) {
	h := newTestHarness(t, "cond-a", "cond-b")
	requireAccepted(t, h.place("cond-a", h.order("a-maker", YES, protocol.Sell, 50, 3, GTC)))
	requireAccepted(t, h.place("cond-b", h.order("b-maker", YES, protocol.Sell, 50, 3, GTC)))
	out := h.place("cond-a", h.order("a-taker", YES, protocol.Buy, 60, 2, GTC))
	requireAccepted(t, out)
	if out.Intents[0].ConditionID != "cond-a" {
		t.Fatalf("intent condition %q, want cond-a", out.Intents[0].ConditionID)
	}
	requireFill(t, out.Intents[0], 0, "a-maker", units(2), 50, protocol.Complementary)
	if update := updateFor(t, out, "a-maker"); update.UnmatchedShares != units(1) {
		t.Fatalf("cond-a maker accounting mismatch: %+v", update)
	}
	if hasUpdate(out, "b-maker") {
		t.Fatalf("cond-b maker appeared in cond-a output: %+v", out.OrderUpdates)
	}
	if h.e.orders["b-maker"].unmatched != units(3) || h.e.books["cond-b"].bookSeq != 1 {
		t.Fatalf("cond-b book was contaminated by cond-a match")
	}
}

func TestFixtureBinaryMintAlignment(t *testing.T) {
	conditionID := "0x0000000000000000000000000000000000000000000000000000000000000001"
	h := newTestHarness(t, conditionID)
	makerHash := "0xb2f81add735466d3530bf0f2a15f1dd239213ec910362e0ff142c6d69361a21b"
	takerHash := "0x8f8c8ae49c87535a4ff892d37aecd3375a4355f580d1aeffc62d638a5a2cddde"
	deadline := int64(1_893_456_000)

	maker := makePlace(makerHash, "0x7E5F4552091A69125d5DfCb7b8C2659029395Bdf", YES, protocol.Buy, 60, 1_000, deadline, GTC)
	maker.Signed = protocol.SignedOrder{
		OrderHash: makerHash,
		Order: protocol.Order{
			Salt:          "1",
			Maker:         "0x7E5F4552091A69125d5DfCb7b8C2659029395Bdf",
			TokenID:       "101",
			Side:          protocol.Buy,
			MakerAmount:   "6000000",
			TakerAmount:   "10000000",
			Deadline:      "1893456000",
			MaxFeeRateBps: 500,
		},
		Signature: "0x9e73bfeca312689dadb2668bee523917352813284d5e1e791b7962d8b5eb72892f80f31dff6e4f04edad337c69a6135cd0ecd1b7539906ba27283c401b3ebef31b",
	}
	taker := makePlace(takerHash, "0x2B5AD5c4795c026514f8317c7a215E218DcCD6cF", NO, protocol.Buy, 45, 600, deadline, GTC)
	taker.Signed = protocol.SignedOrder{
		OrderHash: takerHash,
		Order: protocol.Order{
			Salt:          "2",
			Maker:         "0x2B5AD5c4795c026514f8317c7a215E218DcCD6cF",
			TokenID:       "102",
			Side:          protocol.Buy,
			MakerAmount:   "2700000",
			TakerAmount:   "6000000",
			Deadline:      "1893456000",
			MaxFeeRateBps: 500,
		},
		Signature: "0x66658e04e0a839a64bbb2f4ec6e79d12479e22eeb9be10f2871c33c67a7464862561834b174b0b95af95ef8122b602fb8ca308b7bb46e58b75aaae04f66592db1b",
	}

	first := h.place(conditionID, maker)
	requireAccepted(t, first)
	requireDeltaLevel(t, first, BID, 60, 10_000_000)
	second := h.place(conditionID, taker)
	requireAccepted(t, second)
	requireDeltaLevel(t, second, BID, 60, 4_000_000)
	if second.Delta.ConditionID != conditionID || second.Delta.BookSeq != "2" || len(second.Delta.Changes) != 1 {
		t.Fatalf("fixture book delta envelope mismatch: %+v", second.Delta)
	}
	if len(second.Intents) == 0 {
		t.Fatalf("fixture produced no mint intent")
	}
	if second.Intents[0].BatchID != "batch-2" {
		t.Fatalf("engine batch id %q, want deterministic batch-2", second.Intents[0].BatchID)
	}
	if second.Intents[0].Taker.OrderHash != takerHash {
		t.Fatalf("taker role hash %q, want fixture taker", second.Intents[0].Taker.OrderHash)
	}
	requireFill(t, second.Intents[0], 0, makerHash, 6_000_000, 60, protocol.Mint)
	if second.Intents[0].Fills[0].Maker.Order.TokenID != "101" || second.Intents[0].Taker.Order.TokenID != "102" {
		t.Fatalf("fixture signed payload roles were not preserved: %+v", second.Intents[0])
	}
	makerUpdate := updateFor(t, second, makerHash)
	if makerUpdate.UnmatchedShares != 4_000_000 || makerUpdate.PendingShares != 6_000_000 {
		t.Fatalf("fixture maker remaining mismatch: %+v", makerUpdate)
	}

	confirmed := h.settle(conditionID, second.Intents[0].BatchID, protocol.Confirmed, nil)
	requireAccepted(t, confirmed)
	finalMaker := updateFor(t, confirmed, makerHash)
	if finalMaker.UnmatchedShares != 4_000_000 || finalMaker.PendingShares != 0 || finalMaker.ConfirmedShares != 6_000_000 || finalMaker.ClosedUnfilledShares != 0 {
		t.Fatalf("fixture final maker accounting mismatch: %+v", finalMaker)
	}
}

func TestInvariantFuzzedAssertions(t *testing.T) {
	for _, seed := range []int64{11, 22, 33} {
		t.Run(fmt.Sprintf("seed-%d", seed), func(t *testing.T) {
			initial, commands, _, _ := generateMixedCommandLogWithSeed(t, 600, seed)
			e, err := RestoreSnapshot(initial)
			if err != nil {
				t.Fatalf("restore initial snapshot: %v", err)
			}
			for i, cmd := range commands {
				if _, err := e.Apply(cmd); err != nil {
					t.Fatalf("apply generated command %d: %v", i, err)
				}
				assertEngineInvariants(t, e)
			}
		})
	}
}

func assertEngineInvariants(t *testing.T, e *Engine) {
	t.Helper()
	queued := make(map[string]int)
	for conditionID, book := range e.books {
		for hash, o := range book.orders {
			if e.orders[hash] != o || o.conditionID != conditionID {
				t.Fatalf("book-level order index mismatch for %s in %s", hash, conditionID)
			}
		}
		for _, side := range []BookSide{BID, ASK} {
			for tick := TickMin; tick <= TickMax; tick++ {
				lvl := book.level(side, uint8(tick))
				if lvl.unmatched < 0 || lvl.activeUnmatched < 0 || lvl.activeUnmatched > lvl.unmatched {
					t.Fatalf("negative or inverted level aggregate %s %s/%d", conditionID, side, tick)
				}
				var depth, active int64
				var previousSeq uint64
				activeInMainQueue := 0
				for element := lvl.queue.Front(); element != nil; element = element.Next() {
					o := element.Value.(*orderState)
					if o.normSide != side || o.normTick != uint8(tick) || !o.inBook || o.element != element {
						t.Fatalf("queue placement invariant violated for %s", o.orderHash)
					}
					if previousSeq > o.acceptedSeq {
						t.Fatalf("FIFO acceptance order violated at %s %s/%d", conditionID, side, tick)
					}
					previousSeq = o.acceptedSeq
					depth += o.unmatched
					if isActiveOrder(o) {
						active += o.unmatched
						activeInMainQueue++
					}
					queued[o.orderHash]++
				}
				activeIndexed := 0
				previousSeq = 0
				for element := lvl.activeQueue.Front(); element != nil; element = element.Next() {
					o := element.Value.(*orderState)
					if !isActiveOrder(o) || o.activeElement != element {
						t.Fatalf("active index invariant violated for %s", o.orderHash)
					}
					if previousSeq > o.acceptedSeq {
						t.Fatalf("active FIFO acceptance order violated at %s %s/%d", conditionID, side, tick)
					}
					previousSeq = o.acceptedSeq
					activeIndexed++
				}
				if activeIndexed != activeInMainQueue {
					t.Fatalf("active index count mismatch at %s %s/%d: %d indexed, %d in main queue", conditionID, side, tick, activeIndexed, activeInMainQueue)
				}
				if depth != lvl.unmatched || active != lvl.activeUnmatched {
					t.Fatalf("level aggregate mismatch %s %s/%d: depth %d/%d active %d/%d", conditionID, side, tick, depth, lvl.unmatched, active, lvl.activeUnmatched)
				}
			}
		}
	}
	for hash, o := range e.orders {
		if !o.accountingConsistent() {
			t.Fatalf("accounting conservation violated for %s: %+v", hash, o)
		}
		for _, amount := range []int64{o.unmatched, o.pending, o.confirmed, o.closedUnfilled} {
			if amount%SizeStep != 0 {
				t.Fatalf("unaligned accounting bucket in %s: %+v", hash, o)
			}
		}
		if o.inBook != (queued[hash] == 1) {
			t.Fatalf("inBook/queue mismatch for %s", hash)
		}
		if o.closed && (o.inBook || o.pending != 0 || o.unmatched != 0) {
			t.Fatalf("closed order retains live shares or queue position: %s %+v", hash, o)
		}
	}
	batchParticipantOwner := make(map[string]string)
	for batchID, batch := range e.batches {
		for hash, shares := range batch.pending {
			o := e.orders[hash]
			if o == nil || o.pending != shares || !o.frozen || shares <= 0 {
				t.Fatalf("batch %s participant %s custody mismatch", batchID, hash)
			}
			if owner := batchParticipantOwner[hash]; owner != "" {
				t.Fatalf("order %s appears in two in-flight batches %s and %s", hash, owner, batchID)
			}
			batchParticipantOwner[hash] = batchID
		}
	}
}

func TestCommandEnvelopeAndPlaceValidation(t *testing.T) {
	t.Run("sequence gap and time regression are errors", func(t *testing.T) {
		e := NewEngine(testCondition)
		if _, err := e.Apply(Command{Seq: 2, AtUnix: 10, ConditionID: testCondition, Kind: protocol.ExpireCommand}); err == nil {
			t.Fatalf("sequence gap was accepted")
		}
		if _, err := e.Apply(Command{Seq: 1, AtUnix: -5, ConditionID: testCondition, Kind: protocol.ExpireCommand}); err != nil {
			t.Fatalf("first negative timestamp should be valid monotonic input: %v", err)
		}
		if _, err := e.Apply(Command{Seq: 2, AtUnix: -6, ConditionID: testCondition, Kind: protocol.ExpireCommand}); err == nil {
			t.Fatalf("timestamp regression was accepted")
		}
	})

	t.Run("unknown market order and batch rejections", func(t *testing.T) {
		h := newTestHarness(t)
		out := h.place("missing-market", h.order("x", YES, protocol.Buy, 50, 1, GTC))
		requireRejected(t, out, RejectUnknownMarket)
		out = h.expire("missing-market")
		requireRejected(t, out, RejectUnknownMarket)
		out = h.cancel(testCondition, "missing-order")
		requireRejected(t, out, RejectUnknownOrder)
		out = h.settle(testCondition, "missing-batch", protocol.Confirmed, nil)
		requireRejected(t, out, RejectUnknownBatch)
	})

	t.Run("place validation matrix", func(t *testing.T) {
		cases := []struct {
			name   string
			mutate func(*PlaceOrder)
			want   string
		}{
			{name: "bad token", mutate: func(p *PlaceOrder) { p.Token = TokenSide(9) }, want: RejectBadToken},
			{name: "bad side", mutate: func(p *PlaceOrder) { p.Side = protocol.Side(9) }, want: RejectBadSide},
			{name: "tick zero", mutate: func(p *PlaceOrder) { p.Tick = 0 }, want: RejectBadTick},
			{name: "tick one hundred", mutate: func(p *PlaceOrder) { p.Tick = 100 }, want: RejectBadTick},
			{name: "zero shares", mutate: func(p *PlaceOrder) { p.Shares = 0 }, want: RejectBadShares},
			{name: "unaligned shares", mutate: func(p *PlaceOrder) { p.Shares = SizeStep - 1 }, want: RejectBadShares},
			{name: "oversized shares", mutate: func(p *PlaceOrder) { p.Shares = MaxOrderShares + SizeStep }, want: RejectBadShares},
			{name: "expired", mutate: func(p *PlaceOrder) { p.DeadlineUnix = 1_000 }, want: RejectExpired},
			{name: "bad tif", mutate: func(p *PlaceOrder) { p.TimeInForce = TIF("IOC") }, want: RejectBadTIF},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				h := newTestHarness(t)
				p := h.order("bad", YES, protocol.Buy, 50, 1, GTC)
				tc.mutate(p)
				out := h.place(testCondition, p)
				requireRejected(t, out, tc.want)
				if out.Delta != nil || len(out.OrderUpdates) != 0 || h.e.books[testCondition].bookSeq != 0 {
					t.Fatalf("invalid place mutated state: %+v", out)
				}
			})
		}
	})
}

func TestFOKBatchCapIsPartOfPreflight(t *testing.T) {
	h := newTestHarness(t)
	for i := 0; i < MaxFillsPerBatch+1; i++ {
		hash := fmt.Sprintf("cap-m%02d", i)
		requireAccepted(t, h.place(testCondition, h.order(hash, YES, protocol.Sell, 50, 1, GTC)))
	}
	bookSeqBefore := h.e.books[testCondition].bookSeq
	out := h.place(testCondition, h.order("cap-fok", YES, protocol.Buy, 60, 17, FOK))
	requireRejected(t, out, RejectFOKUnfilled)
	if len(out.Intents) != 0 || out.Delta != nil || h.e.books[testCondition].bookSeq != bookSeqBefore {
		t.Fatalf("FOK over the 16-fill cap should be a no-op: %+v", out)
	}
	// The rejected FOK did not consume its hash, and exactly 16 fills is within
	// the atomic batch cap.
	out = h.place(testCondition, h.order("cap-fok", YES, protocol.Buy, 60, 16, FOK))
	requireAccepted(t, out)
	if len(out.Intents) == 0 || len(out.Intents[0].Fills) != MaxFillsPerBatch {
		t.Fatalf("FOK at exact batch cap should fill 16 makers: %+v", out.Intents[0])
	}
}

func TestExpiredPositiveRestoreIsRejected(t *testing.T) {
	h := newTestHarness(t)
	requireAccepted(t, h.place(testCondition, h.order("m", YES, protocol.Sell, 50, 5, GTC)))
	deadline := h.at + 2
	taker := makePlace("t", "", YES, protocol.Buy, 60, 5, deadline, GTC)
	matched := h.place(testCondition, taker)
	requireAccepted(t, matched)
	h.advance(3)

	batchID := matched.Intents[0].BatchID
	rejected := h.settle(testCondition, batchID, protocol.Failed, fullRestores(h.e, batchID))
	requireRejected(t, rejected, RejectBadRestores)
	if len(rejected.Intents) != 0 || len(rejected.OrderUpdates) != 0 {
		t.Fatalf("ineligible restore mutated output state: %+v", rejected)
	}
	if _, stillInFlight := h.e.batches[batchID]; !stillInFlight {
		t.Fatalf("ineligible expired restore consumed batch")
	}

	// The batch remains settleable when the expired taker is explicitly closed
	// instead. Restoring only the maker cannot cross and therefore emits no
	// uncross intent.
	restores := []Restore{{OrderHash: "m", Shares: units(5)}, {OrderHash: "t", Shares: 0}}
	failed := h.settle(testCondition, batchID, protocol.Failed, restores)
	requireAccepted(t, failed)
	if len(failed.Intents) != 0 {
		t.Fatalf("maker-only restore unexpectedly uncrossed: %+v", failed.Intents)
	}
	restored := updateFor(t, failed, "m")
	if restored.UnmatchedShares != units(5) || !restored.InBook || restored.Frozen {
		t.Fatalf("eligible maker was not restored: %+v", restored)
	}
	closedTaker := updateFor(t, failed, "t")
	if closedTaker.UnmatchedShares != 0 || closedTaker.ClosedUnfilledShares != units(5) || !closedTaker.Closed {
		t.Fatalf("expired taker was not closed by zero restore: %+v", closedTaker)
	}
}

func TestOffbookTakerRestoreKeepsAcceptanceFIFO(t *testing.T) {
	h := newTestHarness(t)
	requireAccepted(t, h.place(testCondition, h.order("m", YES, protocol.Sell, 50, 5, GTC)))
	matched := h.place(testCondition, h.order("t", YES, protocol.Buy, 60, 5, GTC))
	requireAccepted(t, matched)
	// t was fully consumed and never visibly rested. b arrives later at the same
	// bid tick, so a writer-directed full restoration of t must still precede b.
	// The fully consumed maker is zero-restored in this fixture: restoring it too
	// would recreate the original cross and §13.1 would uncross it before the
	// later sell could observe t's reinserted FIFO position.
	requireAccepted(t, h.place(testCondition, h.order("b", YES, protocol.Buy, 60, 3, GTC)))
	restores := []Restore{{OrderHash: "m", Shares: 0}, {OrderHash: "t", Shares: units(5)}}
	failed := h.settle(testCondition, matched.Intents[0].BatchID, protocol.Failed, restores)
	requireAccepted(t, failed)
	if len(failed.Intents) != 0 {
		t.Fatalf("taker-only restore unexpectedly uncrossed: %+v", failed.Intents)
	}
	if update := updateFor(t, failed, "t"); !update.InBook || update.UnmatchedShares != units(5) {
		t.Fatalf("off-book taker was not restored into book: %+v", update)
	}
	sell := h.place(testCondition, h.order("s", YES, protocol.Sell, 60, 6, GTC))
	requireAccepted(t, sell)
	if len(sell.Intents[0].Fills) != 2 {
		t.Fatalf("fill count %d, want 2", len(sell.Intents[0].Fills))
	}
	requireFill(t, sell.Intents[0], 0, "t", units(5), 60, protocol.Complementary)
	requireFill(t, sell.Intents[0], 1, "b", units(1), 60, protocol.Complementary)
}

func TestSnapshotRestoreInFlightBatch(t *testing.T) {
	h := newTestHarness(t)
	requireAccepted(t, h.place(testCondition, h.order("m", YES, protocol.Sell, 50, 5, GTC)))
	matched := h.place(testCondition, h.order("t", YES, protocol.Buy, 60, 5, GTC))
	requireAccepted(t, matched)

	snapshot := h.e.Snapshot()
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	var decoded Snapshot
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal snapshot: %v", err)
	}
	restoredEngine, err := RestoreSnapshot(decoded)
	if err != nil {
		t.Fatalf("restore in-flight snapshot: %v", err)
	}
	if restoredEngine.StateHash() != h.e.StateHash() {
		t.Fatalf("restored snapshot hash mismatch:\nrestored %x\noriginal %x", restoredEngine.StateHash(), h.e.StateHash())
	}

	restores := fullRestores(h.e, matched.Intents[0].BatchID)
	originalOut := h.settle(testCondition, matched.Intents[0].BatchID, protocol.Failed, restores)
	// Full restoration recreates the original crossing pair, so this snapshot
	// comparison also covers deterministic reproduction of the settlement's
	// uncross intent rather than only the terminal accounting transfer.
	if len(originalOut.Intents) != 1 {
		t.Fatalf("full restore in snapshot fixture produced %d uncross intents, want 1", len(originalOut.Intents))
	}

	restoredHarness := &testHarness{t: t, e: restoredEngine, seq: h.seq - 1, at: h.at}
	restoredOut := restoredHarness.settle(testCondition, matched.Intents[0].BatchID, protocol.Failed, restores)
	if !reflect.DeepEqual(originalOut, restoredOut) {
		t.Fatalf("settlement output after snapshot restore mismatch\noriginal: %#v\nrestored: %#v", originalOut, restoredOut)
	}
	if restoredEngine.StateHash() != h.e.StateHash() {
		t.Fatalf("post-settlement hash mismatch after snapshot restore")
	}
}
