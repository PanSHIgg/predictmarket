package matcher

import (
	"container/heap"
	"container/list"
)

// priceLevel is one normalized tick's FIFO queue. unmatched is the exact
// internal book depth and includes frozen shares; it is bounded by
// MaxLevelShares so int64 arithmetic cannot wrap. activeUnmatched excludes
// frozen orders. Both aggregates are accounting indexes only: matchability is
// determined by activeQueue so an aggregate can never hide real liquidity.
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

// canAddDepth reports whether shares can be added to one level without
// crossing MaxLevelShares. The subtraction form avoids overflow even if the
// input share count is close to the cap; positive inputs are SizeStep-aligned
// by admission and restore validation.
func (b *orderBook) canAddDepth(side BookSide, tick uint8, shares int64) bool {
	if shares <= 0 {
		return true
	}
	lvl := b.level(side, tick)
	if lvl.unmatched < 0 || lvl.unmatched > MaxLevelShares {
		return false
	}
	return shares <= MaxLevelShares-lvl.unmatched
}

// mutateOrder applies fn to o and incrementally maintains both depth and
// active-liquidity aggregates at the order's fixed normalized price level. It
// returns the depth delta, which is what BookDelta tracks. Admission and
// positive-restore validation bound every level by MaxLevelShares, so exact
// int64 aggregate arithmetic cannot overflow. The invariant checks panic only
// for an internal accounting bug or corrupted in-memory state; rejecting valid
// input must happen before mutation with a stable reason code, never here.
func (b *orderBook) mutateOrder(o *orderState, fn func()) int64 {
	lvl := b.level(o.normSide, o.normTick)
	beforeDepth := depthContribution(o)
	beforeActive := activeContribution(o)
	beforeIndexed := isActiveOrder(o)
	fn()
	afterDepth := depthContribution(o)
	afterActive := activeContribution(o)
	afterIndexed := isActiveOrder(o)
	depthDelta := afterDepth - beforeDepth
	activeDelta := afterActive - beforeActive
	if depthDelta > 0 && (lvl.unmatched < 0 || lvl.unmatched > MaxLevelShares-depthDelta) {
		panic("matcher: level depth cap invariant violated")
	}
	if activeDelta > 0 && (lvl.activeUnmatched < 0 || lvl.activeUnmatched > MaxLevelShares-activeDelta) {
		panic("matcher: active depth cap invariant violated")
	}
	lvl.unmatched += depthDelta
	lvl.activeUnmatched += activeDelta
	if lvl.unmatched < 0 || lvl.unmatched > MaxLevelShares || lvl.activeUnmatched < 0 || lvl.activeUnmatched > lvl.unmatched {
		panic("matcher: level aggregate invariant violated")
	}
	if beforeIndexed && !afterIndexed {
		b.removeActive(o)
	} else if !beforeIndexed && afterIndexed {
		b.insertActive(o)
	}
	return depthDelta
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
