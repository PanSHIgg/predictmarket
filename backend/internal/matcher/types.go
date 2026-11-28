package matcher

import "predictmarket/internal/protocol"

const (
	// TickMin and TickMax are the inclusive valid price-tick range.
	TickMin = 1
	TickMax = 99
	// PriceScale is the denominator represented by one normalized price scale.
	PriceScale = 100
	// SizeStep is the minimal share step in integer minimal units.
	SizeStep int64 = 10_000
	// MaxFillsPerBatch mirrors the on-chain MAX_FILLS limit.
	MaxFillsPerBatch = 16
	// MaxOrderShares is the protective per-order int64 size bound.
	MaxOrderShares int64 = 1_000_000_000_000_000
	// MaxLevelShares is the anti-abuse aggregate depth bound for one normalized
	// price level. It is deliberately far beyond plausible economic use: one
	// share is 1e6 minimal units, so this is 1.024 trillion shares at a single
	// tick (up to roughly 1.024 trillion MockUSD of notional at price 1),
	// equivalent to 1,024 maximum-sized orders. At the same time the exact
	// aggregate is bounded by 1.024e18, about 11% of math.MaxInt64, so int64
	// depth accounting cannot overflow. This is not a business limit.
	MaxLevelShares int64 = 1_024 * MaxOrderShares
)

// TokenSide identifies which outcome token the original signed order trades.
type TokenSide uint8

const (
	YES TokenSide = iota
	NO
)

// BookSide is the normalized YES-coordinate side of the book.
type BookSide uint8

const (
	BID BookSide = iota
	ASK
)

func (s BookSide) String() string {
	switch s {
	case BID:
		return "BID"
	case ASK:
		return "ASK"
	default:
		return "UNKNOWN"
	}
}

// TIF is the order time-in-force accepted by the writer-normalized input.
type TIF string

const (
	GTC TIF = "GTC"
	GTD TIF = "GTD"
	FAK TIF = "FAK"
	FOK TIF = "FOK"
)

// Stable rejection reason codes emitted in Output.Rejected.
const (
	RejectUnknownMarket = "UNKNOWN_MARKET"
	RejectBadToken      = "BAD_TOKEN"
	RejectBadSide       = "BAD_SIDE"
	RejectBadTick       = "BAD_TICK"
	RejectBadShares     = "BAD_SHARES"
	RejectExpired       = "EXPIRED"
	RejectDuplicate     = "DUPLICATE"
	RejectBadTIF        = "BAD_TIF"
	RejectFOKUnfilled   = "FOK_UNFILLED"
	RejectLevelFull     = "LEVEL_FULL"
	RejectUnknownOrder  = "UNKNOWN_ORDER"
	RejectUnknownBatch  = "UNKNOWN_BATCH"
	RejectBadRestores   = "BAD_RESTORES"
	RejectBadStatus     = "BAD_STATUS"
)

// PlaceOrder is the writer-normalized matching input. Signed is retained
// verbatim as the settlement payload; the engine does not interpret its amounts.
type PlaceOrder struct {
	OrderHash    string
	Maker        string
	Token        TokenSide
	Side         protocol.Side
	Tick         uint8
	Shares       int64
	DeadlineUnix int64
	TimeInForce  TIF
	Signed       protocol.SignedOrder
}

// Restore is the writer-controlled restoration decision for one participant
// of a failed settlement batch.
type Restore struct {
	OrderHash string
	Shares    int64
}

// SettlementResultInput is the terminal chain result consumed by the engine.
// SUBMITTED and MINED are writer/database states and are rejected here.
type SettlementResultInput struct {
	BatchID  string
	Status   protocol.SettlementStatus
	Restores []Restore
}

// Command is the single-writer input envelope. Exactly the payload required by
// Kind must be present: Place for PLACE, OrderHash for CANCEL, Settlement for
// SETTLEMENT_RESULT. EXPIRE carries no payload.
type Command struct {
	Seq         uint64
	AtUnix      int64
	ConditionID string
	Kind        protocol.CommandKind
	OrderHash   string
	Place       *PlaceOrder
	Settlement  *SettlementResultInput
}

// OrderUpdate is the complete post-command accounting state for a touched order.
type OrderUpdate struct {
	OrderHash            string
	UnmatchedShares      int64
	PendingShares        int64
	ConfirmedShares      int64
	ClosedUnfilledShares int64
	InBook               bool
	Frozen               bool
	Canceled             bool
	Closed               bool
}

// Output is the deterministic result of applying one command. A rejected
// command may still carry a delta and order updates produced by the mandatory
// expiration sweep that precedes command-specific validation.
//
// Intents carries every settlement batch created by this command in creation
// order. PLACE produces at most one. Settlement finality can produce several
// because uncrossing the book after a batch resolves may match multiple
// independent crossing pairs (see MATCHER_DESIGN.md §13.1).
type Output struct {
	Seq          uint64
	Rejected     string
	Delta        *protocol.BookDelta
	Intents      []*protocol.SettlementIntent
	OrderUpdates []OrderUpdate
}
