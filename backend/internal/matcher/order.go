package matcher

import (
	"container/list"

	"predictmarket/internal/protocol"
)

// orderState is the authoritative accounting state for one accepted order.
// The four share buckets always sum to shares.
type orderState struct {
	orderHash    string
	conditionID  string
	maker        string
	token        TokenSide
	side         protocol.Side
	tick         uint8
	normSide     BookSide
	normTick     uint8
	shares       int64
	deadlineUnix int64
	timeInForce  TIF
	signed       protocol.SignedOrder
	acceptedSeq  uint64

	unmatched      int64
	pending        int64
	confirmed      int64
	closedUnfilled int64

	inBook   bool
	frozen   bool
	canceled bool
	closed   bool

	// element is the intrusive FIFO queue node. Once assigned, the node is
	// never moved; removal is the only queue operation permitted. activeElement
	// is the corresponding node in the level's active-liquidity index.
	element       *list.Element
	activeElement *list.Element
}

func normalizeOrder(token TokenSide, side protocol.Side, tick uint8) (BookSide, uint8) {
	// The caller validates token, side, and tick before normalization. With a
	// valid tick in 1..99, 100-tick is also in 1..99.
	if token == YES {
		if side == protocol.Buy {
			return BID, tick
		}
		return ASK, tick
	}
	if side == protocol.Buy {
		return ASK, uint8(PriceScale) - tick
	}
	return BID, uint8(PriceScale) - tick
}

func newOrderState(cmd Command, p *PlaceOrder) *orderState {
	normSide, normTick := normalizeOrder(p.Token, p.Side, p.Tick)
	return &orderState{
		orderHash:    p.OrderHash,
		conditionID:  cmd.ConditionID,
		maker:        p.Maker,
		token:        p.Token,
		side:         p.Side,
		tick:         p.Tick,
		normSide:     normSide,
		normTick:     normTick,
		shares:       p.Shares,
		deadlineUnix: p.DeadlineUnix,
		timeInForce:  p.TimeInForce,
		signed:       p.Signed,
		acceptedSeq:  cmd.Seq,
		unmatched:    p.Shares,
	}
}

func validToken(token TokenSide) bool {
	return token == YES || token == NO
}

func validSide(side protocol.Side) bool {
	return side == protocol.Buy || side == protocol.Sell
}

func validTIF(tif TIF) bool {
	switch tif {
	case GTC, GTD, FAK, FOK:
		return true
	default:
		return false
	}
}

func (o *orderState) accountingConsistent() bool {
	if o.unmatched < 0 || o.pending < 0 || o.confirmed < 0 || o.closedUnfilled < 0 {
		return false
	}
	return o.unmatched+o.pending+o.confirmed+o.closedUnfilled == o.shares
}

func (o *orderState) update() OrderUpdate {
	return OrderUpdate{
		OrderHash:            o.orderHash,
		UnmatchedShares:      o.unmatched,
		PendingShares:        o.pending,
		ConfirmedShares:      o.confirmed,
		ClosedUnfilledShares: o.closedUnfilled,
		InBook:               o.inBook,
		Frozen:               o.frozen,
		Canceled:             o.canceled,
		Closed:               o.closed,
	}
}
