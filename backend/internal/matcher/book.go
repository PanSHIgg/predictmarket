package matcher

import (
	"container/heap"
	"container/list"
	"math"
)

// priceLevel is one normalized tick's FIFO queue. unmatched is the displayed
// book depth and includes frozen shares. activeUnmatched excludes frozen
// orders and lets the matching loop skip levels that cannot provide liquidity.
type priceLevel struct {
	queue           list.List
	activeQueue     list.List
	unmatched       int64
	activeUnmatched int64
}

type orderBook struct {
	conditionID string
	bookSeq     uint64
	levels      [2][PriceScale + 1]priceLevel
	expiry      expiryHeap
	orders      map[string]*orderState
}

func newOrderBook(conditionID string) *orderBook {
	return &orderBook{conditionID: conditionID, orders: make(map[string]*orderState)}
}

func (b *orderBook) level(side BookSide, tick uint8) *priceLevel {
	return &b.levels[side][tick]
}

func depthContribution(o *orderState) int64 {
	if !o.inBook {
		return 0
	}
	return o.unmatched
}

func activeContribution(o *orderState) int64 {
	if !o.inBook || o.frozen || o.closed {
		return 0
	}
	return o.unmatched
}

// saturatingAdd clamps int64 addition instead of wrapping. Level aggregates
// sum independently admitted orders, so unlike per-order accounting they are
// not conservation-bounded; wrap-around could turn an aggregate negative and
// hide an entire price level from the matching loop. Saturating keeps the
// counter exact in every realistic range and never hides liquidity beyond it
// (MATCHER_DESIGN.md §13.4).
func saturatingAdd(a, b int64) int64 {
	if b > 0 && a > math.MaxInt64-b {
		return math.MaxInt64
	}
	if b < 0 && a < math.MinInt64-b {
		return math.MinInt64
	}
	return a + b
}

// mutateOrder applies fn to o and incrementally maintains both depth and
// active-liquidity aggregates at the order's fixed normalized price level. It
// returns the depth delta, which is what BookDelta tracks.
func (b *orderBook) mutateOrder(o *orderState, fn func()) int64 {
	lvl := b.level(o.normSide, o.normTick)
	beforeDepth := depthContribution(o)
	beforeActive := activeContribution(o)
	beforeIndexed := isActiveOrder(o)
	fn()
	afterDepth := depthContribution(o)
	afterActive := activeContribution(o)
	afterIndexed := isActiveOrder(o)
	lvl.unmatched = saturatingAdd(lvl.unmatched, afterDepth-beforeDepth)
	lvl.activeUnmatched = saturatingAdd(lvl.activeUnmatched, afterActive-beforeActive)
	if beforeIndexed && !afterIndexed {
		b.removeActive(o)
	} else if !beforeIndexed && afterIndexed {
		b.insertActive(o)
	}
	return afterDepth - beforeDepth
}

func isActiveOrder(o *orderState) bool {
	return o.inBook && !o.frozen && !o.closed && o.unmatched > 0
}

// insertActive indexes only presently matchable liquidity. The common path is
// O(1) because newly accepted orders belong at the tail; scanning is reserved
// for rare failure restorations of older off-book takers.
func (b *orderBook) insertActive(o *orderState) {
	if o.activeElement != nil {
		return
	}
	lvl := b.level(o.normSide, o.normTick)
	back := lvl.activeQueue.Back()
	if back == nil || back.Value.(*orderState).acceptedSeq < o.acceptedSeq {
		o.activeElement = lvl.activeQueue.PushBack(o)
		return
	}
	for element := lvl.activeQueue.Front(); element != nil; element = element.Next() {
		queued := element.Value.(*orderState)
		if queued.acceptedSeq > o.acceptedSeq {
			o.activeElement = lvl.activeQueue.InsertBefore(o, element)
			return
		}
	}
	// The back check above normally makes this unreachable. Keep a conservative
	// fallback so a corrupted ordering cannot drop liquidity silently.
	o.activeElement = lvl.activeQueue.PushBack(o)
}

func (b *orderBook) removeActive(o *orderState) {
	if o.activeElement == nil {
		return
	}
	lvl := b.level(o.normSide, o.normTick)
	lvl.activeQueue.Remove(o.activeElement)
	o.activeElement = nil
}

// attach puts an order at the tail of its immutable FIFO position. It does not
// update aggregates directly; callers use mutateOrder so depth/active remain
// consistent with the inBook transition.
func (b *orderBook) attach(o *orderState) {
	lvl := b.level(o.normSide, o.normTick)
	o.element = lvl.queue.PushBack(o)
	o.inBook = true
	heap.Push(&b.expiry, expiryEntry{deadline: o.deadlineUnix, order: o})
}

// attachByAcceptedSeq inserts an order that was never resting (for example a
// fully consumed taker whose batch failed) at the position it would have
// occupied by acceptance order. Existing queue nodes are never moved.
func (b *orderBook) attachByAcceptedSeq(o *orderState) {
	lvl := b.level(o.normSide, o.normTick)
	for element := lvl.queue.Front(); element != nil; element = element.Next() {
		queued := element.Value.(*orderState)
		if queued.acceptedSeq > o.acceptedSeq {
			o.element = lvl.queue.InsertBefore(o, element)
			o.inBook = true
			heap.Push(&b.expiry, expiryEntry{deadline: o.deadlineUnix, order: o})
			return
		}
	}
	b.attach(o)
}

func (b *orderBook) detach(o *orderState) {
	if o.element == nil {
		o.inBook = false
		return
	}
	lvl := b.level(o.normSide, o.normTick)
	lvl.queue.Remove(o.element)
	o.element = nil
	o.inBook = false
}

// closeIfTerminal implements the placeholder rule: an order can leave the
// queue only when neither restorable nor in-flight shares remain.
func (b *orderBook) closeIfTerminal(o *orderState) {
	if o.closed || o.unmatched != 0 || o.pending != 0 {
		return
	}
	b.mutateOrder(o, func() {
		if o.inBook {
			b.detach(o)
		}
		o.frozen = false
		o.closed = true
	})
}

// expiryEntry is a lazy deadline index entry. Stale and duplicate entries are
// harmless because expiry processing re-checks the order's live state.
type expiryEntry struct {
	deadline int64
	order    *orderState
}

type expiryHeap []expiryEntry

func (h expiryHeap) Len() int { return len(h) }

func (h expiryHeap) Less(i, j int) bool {
	if h[i].deadline != h[j].deadline {
		return h[i].deadline < h[j].deadline
	}
	// Tie-breaking is not semantically observable (outputs are sorted), but a
	// stable key keeps the heap implementation itself deterministic.
	return h[i].order.orderHash < h[j].order.orderHash
}

func (h expiryHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *expiryHeap) Push(x any) {
	*h = append(*h, x.(expiryEntry))
}

func (h *expiryHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}
