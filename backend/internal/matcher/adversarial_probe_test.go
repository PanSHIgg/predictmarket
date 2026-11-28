package matcher

import (
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	"predictmarket/internal/protocol"
)

// TestProbeFrozenFIFOABC exercises the exact priority case called out in the
// audit brief: A and B rest at one price, A is frozen by a partial fill, C
// arrives during the freeze, and A must still lead B and C after unfreezing.
func TestProbeFrozenFIFOABC(t *testing.T) {
	h := newTestHarness(t)
	requireAccepted(t, h.place(testCondition, h.order("probe-a", YES, protocol.Sell, 50, 5, GTC)))
	requireAccepted(t, h.place(testCondition, h.order("probe-b", YES, protocol.Sell, 50, 5, GTC)))

	first := h.place(testCondition, h.order("probe-t1", YES, protocol.Buy, 60, 2, GTC))
	requireAccepted(t, first)
	requireFill(t, first.Intents[0], 0, "probe-a", units(2), 50, protocol.Complementary)

	requireAccepted(t, h.place(testCondition, h.order("probe-c", YES, protocol.Sell, 50, 5, GTC)))
	confirmed := h.settle(testCondition, first.Intents[0].BatchID, protocol.Confirmed, nil)
	requireAccepted(t, confirmed)

	second := h.place(testCondition, h.order("probe-t2", YES, protocol.Buy, 60, 9, GTC))
	requireAccepted(t, second)
	if len(second.Intents[0].Fills) != 3 {
		t.Fatalf("fill count %d, want 3: %+v", len(second.Intents[0].Fills), second.Intents[0].Fills)
	}
	requireFill(t, second.Intents[0], 0, "probe-a", units(3), 50, protocol.Complementary)
	requireFill(t, second.Intents[0], 1, "probe-b", units(5), 50, protocol.Complementary)
	requireFill(t, second.Intents[0], 2, "probe-c", units(1), 50, protocol.Complementary)
}

// TestProbeReverseRestoredOffbookTakersKeepAcceptedSeq restores two never-
// resting takers in reverse batch-completion order. The later restoration of
// the earlier-accepted taker must still insert ahead of the later taker.
func TestProbeReverseRestoredOffbookTakersKeepAcceptedSeq(t *testing.T) {
	h := newTestHarness(t)
	requireAccepted(t, h.place(testCondition, h.order("probe-m1", YES, protocol.Sell, 50, 5, GTC)))
	first := h.place(testCondition, h.order("probe-t1", YES, protocol.Buy, 60, 5, GTC))
	requireAccepted(t, first)

	requireAccepted(t, h.place(testCondition, h.order("probe-m2", YES, protocol.Sell, 50, 5, GTC)))
	second := h.place(testCondition, h.order("probe-t2", YES, protocol.Buy, 60, 5, GTC))
	requireAccepted(t, second)

	requireAccepted(t, h.place(testCondition, h.order("probe-b", YES, protocol.Buy, 60, 3, GTC)))

	// Complete the later taker's batch first, then the earlier taker's batch.
	// Only the off-book takers receive positive restores. Their fully consumed
	// makers are zero-restored deliberately: restoring the makers too would
	// recreate each original cross and §13.1 would consume the restored takers
	// in uncross batches before their relative FIFO order could be observed.
	secondRestores := []Restore{{OrderHash: "probe-m2", Shares: 0}, {OrderHash: "probe-t2", Shares: units(5)}}
	failedSecond := h.settle(testCondition, second.Intents[0].BatchID, protocol.Failed, secondRestores)
	requireAccepted(t, failedSecond)
	if len(failedSecond.Intents) != 0 {
		t.Fatalf("taker-only second restore unexpectedly uncrossed: %+v", failedSecond.Intents)
	}
	firstRestores := []Restore{{OrderHash: "probe-m1", Shares: 0}, {OrderHash: "probe-t1", Shares: units(5)}}
	failedFirst := h.settle(testCondition, first.Intents[0].BatchID, protocol.Failed, firstRestores)
	requireAccepted(t, failedFirst)
	if len(failedFirst.Intents) != 0 {
		t.Fatalf("taker-only first restore unexpectedly uncrossed: %+v", failedFirst.Intents)
	}

	sell := h.place(testCondition, h.order("probe-sell", YES, protocol.Sell, 60, 11, GTC))
	requireAccepted(t, sell)
	if len(sell.Intents[0].Fills) != 3 {
		t.Fatalf("fill count %d, want 3: %+v", len(sell.Intents[0].Fills), sell.Intents[0].Fills)
	}
	requireFill(t, sell.Intents[0], 0, "probe-t1", units(5), 60, protocol.Complementary)
	requireFill(t, sell.Intents[0], 1, "probe-t2", units(5), 60, protocol.Complementary)
	requireFill(t, sell.Intents[0], 2, "probe-b", units(1), 60, protocol.Complementary)
}

// TestProbeSettlementFinalityUncrossesBook verifies the §13.1 remedy for the
// crossed-book hazard: when frozen liquidity reactivates opposite a later
// resting order, settlement finality itself resolves the cross. The later
// accepted order is the taker and execution uses the earlier maker's price.
func TestProbeSettlementFinalityUncrossesBook(t *testing.T) {
	h := newTestHarness(t)
	requireAccepted(t, h.place(testCondition, h.order("probe-ask", YES, protocol.Sell, 50, 10, GTC)))
	first := h.place(testCondition, h.order("probe-first-buy", YES, protocol.Buy, 60, 1, GTC))
	requireAccepted(t, first)

	// This bid cannot execute while the ask is frozen, even though it crosses it.
	requireAccepted(t, h.place(testCondition, h.order("probe-resting-buy", YES, protocol.Buy, 60, 5, GTC)))
	confirmed := h.settle(testCondition, first.Intents[0].BatchID, protocol.Confirmed, nil)
	requireAccepted(t, confirmed)
	if len(confirmed.Intents) != 1 {
		t.Fatalf("settlement uncross intent count %d, want 1: %+v", len(confirmed.Intents), confirmed.Intents)
	}
	uncross := confirmed.Intents[0]
	if uncross.BatchID != "batch-4" {
		t.Fatalf("uncross batch id %q, want first settlement-command batch batch-4", uncross.BatchID)
	}
	if uncross.Taker.OrderHash != "probe-resting-buy" {
		t.Fatalf("uncross taker %q, want later-accepted resting buy", uncross.Taker.OrderHash)
	}
	requireFill(t, uncross, 0, "probe-ask", units(5), 50, protocol.Complementary)
	requireDeltaLevel(t, confirmed, ASK, 50, units(4))
	requireDeltaLevel(t, confirmed, BID, 60, 0)

	ask := h.e.orders["probe-ask"]
	bid := h.e.orders["probe-resting-buy"]
	if ask.unmatched != units(4) || ask.pending != units(5) || !ask.frozen {
		t.Fatalf("uncross maker accounting mismatch: %+v", ask)
	}
	if bid.unmatched != 0 || bid.pending != units(5) || !bid.frozen {
		t.Fatalf("uncross taker accounting mismatch: %+v", bid)
	}
	if bestActiveOrder(h.e.books[testCondition], BID) != nil || bestActiveOrder(h.e.books[testCondition], ASK) != nil {
		t.Fatalf("uncross loop left active liquidity in a fully frozen two-order fixture")
	}
}

// TestProbeCappedTakerResidualUncrossesAfterFinality is the MaxFillsPerBatch
// instance of §13.1: the frozen residual left by a capped first batch becomes
// active again at confirmation and immediately continues against the 17th
// maker that was visible but could not fit in that first batch.
func TestProbeCappedTakerResidualUncrossesAfterFinality(t *testing.T) {
	h := newTestHarness(t)
	for i := 0; i < MaxFillsPerBatch+1; i++ {
		hash := fmt.Sprintf("probe-cap-m%02d", i)
		requireAccepted(t, h.place(testCondition, h.order(hash, YES, protocol.Sell, 50, 1, GTC)))
	}
	matched := h.place(testCondition, h.order("probe-cap-taker", YES, protocol.Buy, 60, 20, GTC))
	requireAccepted(t, matched)
	if len(matched.Intents[0].Fills) != MaxFillsPerBatch {
		t.Fatalf("setup fill count %d, want %d", len(matched.Intents[0].Fills), MaxFillsPerBatch)
	}
	confirmed := h.settle(testCondition, matched.Intents[0].BatchID, protocol.Confirmed, nil)
	requireAccepted(t, confirmed)
	if len(confirmed.Intents) != 1 {
		t.Fatalf("settlement uncross intent count %d, want 1: %+v", len(confirmed.Intents), confirmed.Intents)
	}
	uncross := confirmed.Intents[0]
	if uncross.BatchID != "batch-19" {
		t.Fatalf("uncross batch id %q, want batch-19", uncross.BatchID)
	}
	if uncross.Taker.OrderHash != "probe-cap-taker" {
		t.Fatalf("uncross taker %q, want capped residual", uncross.Taker.OrderHash)
	}
	requireFill(t, uncross, 0, "probe-cap-m16", units(1), 50, protocol.Complementary)

	residual := h.e.orders["probe-cap-taker"]
	seventeenth := h.e.orders["probe-cap-m16"]
	if residual.unmatched != units(3) || residual.pending != units(1) || !residual.frozen {
		t.Fatalf("capped residual did not continue through uncross: %+v", residual)
	}
	if seventeenth.unmatched != 0 || seventeenth.pending != units(1) || !seventeenth.frozen {
		t.Fatalf("17th maker uncross accounting mismatch: %+v", seventeenth)
	}
}

// TestProbeFOKPositiveRestoreRejected verifies the §13.3 eligibility boundary:
// immediate-close orders never become resting liquidity through a positive
// failure restore. The rejection is atomic and leaves the batch settleable.
func TestProbeFOKPositiveRestoreRejected(t *testing.T) {
	h := newTestHarness(t)
	requireAccepted(t, h.place(testCondition, h.order("probe-maker", YES, protocol.Sell, 50, 5, GTC)))
	matched := h.place(testCondition, h.order("probe-fok", YES, protocol.Buy, 60, 5, FOK))
	requireAccepted(t, matched)
	batchID := matched.Intents[0].BatchID

	rejected := h.settle(testCondition, batchID, protocol.Failed, fullRestores(h.e, batchID))
	requireRejected(t, rejected, RejectBadRestores)
	if len(rejected.Intents) != 0 || len(rejected.OrderUpdates) != 0 {
		t.Fatalf("ineligible FOK restore mutated the command output: %+v", rejected)
	}
	if _, stillInFlight := h.e.batches[batchID]; !stillInFlight {
		t.Fatalf("ineligible FOK restore consumed batch")
	}

	restores := []Restore{{OrderHash: "probe-maker", Shares: units(5)}, {OrderHash: "probe-fok", Shares: 0}}
	failed := h.settle(testCondition, batchID, protocol.Failed, restores)
	requireAccepted(t, failed)
	if len(failed.Intents) != 0 {
		t.Fatalf("maker-only restore unexpectedly uncrossed: %+v", failed.Intents)
	}
	if update := updateFor(t, failed, "probe-fok"); update.UnmatchedShares != 0 || update.ClosedUnfilledShares != units(5) || !update.Closed {
		t.Fatalf("zero-restored FOK terminal state mismatch: %+v", update)
	}
}

func TestProbeRestoreEligibilityBoundary(t *testing.T) {
	t.Run("canceled order positive restore is rejected", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("cancel-restore-maker", YES, protocol.Sell, 50, 5, GTC)))
		matched := h.place(testCondition, h.order("cancel-restore-taker", YES, protocol.Buy, 60, 5, GTC))
		requireAccepted(t, matched)
		requireAccepted(t, h.cancel(testCondition, "cancel-restore-maker"))

		batchID := matched.Intents[0].BatchID
		out := h.settle(testCondition, batchID, protocol.Failed, fullRestores(h.e, batchID))
		requireRejected(t, out, RejectBadRestores)
		if len(out.Intents) != 0 || len(out.OrderUpdates) != 0 {
			t.Fatalf("canceled positive restore mutated settlement output: %+v", out)
		}
		if _, stillInFlight := h.e.batches[batchID]; !stillInFlight {
			t.Fatalf("canceled positive restore consumed batch")
		}
	})

	t.Run("expired order positive restore is rejected at exact deadline boundary", func(t *testing.T) {
		h := newTestHarness(t)
		deadline := h.at + 2
		requireAccepted(t, h.place(testCondition, makePlace("expired-restore-maker", "", YES, protocol.Sell, 50, 5, deadline, GTC)))
		matched := h.place(testCondition, h.order("expired-restore-taker", YES, protocol.Buy, 60, 5, GTC))
		requireAccepted(t, matched)
		h.advance(2)

		batchID := matched.Intents[0].BatchID
		out := h.settle(testCondition, batchID, protocol.Failed, fullRestores(h.e, batchID))
		requireRejected(t, out, RejectBadRestores)
		if len(out.Intents) != 0 || len(out.OrderUpdates) != 0 {
			t.Fatalf("expired positive restore mutated settlement output: %+v", out)
		}
		if _, stillInFlight := h.e.batches[batchID]; !stillInFlight {
			t.Fatalf("expired positive restore consumed batch")
		}
	})

	t.Run("FAK positive restore is rejected", func(t *testing.T) {
		h := newTestHarness(t)
		requireAccepted(t, h.place(testCondition, h.order("fak-restore-maker", YES, protocol.Sell, 50, 5, GTC)))
		matched := h.place(testCondition, h.order("fak-restore-taker", YES, protocol.Buy, 60, 5, FAK))
		requireAccepted(t, matched)

		batchID := matched.Intents[0].BatchID
		out := h.settle(testCondition, batchID, protocol.Failed, fullRestores(h.e, batchID))
		requireRejected(t, out, RejectBadRestores)
		if _, stillInFlight := h.e.batches[batchID]; !stillInFlight {
			t.Fatalf("FAK positive restore consumed batch")
		}
	})

	t.Run("unexpired GTD positive restore is allowed", func(t *testing.T) {
		h := newTestHarness(t)
		deadline := h.at + 20
		requireAccepted(t, h.place(testCondition, makePlace("gtd-restore-maker", "", YES, protocol.Sell, 50, 5, deadline, GTD)))
		matched := h.place(testCondition, h.order("gtd-restore-taker", YES, protocol.Buy, 60, 5, GTC))
		requireAccepted(t, matched)
		h.advance(5)

		// Restore only the GTD maker so the acceptance check is not obscured by
		// the uncross that restoring both sides of the original cross would cause.
		restores := []Restore{{OrderHash: "gtd-restore-maker", Shares: units(5)}, {OrderHash: "gtd-restore-taker", Shares: 0}}
		batchID := matched.Intents[0].BatchID
		out := h.settle(testCondition, batchID, protocol.Failed, restores)
		requireAccepted(t, out)
		if len(out.Intents) != 0 {
			t.Fatalf("GTD-only restore unexpectedly uncrossed: %+v", out.Intents)
		}
		update := updateFor(t, out, "gtd-restore-maker")
		if update.UnmatchedShares != units(5) || !update.InBook || update.Frozen || update.Closed {
			t.Fatalf("unexpired GTD positive restore was not accepted: %+v", update)
		}
	})
}

// TestProbeExpiredPlaceholderPositiveRestoreRejected covers the brittle
// lazy-expiry placeholder path under §13.3: once the settlement timestamp has
// reached the maker deadline, even a zero-share in-flight placeholder cannot
// be revived with a positive restore. Rejection must not consume the batch.
func TestProbeExpiredPlaceholderPositiveRestoreRejected(t *testing.T) {
	h := newTestHarness(t)
	deadline := h.at + 2
	requireAccepted(t, h.place(testCondition, makePlace("probe-ph-maker", "", YES, protocol.Sell, 50, 5, deadline, GTC)))
	matched := h.place(testCondition, h.order("probe-ph-taker", YES, protocol.Buy, 60, 5, GTC))
	requireAccepted(t, matched)

	// Cross the maker deadline while it is an unmatched=0,pending>0 placeholder.
	h.advance(3)
	crossed := h.expire(testCondition)
	requireAccepted(t, crossed)
	if hasUpdate(crossed, "probe-ph-maker") {
		t.Fatalf("zero-share placeholder should not have an expiry accounting update: %+v", crossed.OrderUpdates)
	}

	batchID := matched.Intents[0].BatchID
	rejected := h.settle(testCondition, batchID, protocol.Failed, fullRestores(h.e, batchID))
	requireRejected(t, rejected, RejectBadRestores)
	if len(rejected.Intents) != 0 || len(rejected.OrderUpdates) != 0 {
		t.Fatalf("expired placeholder restore mutated the output: %+v", rejected)
	}
	if _, stillInFlight := h.e.batches[batchID]; !stillInFlight {
		t.Fatalf("expired placeholder restore consumed batch")
	}

	// Closing the expired placeholder while restoring the still-eligible taker
	// is valid. With the maker closed there is no opposing side left to uncross.
	restores := []Restore{{OrderHash: "probe-ph-maker", Shares: 0}, {OrderHash: "probe-ph-taker", Shares: units(5)}}
	failed := h.settle(testCondition, batchID, protocol.Failed, restores)
	requireAccepted(t, failed)
	if len(failed.Intents) != 0 {
		t.Fatalf("taker-only restore unexpectedly uncrossed: %+v", failed.Intents)
	}
	if final := updateFor(t, failed, "probe-ph-maker"); final.UnmatchedShares != 0 || final.ClosedUnfilledShares != units(5) || !final.Closed {
		t.Fatalf("expired placeholder zero-restore terminal state mismatch: %+v", final)
	}
}

// TestProbeAggregateDepthExactAfterLargeExpiry exercises cap-scale maximal
// liquidity without crossing the admission cap: once the short-lived maximal
// orders expire, exact incremental accounting must reconstruct the surviving
// order's full depth.
func TestProbeAggregateDepthExactAfterLargeExpiry(t *testing.T) {
	h := newTestHarness(t)
	shortDeadline := h.at + 1
	maxOrders := int(MaxLevelShares / MaxOrderShares)
	for i := 0; i < maxOrders; i++ {
		deadline := shortDeadline
		if i == maxOrders-1 {
			deadline = h.at + 10_000
		}
		hash := fmt.Sprintf("probe-depth-%04d", i)
		p := probeMakeContractConsistentPlace(hash, "", YES, protocol.Sell, 50, MaxOrderShares/SizeStep, deadline, GTC)
		requireAccepted(t, h.place(testCondition, p))
	}
	level := h.e.books[testCondition].level(ASK, 50)

	h.advance(1)
	expired := h.expire(testCondition)
	requireAccepted(t, expired)
	if level.unmatched != MaxOrderShares || level.activeUnmatched != MaxOrderShares {
		t.Fatalf("post-expiry aggregates are not exact: unmatched=%d active=%d, want %d", level.unmatched, level.activeUnmatched, MaxOrderShares)
	}

	out := h.place(testCondition, h.order("probe-overflow-taker", YES, protocol.Buy, 50, 1, GTC))
	requireAccepted(t, out)
	if len(out.Intents) != 1 || len(out.Intents[0].Fills) != 1 {
		t.Fatalf("active queue liquidity was hidden by the aggregate; intents=%+v (level unmatched=%d active=%d)", out.Intents, level.unmatched, level.activeUnmatched)
	}
	requireFill(t, out.Intents[0], 0, fmt.Sprintf("probe-depth-%04d", maxOrders-1), units(1), 50, protocol.Complementary)
}

// TestProbeBookDeltaNeverNegativeAtInt64Boundary replays the OPEN-3 audit
// input: same-level maximum-size orders eventually wrap the exact int64 depth
// aggregate. The fixed engine must reject admissions at its level cap before
// any negative aggregate can be published. Until that cap exists, the 9,224th
// order publishes a negative depth and this test fails.
func TestProbeBookDeltaNeverNegativeAtInt64Boundary(t *testing.T) {
	h := newTestHarness(t)
	deadline := h.at + 10_000
	for i := 0; i < 10_000; i++ {
		hash := fmt.Sprintf("probe-open3-depth-%04d", i)
		p := probeMakeContractConsistentPlace(hash, "", YES, protocol.Sell, 50, MaxOrderShares/SizeStep, deadline, GTC)
		out := h.place(testCondition, p)
		if out.Rejected != "" {
			if out.Rejected != RejectLevelFull {
				t.Fatalf("depth insertion %d rejected with %q, want %s", i, out.Rejected, RejectLevelFull)
			}
			return
		}
		if out.Delta == nil {
			t.Fatalf("depth insertion %d emitted no book delta", i)
		}
		var published int64
		found := false
		for _, change := range out.Delta.Changes {
			if change.Side == ASK.String() && change.Tick == 50 {
				parsed, err := strconv.ParseInt(change.Shares, 10, 64)
				if err != nil {
					t.Fatalf("depth insertion %d published non-numeric depth %q: %v", i, change.Shares, err)
				}
				published = parsed
				found = true
			}
		}
		if !found {
			t.Fatalf("depth insertion %d omitted ASK/50 from delta: %+v", i, out.Delta.Changes)
		}
		if published < 0 {
			t.Fatalf("depth insertion %d published negative depth %d while liquidity is present", i, published)
		}
	}
	t.Fatalf("10,000 maximum-size same-level orders were all admitted without a level-cap rejection")
}

// TestProbeLevelDepthCapAdmissionBoundary pins the intended anti-abuse cap:
// 1,024 maximum-sized orders fit exactly at one level, while the next order is
// an atomic admission rejection that consumes neither the hash nor bookSeq.
func TestProbeLevelDepthCapAdmissionBoundary(t *testing.T) {
	capMaxOrderEquivalents := int(MaxLevelShares / MaxOrderShares)
	h := newTestHarness(t)
	deadline := h.at + 10_000
	for i := 0; i < capMaxOrderEquivalents; i++ {
		hash := fmt.Sprintf("probe-open3-fit-%04d", i)
		p := probeMakeContractConsistentPlace(hash, "", YES, protocol.Sell, 50, MaxOrderShares/SizeStep, deadline, GTC)
		out := h.place(testCondition, p)
		requireAccepted(t, out)
		requireDeltaLevel(t, out, ASK, 50, int64(i+1)*MaxOrderShares)
	}

	book := h.e.books[testCondition]
	level := book.level(ASK, 50)
	wantDepth := int64(capMaxOrderEquivalents) * MaxOrderShares
	if level.unmatched != wantDepth || level.activeUnmatched != wantDepth {
		t.Fatalf("cap boundary depth mismatch: unmatched=%d active=%d, want %d", level.unmatched, level.activeUnmatched, wantDepth)
	}
	bookSeqBefore := book.bookSeq
	out := h.place(testCondition, probeMakeContractConsistentPlace("probe-open3-overflow", "", YES, protocol.Sell, 50, MaxOrderShares/SizeStep, deadline, GTC))
	requireRejected(t, out, RejectLevelFull)
	if out.Delta != nil || len(out.Intents) != 0 || len(out.OrderUpdates) != 0 {
		t.Fatalf("level-cap rejection was not atomic: %+v", out)
	}
	if book.bookSeq != bookSeqBefore || level.unmatched != wantDepth || level.activeUnmatched != wantDepth {
		t.Fatalf("level-cap rejection mutated book state: seq=%d want=%d depth=%d active=%d", book.bookSeq, bookSeqBefore, level.unmatched, level.activeUnmatched)
	}
	if _, exists := h.e.orders["probe-open3-overflow"]; exists {
		t.Fatalf("level-cap rejection consumed the order hash")
	}
}

// probeFreezeYESBidsNearCap constructs a reachable bid level whose depth is
// almost entirely frozen. Each maximal bid is partially matched for one share
// step and therefore remains in the queue as frozen residual depth. Because the
// older bids are frozen, a later ask can rest across them without matching;
// this is the reachable state needed to test residual admission at a full side.
// The returned value is the exact free capacity left at BID/60.
func probeFreezeYESBidsNearCap(t *testing.T, h *testHarness, prefix string) int64 {
	t.Helper()
	maxOrders := int(MaxLevelShares / MaxOrderShares)
	for i := 0; i < maxOrders; i++ {
		bidHash := fmt.Sprintf("%s-bid-%04d", prefix, i)
		requireAccepted(t, h.place(testCondition, probeMakeContractConsistentPlace(bidHash, "", YES, protocol.Buy, 60, MaxOrderShares/SizeStep, h.at+10_000, GTC)))
		askHash := fmt.Sprintf("%s-freeze-%04d", prefix, i)
		matched := h.place(testCondition, probeMakeContractConsistentPlace(askHash, "", YES, protocol.Sell, 50, 1, h.at+10_000, GTC))
		requireAccepted(t, matched)
		requireFill(t, matched.Intents[0], 0, bidHash, units(1), 60, protocol.Complementary)
	}
	level := h.e.books[testCondition].level(BID, 60)
	freeCapacity := MaxLevelShares - level.unmatched
	wantFree := int64(maxOrders) * SizeStep
	if freeCapacity != wantFree || level.activeUnmatched != 0 {
		t.Fatalf("frozen near-cap fixture mismatch: depth=%d free=%d active=%d, want free=%d active=0", level.unmatched, freeCapacity, level.activeUnmatched, wantFree)
	}
	return freeCapacity
}

func TestProbeLevelCapUsesExactRestingResidual(t *testing.T) {
	t.Run("fully consumed taker does not consume level capacity", func(t *testing.T) {
		h := newTestHarness(t)
		probeFreezeYESBidsNearCap(t, h, "probe-open3-full")
		requireAccepted(t, h.place(testCondition, probeMakeContractConsistentPlace("probe-open3-full-ask", "", YES, protocol.Sell, 50, MaxOrderShares/SizeStep, h.at+10_000, GTC)))

		out := h.place(testCondition, probeMakeContractConsistentPlace("probe-open3-full-taker", "", YES, protocol.Buy, 60, MaxOrderShares/SizeStep, h.at+10_000, GTC))
		requireAccepted(t, out)
		requireFill(t, out.Intents[0], 0, "probe-open3-full-ask", MaxOrderShares, 50, protocol.Complementary)
		for _, change := range out.Delta.Changes {
			if change.Side == BID.String() && change.Tick == 60 {
				t.Fatalf("fully consumed taker touched the nearly full bid level: %+v", out.Delta.Changes)
			}
		}
		if update := updateFor(t, out, "probe-open3-full-taker"); update.InBook || update.UnmatchedShares != 0 {
			t.Fatalf("fully consumed taker unexpectedly rests: %+v", update)
		}
	})

	t.Run("exact partial residual fits even when full signed size would not", func(t *testing.T) {
		h := newTestHarness(t)
		freeCapacity := probeFreezeYESBidsNearCap(t, h, "probe-open3-part")
		matchedShares := MaxOrderShares - freeCapacity
		requireAccepted(t, h.place(testCondition, probeMakeContractConsistentPlace("probe-open3-part-ask", "", YES, protocol.Sell, 50, matchedShares/SizeStep, h.at+10_000, GTC)))

		out := h.place(testCondition, probeMakeContractConsistentPlace("probe-open3-part-taker", "", YES, protocol.Buy, 60, MaxOrderShares/SizeStep, h.at+10_000, GTC))
		requireAccepted(t, out)
		requireFill(t, out.Intents[0], 0, "probe-open3-part-ask", matchedShares, 50, protocol.Complementary)
		requireDeltaLevel(t, out, BID, 60, MaxLevelShares)
		update := updateFor(t, out, "probe-open3-part-taker")
		if !update.InBook || !update.Frozen || update.UnmatchedShares != freeCapacity {
			t.Fatalf("exact residual did not rest frozen at the cap boundary: %+v (free=%d)", update, freeCapacity)
		}
	})

	t.Run("over-cap residual rejection is atomic before matching commits", func(t *testing.T) {
		h := newTestHarness(t)
		probeFreezeYESBidsNearCap(t, h, "probe-open3-atomic")
		requireAccepted(t, h.place(testCondition, h.order("probe-open3-atomic-ask", YES, protocol.Sell, 50, 1, GTC)))
		book := h.e.books[testCondition]
		bookSeqBefore := book.bookSeq

		out := h.place(testCondition, probeMakeContractConsistentPlace("probe-open3-atomic-taker", "", YES, protocol.Buy, 60, MaxOrderShares/SizeStep, h.at+10_000, GTC))
		requireRejected(t, out, RejectLevelFull)
		if out.Delta != nil || len(out.Intents) != 0 || len(out.OrderUpdates) != 0 {
			t.Fatalf("over-cap residual rejection was not atomic: %+v", out)
		}
		if _, exists := h.e.orders["probe-open3-atomic-taker"]; exists {
			t.Fatalf("over-cap residual rejection consumed the taker hash")
		}
		ask := h.e.orders["probe-open3-atomic-ask"]
		if ask.unmatched != units(1) || ask.pending != 0 || book.bookSeq != bookSeqBefore {
			t.Fatalf("rejected matching simulation touched maker or book state: ask=%+v seq=%d want=%d", ask, book.bookSeq, bookSeqBefore)
		}
	})
}

func TestProbePositiveRestoreCannotBypassLevelCap(t *testing.T) {
	h := newTestHarness(t)
	freeCapacity := probeFreezeYESBidsNearCap(t, h, "probe-open3-restore")
	requireAccepted(t, h.place(testCondition, probeMakeContractConsistentPlace("probe-open3-restore-ask", "", YES, protocol.Sell, 50, MaxOrderShares/SizeStep, h.at+10_000, GTC)))
	matched := h.place(testCondition, probeMakeContractConsistentPlace("probe-open3-restore-taker", "", YES, protocol.Buy, 60, MaxOrderShares/SizeStep, h.at+10_000, GTC))
	requireAccepted(t, matched)
	batchID := matched.Intents[0].BatchID
	restores := []Restore{
		{OrderHash: "probe-open3-restore-ask", Shares: 0},
		{OrderHash: "probe-open3-restore-taker", Shares: MaxOrderShares},
	}

	rejected := h.settle(testCondition, batchID, protocol.Failed, restores)
	requireRejected(t, rejected, RejectBadRestores)
	if rejected.Delta != nil || len(rejected.Intents) != 0 || len(rejected.OrderUpdates) != 0 {
		t.Fatalf("over-cap restore mutated settlement output: %+v", rejected)
	}
	if _, stillInFlight := h.e.batches[batchID]; !stillInFlight {
		t.Fatalf("over-cap restore consumed batch")
	}

	cancel := h.cancel(testCondition, "probe-open3-restore-bid-0000")
	requireAccepted(t, cancel)
	afterCancel := MaxLevelShares - freeCapacity - (MaxOrderShares - SizeStep)
	requireDeltaLevel(t, cancel, BID, 60, afterCancel)
	failed := h.settle(testCondition, batchID, protocol.Failed, restores)
	requireAccepted(t, failed)
	if len(failed.Intents) != 0 {
		t.Fatalf("taker-only restore unexpectedly uncrossed: %+v", failed.Intents)
	}
	requireDeltaLevel(t, failed, BID, 60, afterCancel+MaxOrderShares)
	if update := updateFor(t, failed, "probe-open3-restore-taker"); !update.InBook || update.UnmatchedShares != MaxOrderShares {
		t.Fatalf("restored taker did not enter the freed level capacity: %+v", update)
	}
}

func TestProbeCumulativePositiveRestoresCannotBypassLevelCap(t *testing.T) {
	h := newTestHarness(t)
	halfUnits := (MaxOrderShares / 2) / SizeStep
	quarterUnits := (MaxOrderShares / 4) / SizeStep
	requireAccepted(t, h.place(testCondition, probeMakeContractConsistentPlace("probe-open3-cum-m1", "", YES, protocol.Sell, 50, halfUnits, h.at+10_000, GTC)))
	requireAccepted(t, h.place(testCondition, probeMakeContractConsistentPlace("probe-open3-cum-m2", "", YES, protocol.Sell, 50, halfUnits, h.at+10_000, GTC)))
	matched := h.place(testCondition, probeMakeContractConsistentPlace("probe-open3-cum-taker", "", YES, protocol.Buy, 60, MaxOrderShares/SizeStep, h.at+10_000, GTC))
	requireAccepted(t, matched)
	requireFill(t, matched.Intents[0], 0, "probe-open3-cum-m1", MaxOrderShares/2, 50, protocol.Complementary)
	requireFill(t, matched.Intents[0], 1, "probe-open3-cum-m2", MaxOrderShares/2, 50, protocol.Complementary)
	batchID := matched.Intents[0].BatchID

	maxOrders := int(MaxLevelShares / MaxOrderShares)
	for i := 0; i < maxOrders-1; i++ {
		hash := fmt.Sprintf("probe-open3-cum-fill-%04d", i)
		p := probeMakeContractConsistentPlace(hash, "", YES, protocol.Sell, 50, MaxOrderShares/SizeStep, h.at+10_000, GTC)
		requireAccepted(t, h.place(testCondition, p))
	}
	requireAccepted(t, h.place(testCondition, probeMakeContractConsistentPlace("probe-open3-cum-fill-quarter", "", YES, protocol.Sell, 50, quarterUnits, h.at+10_000, GTC)))
	freeCapacity := MaxLevelShares - h.e.books[testCondition].level(ASK, 50).unmatched
	if freeCapacity != 3*(MaxOrderShares/4) {
		t.Fatalf("fixture free capacity %d, want %d", freeCapacity, 3*(MaxOrderShares/4))
	}

	restores := []Restore{
		{OrderHash: "probe-open3-cum-m1", Shares: MaxOrderShares / 2},
		{OrderHash: "probe-open3-cum-m2", Shares: MaxOrderShares / 2},
		{OrderHash: "probe-open3-cum-taker", Shares: 0},
	}
	rejected := h.settle(testCondition, batchID, protocol.Failed, restores)
	requireRejected(t, rejected, RejectBadRestores)
	if _, stillInFlight := h.e.batches[batchID]; !stillInFlight {
		t.Fatalf("cumulatively over-cap restore consumed batch")
	}

	requireAccepted(t, h.cancel(testCondition, "probe-open3-cum-fill-0000"))
	failed := h.settle(testCondition, batchID, protocol.Failed, restores)
	requireAccepted(t, failed)
	if len(failed.Intents) != 0 {
		t.Fatalf("maker-only cumulative restores unexpectedly uncrossed: %+v", failed.Intents)
	}
	requireDeltaLevel(t, failed, ASK, 50, MaxLevelShares-3*(MaxOrderShares/4))
}

func TestProbeSnapshotRestoreLevelCapBoundary(t *testing.T) {
	buildSnapshot := func(orderCount int) Snapshot {
		hashes := make([]string, 0, orderCount)
		orders := make([]OrderSnapshot, 0, orderCount)
		for i := 0; i < orderCount; i++ {
			hash := fmt.Sprintf("probe-open3-snapshot-%04d", i)
			hashes = append(hashes, hash)
			orders = append(orders, OrderSnapshot{
				OrderHash:       hash,
				ConditionID:     testCondition,
				Maker:           "probe-snapshot-maker",
				Token:           YES,
				Side:            protocol.Sell,
				Tick:            50,
				Shares:          MaxOrderShares,
				DeadlineUnix:    2_000,
				TimeInForce:     GTC,
				AcceptedSeq:     uint64(i + 1),
				UnmatchedShares: MaxOrderShares,
				InBook:          true,
			})
		}
		return Snapshot{
			Version:    SnapshotVersion,
			LastSeq:    uint64(orderCount),
			LastAtUnix: 1_000,
			Markets:    []string{testCondition},
			Books: []BookSnapshot{{
				ConditionID: testCondition,
				BookSeq:     1,
				Orders:      orders,
				Levels: []LevelSnapshot{{
					Side:        ASK,
					Tick:        50,
					OrderHashes: hashes,
				}},
			}},
			SeenOrderHashes: hashes,
		}
	}

	capOrders := int(MaxLevelShares / MaxOrderShares)
	if _, err := RestoreSnapshot(buildSnapshot(capOrders)); err != nil {
		t.Fatalf("exact-cap snapshot rejected: %v", err)
	}
	_, err := RestoreSnapshot(buildSnapshot(capOrders + 1))
	if err == nil {
		t.Fatalf("over-cap snapshot was restored")
	}
	if !strings.Contains(err.Error(), "aggregate depth cap") {
		t.Fatalf("over-cap snapshot error %q, want aggregate depth cap", err)
	}
}

// TestProbeUncrossTakerOutsideSettledBatchGetsOrderUpdate covers the uncross
// output contract for a taker that was only a resting order during the batch
// being resolved. Unlike a PLACE taker, it has not otherwise been touched in
// this command, so omitting its update leaves writers with stale accounting.
func TestProbeUncrossTakerOutsideSettledBatchGetsOrderUpdate(t *testing.T) {
	h := newTestHarness(t)
	requireAccepted(t, h.place(testCondition, h.order("probe-update-ask", YES, protocol.Sell, 50, 10, GTC)))
	first := h.place(testCondition, h.order("probe-update-first-buy", YES, protocol.Buy, 60, 1, GTC))
	requireAccepted(t, first)

	// This bid rests only because the ask is frozen. It is not a participant in
	// first's batch, but settlement finality later selects it as the uncross taker.
	requireAccepted(t, h.place(testCondition, h.order("probe-update-resting-buy", YES, protocol.Buy, 60, 5, GTC)))
	confirmed := h.settle(testCondition, first.Intents[0].BatchID, protocol.Confirmed, nil)
	requireAccepted(t, confirmed)
	if len(confirmed.Intents) != 1 {
		t.Fatalf("uncross intent count %d, want 1: %+v", len(confirmed.Intents), confirmed.Intents)
	}
	uncross := confirmed.Intents[0]
	if uncross.Taker.OrderHash != "probe-update-resting-buy" {
		t.Fatalf("uncross taker %q, want probe-update-resting-buy", uncross.Taker.OrderHash)
	}
	requireFill(t, uncross, 0, "probe-update-ask", units(5), 50, protocol.Complementary)

	// The maker was already covered before the fix. The regression is the new
	// taker's complete post-uncross custody and freeze state.
	makerUpdate := updateFor(t, confirmed, "probe-update-ask")
	if makerUpdate.UnmatchedShares != units(4) || makerUpdate.PendingShares != units(5) || !makerUpdate.Frozen {
		t.Fatalf("uncross maker update mismatch: %+v", makerUpdate)
	}
	takerUpdate := updateFor(t, confirmed, "probe-update-resting-buy")
	if takerUpdate.UnmatchedShares != 0 || takerUpdate.PendingShares != units(5) || !takerUpdate.Frozen || !takerUpdate.InBook || takerUpdate.Closed {
		t.Fatalf("uncross taker update mismatch: %+v", takerUpdate)
	}
}

// TestProbeDepthCapExpiryReplayConsistency drives a level close to the
// admission cap, then expires all maximal liquidity while one small order
// survives. Internal depth must return to the exact surviving sum, the
// surviving active-queue order must remain matchable, and restoring a snapshot
// must not change the next command's output.
func TestProbeDepthCapExpiryReplayConsistency(t *testing.T) {
	h := newTestHarness(t)
	requireAccepted(t, h.place(testCondition, h.order("probe-depth-survivor", YES, protocol.Sell, 50, 1, GTC)))

	shortDeadline := h.at + 1
	expiringOrders := int(MaxLevelShares/MaxOrderShares) - 1
	for i := 0; i < expiringOrders; i++ {
		hash := fmt.Sprintf("probe-depth-hot-%04d", i)
		p := probeMakeContractConsistentPlace(hash, "", YES, protocol.Sell, 50, MaxOrderShares/SizeStep, shortDeadline, GTC)
		requireAccepted(t, h.place(testCondition, p))
	}

	h.advance(1)
	expired := h.expire(testCondition)
	requireAccepted(t, expired)

	level := h.e.books[testCondition].level(ASK, 50)
	exactRemaining := units(1)
	if level.unmatched != exactRemaining {
		t.Errorf("post-expiry displayed depth %d, want exact surviving depth %d", level.unmatched, exactRemaining)
	}
	if level.activeUnmatched != exactRemaining {
		t.Errorf("post-expiry active depth %d, want exact surviving depth %d", level.activeUnmatched, exactRemaining)
	}
	front := level.activeQueue.Front()
	if front == nil || front.Value.(*orderState).orderHash != "probe-depth-survivor" {
		t.Fatalf("active queue lost the surviving order: front=%v", front)
	}

	snapshot := h.e.Snapshot()
	restoredEngine, err := RestoreSnapshot(snapshot)
	if err != nil {
		t.Fatalf("restore near-cap-depth snapshot: %v", err)
	}

	cmd := h.nextCommand(testCondition, protocol.PlaceCommand)
	cmd.Place = h.order("probe-depth-replay-taker", YES, protocol.Buy, 50, 1, GTC)
	liveOut := h.apply(cmd)
	restoredOut, err := restoredEngine.Apply(cmd)
	if err != nil {
		t.Fatalf("restored engine apply replay probe: %v", err)
	}
	requireAccepted(t, liveOut)
	requireAccepted(t, restoredOut)

	matchMaker := func(out Output) string {
		if len(out.Intents) != 1 || len(out.Intents[0].Fills) != 1 {
			return ""
		}
		return out.Intents[0].Fills[0].Maker.OrderHash
	}
	if got := matchMaker(liveOut); got != "probe-depth-survivor" {
		t.Errorf("live engine did not match the active survivor after near-cap expiry; maker=%q intents=%+v depth=%s active=%s", got, liveOut.Intents, fmt.Sprint(level.unmatched), fmt.Sprint(level.activeUnmatched))
	}
	if got := matchMaker(restoredOut); got != "probe-depth-survivor" {
		t.Errorf("restored engine did not match the active survivor; maker=%q intents=%+v", got, restoredOut.Intents)
	}
	if !reflect.DeepEqual(liveOut, restoredOut) {
		t.Errorf("live and snapshot-replay outputs differ\nlive:     %#v\nrestored: %#v", liveOut, restoredOut)
	}
}

// probeMakeContractConsistentPlace deliberately uses the shared fixture
// constructor. The adversarial replay validates every signed payload it emits,
// so regressions in makePlace's contract amount ratio are caught here as well.
func probeMakeContractConsistentPlace(hash, maker string, token TokenSide, side protocol.Side, tick uint8, shareUnits int64, deadline int64, tif TIF) *PlaceOrder {
	return makePlace(hash, maker, token, side, tick, shareUnits, deadline, tif)
}

type probeReplayBatch struct {
	conditionID  string
	participants map[string]int64
}

type probeSettlementParticipantWitness struct {
	pre     orderState
	inBatch int64
	restore int64
}

type probeSettlementWitness struct {
	status       protocol.SettlementStatus
	participants map[string]probeSettlementParticipantWitness
}

// TestProbeAdversarialReplayWithPositiveRestores broadens the checked-in
// replay generator in three ways: immediate-or-cancel orders can receive
// positive restores, very short deadlines make expired-restoration paths common,
// and boundary ticks 1/99 are exercised in all four token/side combinations.
// Every emitted intent is also checked against the contract's price constraints
// using the writer-normalized order inputs as the trusted limit source.
func TestProbeAdversarialReplayWithPositiveRestores(t *testing.T) {
	for _, seed := range []int64{0xad001, 0xad002} {
		t.Run(fmt.Sprintf("seed-%x", seed), func(t *testing.T) {
			conditions := []string{"probe-replay-a", "probe-replay-b"}
			e := NewEngine(conditions...)
			initial := e.Snapshot()
			rng := rand.New(rand.NewSource(seed))
			at := int64(10_000)
			var seq uint64
			var orderCounter int

			commands := make([]Command, 0, 1_500)
			outputs := make([]Output, 0, 1_500)
			orderInputs := make(map[string]*PlaceOrder)
			orderConditions := make(map[string]string)
			orderHashes := make([]string, 0, 1_500)
			batches := make(map[string]*probeReplayBatch)
			batchIDs := make([]string, 0, 32)
			positiveRestores := 0
			uncrossCommands := 0
			uncrossIntents := 0

			apply := func(cmd Command) Output {
				t.Helper()
				depthBefore, seqBefore := probeDepthAndSeqState(e)
				var predicted []probePredictedFill
				var predictedTotal int64
				if cmd.Kind == protocol.PlaceCommand && cmd.Place != nil {
					predicted, predictedTotal = probePredictFillsFromMainQueue(e.books[cmd.ConditionID], cmd.Place, cmd.AtUnix)
				}
				settlementWitness := probeCaptureSettlementWitness(e, cmd)
				out, err := e.Apply(cmd)
				if err != nil {
					t.Fatalf("adversarial command seq %d kind %s returned error: %v", cmd.Seq, cmd.Kind, err)
				}
				if cmd.Kind == protocol.PlaceCommand && cmd.Place != nil && (out.Rejected == "" || out.Rejected == RejectFOKUnfilled) {
					probeValidatePredictedFills(t, cmd.Place, out, predicted, predictedTotal)
				}
				if out.Rejected == "" {
					probeValidateSettlementTransition(t, e, cmd, out, settlementWitness)
				}
				depthAfter, seqAfter := probeDepthAndSeqState(e)
				probeValidateBookDeltaSemantics(t, e, cmd, out, depthBefore, depthAfter, seqBefore, seqAfter)
				commands = append(commands, cmd)
				outputs = append(outputs, out)
				if cmd.Kind == protocol.SettlementCommand && len(out.Intents) != 0 {
					uncrossCommands++
					uncrossIntents += len(out.Intents)
				}
				probeValidateIntentAgainstInputs(t, out, orderInputs)
				if len(commands)%20 == 0 {
					assertEngineInvariants(t, e)
				}
				for _, intent := range out.Intents {
					participants := make(map[string]int64, len(intent.Fills)+1)
					var takerPending int64
					for _, fill := range intent.Fills {
						shares, err := strconv.ParseInt(fill.Shares, 10, 64)
						if err != nil {
							t.Fatalf("bad fill shares %q: %v", fill.Shares, err)
						}
						participants[fill.Maker.OrderHash] += shares
						takerPending += shares
					}
					participants[intent.Taker.OrderHash] = takerPending
					batches[intent.BatchID] = &probeReplayBatch{conditionID: intent.ConditionID, participants: participants}
					batchIDs = append(batchIDs, intent.BatchID)
				}
				return out
			}

			nextBase := func(conditionID string, kind protocol.CommandKind) Command {
				seq++
				return Command{Seq: seq, AtUnix: at, ConditionID: conditionID, Kind: kind}
			}
			advanceMaybe := func() {
				if rng.Intn(100) < 35 {
					at += int64(rng.Intn(3))
				}
			}
			randomCondition := func() string { return conditions[rng.Intn(len(conditions))] }

			place := func() {
				advanceMaybe()
				conditionID := randomCondition()
				token := YES
				if rng.Intn(2) == 1 {
					token = NO
				}
				side := protocol.Buy
				if rng.Intn(2) == 1 {
					side = protocol.Sell
				}
				var tick uint8
				switch roll := rng.Intn(100); {
				case roll < 12:
					tick = 1
				case roll < 24:
					tick = 99
				case roll < 78:
					tick = uint8(35 + rng.Intn(31))
				default:
					tick = uint8(1 + rng.Intn(99))
				}
				shareUnits := int64(1 + rng.Intn(8))
				tif := []TIF{GTC, GTD, FAK, FOK}[rng.Intn(4)]
				lifetime := int64(1 + rng.Intn(12))
				if rng.Intn(100) < 35 {
					lifetime += 500
				}
				orderCounter++
				hash := fmt.Sprintf("probe-r%x-%05d", seed, orderCounter)
				maker := fmt.Sprintf("probe-acct-%02d", rng.Intn(10))
				p := probeMakeContractConsistentPlace(hash, maker, token, side, tick, shareUnits, at+lifetime, tif)
				cmd := nextBase(conditionID, protocol.PlaceCommand)
				cmd.Place = p
				// Validation of an intent produced by this very PLACE needs the
				// taker input available during Apply; rejected hashes are removed
				// again below because they are not consumed by the engine.
				orderInputs[hash] = p
				out := apply(cmd)
				if out.Rejected == "" {
					orderConditions[hash] = conditionID
					orderHashes = append(orderHashes, hash)
				} else if out.Rejected != RejectFOKUnfilled {
					t.Fatalf("valid-looking generated place %s rejected with %s", hash, out.Rejected)
				} else {
					delete(orderInputs, hash)
				}
			}

			cancel := func() {
				advanceMaybe()
				hash := "probe-missing-order"
				conditionID := randomCondition()
				if len(orderHashes) != 0 && rng.Intn(100) < 90 {
					hash = orderHashes[rng.Intn(len(orderHashes))]
					conditionID = orderConditions[hash]
					if rng.Intn(100) < 15 {
						// Cross-condition cancellation must be an isolated unknown-order
						// rejection, never a mutation of the other book.
						if conditionID == conditions[0] {
							conditionID = conditions[1]
						} else {
							conditionID = conditions[0]
						}
					}
				}
				cmd := nextBase(conditionID, protocol.CancelCommand)
				cmd.OrderHash = hash
				apply(cmd)
			}

			expire := func() {
				at += int64(1 + rng.Intn(4))
				apply(nextBase(randomCondition(), protocol.ExpireCommand))
			}

			settle := func() bool {
				if len(batchIDs) == 0 {
					return false
				}
				advanceMaybe()
				index := rng.Intn(len(batchIDs))
				batchID := batchIDs[index]
				batch := batches[batchID]
				status := protocol.Confirmed
				var restores []Restore
				if rng.Intn(100) < 55 {
					status = protocol.Failed
					hashes := make([]string, 0, len(batch.participants))
					for hash := range batch.participants {
						hashes = append(hashes, hash)
					}
					sort.Strings(hashes)
					for _, hash := range hashes {
						pendingUnits := batch.participants[hash] / SizeStep
						restoreUnits := rng.Int63n(pendingUnits + 1)
						participant := e.orders[hash]
						eligible := participant != nil &&
							(participant.timeInForce == GTC || participant.timeInForce == GTD) &&
							!participant.canceled &&
							participant.deadlineUnix > at
						if !eligible {
							// The adversarial writer still exercises failures often, but it
							// must respect the engine-enforced restoration boundary from
							// §13.3. Ineligible shares are explicitly closed instead.
							restoreUnits = 0
						}
						if restoreUnits > 0 {
							positiveRestores++
						}
						restores = append(restores, Restore{OrderHash: hash, Shares: restoreUnits * SizeStep})
					}
				}
				cmd := nextBase(batch.conditionID, protocol.SettlementCommand)
				cmd.Settlement = &SettlementResultInput{BatchID: batchID, Status: status, Restores: restores}
				out := apply(cmd)
				if out.Rejected != "" {
					t.Fatalf("valid generated settlement for %s rejected with %s", batchID, out.Rejected)
				}
				delete(batches, batchID)
				batchIDs = append(batchIDs[:index], batchIDs[index+1:]...)
				return true
			}

			for len(commands) < 1_500 {
				roll := rng.Intn(100)
				switch {
				case roll < 52:
					place()
				case roll < 64:
					cancel()
				case roll < 78:
					expire()
				default:
					if !settle() {
						place()
					}
				}
			}
			assertEngineInvariants(t, e)
			if positiveRestores == 0 {
				t.Fatalf("adversarial replay seed %x produced no eligible positive restores", seed)
			}
			if uncrossCommands == 0 || uncrossIntents == 0 {
				t.Fatalf("adversarial replay seed %x produced no settlement uncross batches", seed)
			}
			t.Logf("seed %x positive restores=%d uncross commands=%d uncross intents=%d", seed, positiveRestores, uncrossCommands, uncrossIntents)

			replayed, captures, finalHash := replayCommands(t, initial, commands, map[int]bool{500: true, 1_000: true})
			for i := range outputs {
				if !reflect.DeepEqual(outputs[i], replayed[i]) {
					t.Fatalf("adversarial replay output mismatch at index %d seq %d\nwant: %#v\ngot:  %#v", i, commands[i].Seq, outputs[i], replayed[i])
				}
			}
			if e.StateHash() != finalHash {
				t.Fatalf("adversarial replay final hash mismatch: original %x replay %x", e.StateHash(), finalHash)
			}
			for _, point := range []int{500, 1_000} {
				snapshot, ok := captures[point]
				if !ok {
					t.Fatalf("missing adversarial capture at %d", point)
				}
				tail, _, tailHash := replayCommands(t, snapshot, commands[point:], nil)
				for i := range tail {
					wantIndex := point + i
					if !reflect.DeepEqual(outputs[wantIndex], tail[i]) {
						t.Fatalf("adversarial tail(%d) output mismatch at index %d seq %d", point, wantIndex, commands[wantIndex].Seq)
					}
				}
				if tailHash != finalHash {
					t.Fatalf("adversarial tail(%d) final hash mismatch", point)
				}
			}
		})
	}
}

func probeCaptureSettlementWitness(e *Engine, cmd Command) *probeSettlementWitness {
	if cmd.Kind != protocol.SettlementCommand || cmd.Settlement == nil {
		return nil
	}
	input := cmd.Settlement
	batch := e.batches[input.BatchID]
	if batch == nil || batch.conditionID != cmd.ConditionID {
		return nil
	}
	restores := make(map[string]int64, len(input.Restores))
	for _, restore := range input.Restores {
		restores[restore.OrderHash] = restore.Shares
	}
	witness := &probeSettlementWitness{
		status:       input.Status,
		participants: make(map[string]probeSettlementParticipantWitness, len(batch.pending)),
	}
	for hash, amount := range batch.pending {
		o := e.orders[hash]
		if o == nil {
			continue
		}
		witness.participants[hash] = probeSettlementParticipantWitness{pre: *o, inBatch: amount, restore: restores[hash]}
	}
	return witness
}

func probeValidateSettlementTransition(t *testing.T, e *Engine, cmd Command, out Output, witness *probeSettlementWitness) {
	t.Helper()
	if witness == nil || cmd.Settlement == nil {
		return
	}
	if _, stillInFlight := e.batches[cmd.Settlement.BatchID]; stillInFlight {
		t.Fatalf("accepted settlement left batch %s in flight", cmd.Settlement.BatchID)
	}

	// Settlement outputs contain only uncross intents. Reconstruct how much of
	// each order those intents moved from unmatched back into pending so the
	// terminal batch transfer can be checked independently from the uncross pass.
	uncrossPending := make(map[string]int64)
	for _, intent := range out.Intents {
		var takerShares int64
		for _, fill := range intent.Fills {
			shares, err := strconv.ParseInt(fill.Shares, 10, 64)
			if err != nil {
				t.Fatalf("bad uncross fill shares %q: %v", fill.Shares, err)
			}
			uncrossPending[fill.Maker.OrderHash] += shares
			takerShares += shares
		}
		uncrossPending[intent.Taker.OrderHash] += takerShares
	}

	for hash, participant := range witness.participants {
		pre := participant.pre
		actual := e.orders[hash]
		if actual == nil {
			t.Fatalf("settlement participant %s disappeared", hash)
		}
		if pre.pending != participant.inBatch {
			t.Fatalf("captured inconsistent batch custody for %s: order pending=%d batch=%d", hash, pre.pending, participant.inBatch)
		}

		// First reproduce the mandatory pre-command expiration sweep for this
		// participant, then apply the terminal settlement transfer independently.
		wantUnmatched := pre.unmatched
		wantClosedUnfilled := pre.closedUnfilled
		if pre.inBook && !pre.closed && pre.unmatched > 0 && pre.deadlineUnix <= cmd.AtUnix {
			wantClosedUnfilled += pre.unmatched
			wantUnmatched = 0
		}
		wantPending := pre.pending - participant.inBatch
		wantConfirmed := pre.confirmed
		if witness.status == protocol.Confirmed {
			wantConfirmed += participant.inBatch
		} else if witness.status == protocol.Failed {
			wantUnmatched += participant.restore
			wantClosedUnfilled += participant.inBatch - participant.restore
		} else {
			t.Fatalf("accepted settlement had nonterminal status %q", witness.status)
		}

		// Queue closure/reattachment is decided by the terminal transfer before
		// uncrossing starts. Remember that intermediate state: a fully uncrossed
		// off-book restore still legitimately ends with unmatched=0 while keeping
		// the queue position it regained during restoration.
		wantInBook := pre.inBook
		wantClosed := false
		if wantUnmatched == 0 && wantPending == 0 {
			wantInBook = false
			wantClosed = true
		} else if !wantInBook && wantUnmatched != 0 {
			wantInBook = true
		}

		uncrossed := uncrossPending[hash]
		if uncrossed > wantUnmatched {
			t.Fatalf("uncross pending %d exceeds post-settlement unmatched %d for %s", uncrossed, wantUnmatched, hash)
		}
		if uncrossed != 0 && (!wantInBook || wantClosed) {
			t.Fatalf("inactive or closed order %s was uncrossed", hash)
		}
		wantUnmatched -= uncrossed
		wantPending += uncrossed
		wantFrozen := uncrossed != 0

		if actual.unmatched != wantUnmatched || actual.pending != wantPending || actual.confirmed != wantConfirmed || actual.closedUnfilled != wantClosedUnfilled {
			t.Fatalf("settlement accounting mismatch for %s\nwant buckets u/p/c/x=%d/%d/%d/%d\ngot=%d/%d/%d/%d", hash, wantUnmatched, wantPending, wantConfirmed, wantClosedUnfilled, actual.unmatched, actual.pending, actual.confirmed, actual.closedUnfilled)
		}
		if actual.inBook != wantInBook || actual.closed != wantClosed || actual.frozen != wantFrozen || actual.canceled != pre.canceled {
			t.Fatalf("settlement flags mismatch for %s: got inBook=%v closed=%v frozen=%v canceled=%v; want inBook=%v closed=%v frozen=%v canceled=%v", hash, actual.inBook, actual.closed, actual.frozen, actual.canceled, wantInBook, wantClosed, wantFrozen, pre.canceled)
		}
		if !actual.accountingConsistent() {
			t.Fatalf("settlement broke accounting conservation for %s: %+v", hash, actual)
		}
	}
}

func probeValidateSignedPayloadMatchesInput(t *testing.T, p *PlaceOrder) {
	t.Helper()
	signed := p.Signed
	if signed.OrderHash != p.OrderHash {
		t.Fatalf("signed order hash %q != matcher hash %q", signed.OrderHash, p.OrderHash)
	}
	if signed.Order.Side != p.Side || signed.Order.Maker != p.Maker || signed.Order.Deadline != strconv.FormatInt(p.DeadlineUnix, 10) {
		t.Fatalf("signed payload scalar fields do not match matcher input %s", p.OrderHash)
	}
	makerAmount, err := strconv.ParseInt(signed.Order.MakerAmount, 10, 64)
	if err != nil {
		t.Fatalf("bad signed maker amount %q: %v", signed.Order.MakerAmount, err)
	}
	takerAmount, err := strconv.ParseInt(signed.Order.TakerAmount, 10, 64)
	if err != nil {
		t.Fatalf("bad signed taker amount %q: %v", signed.Order.TakerAmount, err)
	}
	shares := takerAmount
	quote := makerAmount
	if p.Side == protocol.Sell {
		shares = makerAmount
		quote = takerAmount
	}
	if shares != p.Shares {
		t.Fatalf("signed shares %d != normalized shares %d for %s", shares, p.Shares, p.OrderHash)
	}
	wantQuote := (p.Shares / PriceScale) * int64(p.Tick)
	if quote != wantQuote {
		t.Fatalf("signed quote %d != tick-implied quote %d for %s", quote, wantQuote, p.OrderHash)
	}
	quotePerTick := shares / PriceScale
	if shares%SizeStep != 0 || quotePerTick == 0 || quote%quotePerTick != 0 || quote/quotePerTick != int64(p.Tick) {
		t.Fatalf("signed payload fails the contract limit-tick derivation for %s", p.OrderHash)
	}
}

func probeValidateIntentAgainstInputs(t *testing.T, out Output, inputs map[string]*PlaceOrder) {
	t.Helper()
	for _, intent := range out.Intents {
		probeValidateSingleIntentAgainstInputs(t, intent, inputs)
	}
}

func probeValidateSingleIntentAgainstInputs(t *testing.T, intent *protocol.SettlementIntent, inputs map[string]*PlaceOrder) {
	t.Helper()
	if intent == nil {
		t.Fatalf("output contains a nil settlement intent")
	}
	if len(intent.Fills) == 0 || len(intent.Fills) > MaxFillsPerBatch {
		t.Fatalf("intent fill count %d outside contract range 1..%d", len(intent.Fills), MaxFillsPerBatch)
	}
	takerInput := inputs[intent.Taker.OrderHash]
	if takerInput == nil {
		t.Fatalf("intent references unknown taker input %q", intent.Taker.OrderHash)
	}
	probeValidateSignedPayloadMatchesInput(t, takerInput)
	seenMakers := make(map[string]bool, len(intent.Fills))
	makerCumulative := make(map[string]int64, len(intent.Fills))
	var takerCumulative int64
	for i, fill := range intent.Fills {
		makerInput := inputs[fill.Maker.OrderHash]
		if makerInput == nil {
			t.Fatalf("fill %d references unknown maker input %q", i, fill.Maker.OrderHash)
		}
		probeValidateSignedPayloadMatchesInput(t, makerInput)
		if seenMakers[fill.Maker.OrderHash] {
			t.Fatalf("fill %d repeats maker %q in one batch", i, fill.Maker.OrderHash)
		}
		seenMakers[fill.Maker.OrderHash] = true
		shares, err := strconv.ParseInt(fill.Shares, 10, 64)
		if err != nil || shares <= 0 || shares%SizeStep != 0 {
			t.Fatalf("fill %d has invalid shares %q (err=%v)", i, fill.Shares, err)
		}
		takerCumulative += shares
		makerCumulative[fill.Maker.OrderHash] += shares
		if takerCumulative > takerInput.Shares || makerCumulative[fill.Maker.OrderHash] > makerInput.Shares {
			t.Fatalf("fill %d exceeds signed shares in input", i)
		}
		if fill.YesPriceTick < TickMin || fill.YesPriceTick > TickMax {
			t.Fatalf("fill %d yes tick %d outside contract range", i, fill.YesPriceTick)
		}
		_, makerNormTick := normalizeOrder(makerInput.Token, makerInput.Side, makerInput.Tick)
		if fill.YesPriceTick != makerNormTick {
			t.Fatalf("fill %d yes tick %d, want maker normalized tick %d", i, fill.YesPriceTick, makerNormTick)
		}
		makerContractTick := fill.YesPriceTick
		if makerInput.Token == NO {
			makerContractTick = PriceScale - fill.YesPriceTick
		}
		if makerContractTick != makerInput.Tick {
			t.Fatalf("fill %d contract maker tick %d != maker limit %d", i, makerContractTick, makerInput.Tick)
		}
		takerContractTick := fill.YesPriceTick
		if takerInput.Token == NO {
			takerContractTick = PriceScale - fill.YesPriceTick
		}
		if takerInput.Side == protocol.Buy {
			if takerContractTick > takerInput.Tick {
				t.Fatalf("fill %d buy taker tick %d worse than limit %d", i, takerContractTick, takerInput.Tick)
			}
		} else if takerContractTick < takerInput.Tick {
			t.Fatalf("fill %d sell taker tick %d worse than limit %d", i, takerContractTick, takerInput.Tick)
		}

		wantKind := protocol.Complementary
		switch {
		case takerInput.Token == makerInput.Token && takerInput.Side != makerInput.Side:
			wantKind = protocol.Complementary
		case takerInput.Token != makerInput.Token && takerInput.Side == protocol.Buy && makerInput.Side == protocol.Buy:
			wantKind = protocol.Mint
		case takerInput.Token != makerInput.Token && takerInput.Side == protocol.Sell && makerInput.Side == protocol.Sell:
			wantKind = protocol.Merge
		default:
			t.Fatalf("fill %d has impossible normalized token/side combination", i)
		}
		if fill.Kind != wantKind {
			t.Fatalf("fill %d kind %d, want %d", i, fill.Kind, wantKind)
		}
	}
}

type probePredictedFill struct {
	makerHash string
	shares    int64
	yesTick   uint8
}

// probePredictFillsFromMainQueue is an independent slow matcher used only by
// the adversarial replay test. It deliberately ignores the activeQueue index
// and scans the immutable FIFO queues directly after accounting for the lazy
// expiration sweep that must precede the PLACE command.
func probePredictFillsFromMainQueue(book *orderBook, p *PlaceOrder, atUnix int64) ([]probePredictedFill, int64) {
	if book == nil || !validToken(p.Token) || !validSide(p.Side) || p.Tick < TickMin || p.Tick > TickMax {
		return nil, 0
	}
	normSide, normTick := normalizeOrder(p.Token, p.Side, p.Tick)
	remaining := p.Shares
	if remaining <= 0 {
		return nil, 0
	}
	fills := make([]probePredictedFill, 0, MaxFillsPerBatch)
	scan := func(side BookSide, tick uint8) {
		if remaining == 0 || len(fills) == MaxFillsPerBatch {
			return
		}
		lvl := book.level(side, tick)
		for element := lvl.queue.Front(); element != nil; element = element.Next() {
			maker := element.Value.(*orderState)
			// The mandatory sweep runs before matching. Treat every expired live
			// order as zeroed here even if the engine's lazy representation has
			// not yet been advanced for this book.
			if !maker.inBook || maker.closed || maker.frozen || maker.unmatched <= 0 || maker.deadlineUnix <= atUnix {
				continue
			}
			shares := minInt64(remaining, maker.unmatched)
			fills = append(fills, probePredictedFill{makerHash: maker.orderHash, shares: shares, yesTick: maker.normTick})
			remaining -= shares
			if remaining == 0 || len(fills) == MaxFillsPerBatch {
				break
			}
		}
	}
	if normSide == BID {
		for tick := TickMin; tick <= int(normTick); tick++ {
			scan(ASK, uint8(tick))
			if remaining == 0 || len(fills) == MaxFillsPerBatch {
				break
			}
		}
	} else {
		for tick := TickMax; tick >= int(normTick); tick-- {
			scan(BID, uint8(tick))
			if remaining == 0 || len(fills) == MaxFillsPerBatch {
				break
			}
		}
	}
	return fills, p.Shares - remaining
}

func probeValidatePredictedFills(t *testing.T, p *PlaceOrder, out Output, predicted []probePredictedFill, predictedTotal int64) {
	t.Helper()
	if p.TimeInForce == FOK && predictedTotal < p.Shares {
		if out.Rejected != RejectFOKUnfilled || len(out.Intents) != 0 {
			t.Fatalf("FOK should have been rejected from independent prediction (total=%d shares=%d): %+v", predictedTotal, p.Shares, out)
		}
		return
	}
	if out.Rejected != "" {
		t.Fatalf("valid generated place unexpectedly rejected with %s", out.Rejected)
	}
	if len(out.Intents) > 1 {
		t.Fatalf("PLACE emitted %d intents, want at most one", len(out.Intents))
	}
	if len(predicted) == 0 {
		if len(out.Intents) != 0 {
			t.Fatalf("independent scan predicted no fills but engine emitted %+v", out.Intents[0])
		}
		return
	}
	if len(out.Intents) == 0 {
		t.Fatalf("independent scan predicted %d fills but engine emitted no intent", len(predicted))
	}
	if len(out.Intents[0].Fills) != len(predicted) {
		t.Fatalf("fill count %d, independent prediction %d; intent=%+v", len(out.Intents[0].Fills), len(predicted), out.Intents[0])
	}
	for i, want := range predicted {
		got := out.Intents[0].Fills[i]
		if got.Maker.OrderHash != want.makerHash || got.Shares != strconv.FormatInt(want.shares, 10) || got.YesPriceTick != want.yesTick {
			t.Fatalf("fill %d mismatch: got maker=%s shares=%s tick=%d, independent prediction maker=%s shares=%d tick=%d", i, got.Maker.OrderHash, got.Shares, got.YesPriceTick, want.makerHash, want.shares, want.yesTick)
		}
	}
}

func probeDepthAndSeqState(e *Engine) (map[string]int64, map[string]uint64) {
	depth := make(map[string]int64)
	seqs := make(map[string]uint64)
	for conditionID, book := range e.books {
		seqs[conditionID] = book.bookSeq
		for _, side := range []BookSide{BID, ASK} {
			for tick := TickMin; tick <= TickMax; tick++ {
				key := probeLevelKey(conditionID, side.String(), uint8(tick))
				depth[key] = book.level(side, uint8(tick)).unmatched
			}
		}
	}
	return depth, seqs
}

func probeLevelKey(conditionID, side string, tick uint8) string {
	return conditionID + "|" + side + "|" + strconv.Itoa(int(tick))
}

func probeValidateBookDeltaSemantics(t *testing.T, e *Engine, cmd Command, out Output, before, after map[string]int64, seqBefore, seqAfter map[string]uint64) {
	t.Helper()
	changed := make(map[string]int64)
	for key, beforeShares := range before {
		if after[key] != beforeShares {
			changed[key] = after[key]
		}
	}
	targetBookKnown := false
	for conditionID := range seqBefore {
		if conditionID == cmd.ConditionID {
			targetBookKnown = true
		}
	}

	if out.Delta == nil {
		if len(changed) != 0 {
			t.Fatalf("seq %d changed aggregate depth but emitted no delta; changed=%v", cmd.Seq, changed)
		}
		for conditionID := range seqBefore {
			if seqAfter[conditionID] != seqBefore[conditionID] {
				t.Fatalf("seq %d advanced %s bookSeq without a delta or aggregate depth change", cmd.Seq, conditionID)
			}
		}
		return
	}

	// A level is emitted when it was touched, not merely when its end-of-command
	// aggregate differs. FAILED restoration can increase depth and uncrossing can
	// decrease the same level within one settlement command, so a legitimate
	// delta may have zero net before/after change. For unchanged entries require
	// concrete settlement evidence that an order at exactly that level was part
	// of the restore/uncross transition.
	orderLevelKey := func(hash string) string {
		o := e.orders[hash]
		if o == nil || o.conditionID != cmd.ConditionID {
			return ""
		}
		return probeLevelKey(o.conditionID, o.normSide.String(), o.normTick)
	}
	unchangedLevelEvidence := func(key string) bool {
		if cmd.Kind != protocol.SettlementCommand || cmd.Settlement == nil || out.Rejected != "" {
			return false
		}
		for _, restore := range cmd.Settlement.Restores {
			if restore.Shares > 0 && orderLevelKey(restore.OrderHash) == key {
				return true
			}
		}
		for _, intent := range out.Intents {
			if orderLevelKey(intent.Taker.OrderHash) == key {
				return true
			}
			for _, fill := range intent.Fills {
				if orderLevelKey(fill.Maker.OrderHash) == key {
					return true
				}
			}
		}
		return false
	}

	if !targetBookKnown {
		t.Fatalf("seq %d emitted a delta although target market %q is unknown", cmd.Seq, cmd.ConditionID)
	}
	if seqAfter[cmd.ConditionID] != seqBefore[cmd.ConditionID]+1 {
		t.Fatalf("seq %d target bookSeq %d -> %d, want exactly one increment", cmd.Seq, seqBefore[cmd.ConditionID], seqAfter[cmd.ConditionID])
	}
	for conditionID := range seqBefore {
		if conditionID != cmd.ConditionID && seqAfter[conditionID] != seqBefore[conditionID] {
			t.Fatalf("seq %d advanced unrelated book %s", cmd.Seq, conditionID)
		}
	}
	seen := make(map[string]bool, len(out.Delta.Changes))
	for _, change := range out.Delta.Changes {
		key := probeLevelKey(cmd.ConditionID, change.Side, change.Tick)
		shares, err := strconv.ParseInt(change.Shares, 10, 64)
		if err != nil {
			t.Fatalf("seq %d delta has non-numeric shares %q", cmd.Seq, change.Shares)
		}
		if shares != after[key] {
			t.Fatalf("seq %d delta %s=%d, actual final depth %d", cmd.Seq, key, shares, after[key])
		}
		seen[key] = true
	}
	for key := range changed {
		if !seen[key] {
			t.Fatalf("seq %d delta omitted changed level %s (final %d); delta=%+v", cmd.Seq, key, after[key], out.Delta.Changes)
		}
	}
	for key := range seen {
		if _, wasChanged := changed[key]; !wasChanged && !unchangedLevelEvidence(key) {
			t.Fatalf("seq %d delta contains untouched net-unchanged level %s; delta=%+v", cmd.Seq, key, out.Delta.Changes)
		}
	}
}
