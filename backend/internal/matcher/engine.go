package matcher

import (
	"container/heap"
	"errors"
	"fmt"
	"sort"
	"strconv"

	"predictmarket/internal/protocol"
)

// Engine is the deterministic matcher state machine. It is intentionally not
// safe for concurrent use: the API writer is required to serialize commands.
type Engine struct {
	lastSeq    uint64
	lastAtUnix int64
	books      map[string]*orderBook
	orders     map[string]*orderState
	batches    map[string]*batchState
}

type batchState struct {
	batchID     string
	conditionID string
	pending     map[string]int64 // order hash -> shares in this batch
}

// NewEngine creates an empty engine and registers the supplied condition IDs.
func NewEngine(conditionIDs ...string) *Engine {
	e := &Engine{
		books:   make(map[string]*orderBook),
		orders:  make(map[string]*orderState),
		batches: make(map[string]*batchState),
	}
	for _, conditionID := range conditionIDs {
		// Market configuration is deterministic setup input, not a matching
		// command. A bad static catalog is a programmer error, like a broken
		// normalization invariant, so fail fast rather than silently dropping it.
		if err := e.RegisterMarket(conditionID); err != nil {
			panic(err)
		}
	}
	return e
}

// RegisterMarket registers one binary condition. Registration is part of the
// deterministic writer setup and is not itself a sequenced matching command.
func (e *Engine) RegisterMarket(conditionID string) error {
	if conditionID == "" {
		return errors.New("matcher: empty condition id")
	}
	if _, exists := e.books[conditionID]; exists {
		return fmt.Errorf("matcher: duplicate market %q", conditionID)
	}
	e.books[conditionID] = newOrderBook(conditionID)
	return nil
}

// LastSeq returns the last accepted command sequence number.
func (e *Engine) LastSeq() uint64 { return e.lastSeq }

// LastAtUnix returns the last accepted command timestamp.
func (e *Engine) LastAtUnix() int64 { return e.lastAtUnix }

func validateCommandShape(cmd Command) error {
	switch cmd.Kind {
	case protocol.PlaceCommand:
		if cmd.Place == nil {
			return errors.New("matcher: PLACE command missing place payload")
		}
	case protocol.CancelCommand:
		// An empty hash is simply unknown; no separate payload object exists.
	case protocol.ExpireCommand:
	case protocol.SettlementCommand:
		if cmd.Settlement == nil {
			return errors.New("matcher: SETTLEMENT_RESULT command missing settlement payload")
		}
	default:
		return fmt.Errorf("matcher: unknown command kind %q", cmd.Kind)
	}
	return nil
}

// Apply consumes exactly one sequenced command. Sequence gaps and decreasing
// timestamps are writer bugs and are returned as errors without mutating the
// engine. Command-level rejections are instead represented in Output.Rejected.
func (e *Engine) Apply(cmd Command) (Output, error) {
	if cmd.Seq != e.lastSeq+1 {
		return Output{}, fmt.Errorf("matcher: sequence gap: got %d, want %d", cmd.Seq, e.lastSeq+1)
	}
	if e.lastSeq != 0 && cmd.AtUnix < e.lastAtUnix {
		return Output{}, fmt.Errorf("matcher: timestamp regression: got %d, last %d", cmd.AtUnix, e.lastAtUnix)
	}
	if err := validateCommandShape(cmd); err != nil {
		return Output{}, err
	}

	e.lastSeq = cmd.Seq
	e.lastAtUnix = cmd.AtUnix

	out := Output{Seq: cmd.Seq}
	book := e.books[cmd.ConditionID]
	ctx := newCommandContext(book)
	if book != nil {
		e.sweepExpired(book, cmd.AtUnix, ctx)
	}

	switch cmd.Kind {
	case protocol.PlaceCommand:
		e.applyPlace(cmd, book, ctx, &out)
	case protocol.CancelCommand:
		e.applyCancel(cmd, book, ctx, &out)
	case protocol.ExpireCommand:
		if book == nil {
			out.Rejected = RejectUnknownMarket
		}
	case protocol.SettlementCommand:
		e.applySettlementResult(cmd, book, ctx, &out)
	}

	ctx.finish(&out)
	return out, nil
}

type levelKey struct {
	side BookSide
	tick uint8
}

type commandContext struct {
	book          *orderBook
	touchedOrders map[string]*orderState
	touchedLevels map[levelKey]struct{}
	batchCount    int
}

// nextBatchID numbers batches deterministically within one command: the first
// is batch-<seq>, later ones (only possible for uncross batches following
// settlement finality) are batch-<seq>-2, batch-<seq>-3, and so on.
func (c *commandContext) nextBatchID(seq uint64) string {
	c.batchCount++
	if c.batchCount == 1 {
		return "batch-" + strconv.FormatUint(seq, 10)
	}
	return "batch-" + strconv.FormatUint(seq, 10) + "-" + strconv.Itoa(c.batchCount)
}

func newCommandContext(book *orderBook) *commandContext {
	return &commandContext{
		book:          book,
		touchedOrders: make(map[string]*orderState),
		touchedLevels: make(map[levelKey]struct{}),
	}
}

func (c *commandContext) touchOrder(o *orderState) {
	c.touchedOrders[o.orderHash] = o
}

func (c *commandContext) touchLevel(side BookSide, tick uint8) {
	c.touchedLevels[levelKey{side: side, tick: tick}] = struct{}{}
}

func (c *commandContext) mutateOrder(o *orderState, fn func()) {
	depthDelta := c.book.mutateOrder(o, fn)
	if depthDelta != 0 {
		c.touchLevel(o.normSide, o.normTick)
	}
}

func (c *commandContext) finish(out *Output) {
	if c.book != nil && len(c.touchedLevels) != 0 {
		keys := make([]levelKey, 0, len(c.touchedLevels))
		for key := range c.touchedLevels {
			keys = append(keys, key)
		}
		sort.Slice(keys, func(i, j int) bool {
			if keys[i].side != keys[j].side {
				return keys[i].side < keys[j].side
			}
			return keys[i].tick < keys[j].tick
		})

		c.book.bookSeq++
		changes := make([]protocol.BookLevel, 0, len(keys))
		for _, key := range keys {
			lvl := c.book.level(key.side, key.tick)
			changes = append(changes, protocol.BookLevel{
				Side:   key.side.String(),
				Tick:   key.tick,
				Shares: strconv.FormatInt(lvl.unmatched, 10),
			})
		}
		out.Delta = &protocol.BookDelta{
			ConditionID: c.book.conditionID,
			BookSeq:     strconv.FormatUint(c.book.bookSeq, 10),
			Changes:     changes,
		}
	}

	if len(c.touchedOrders) != 0 {
		hashes := make([]string, 0, len(c.touchedOrders))
		for hash := range c.touchedOrders {
			hashes = append(hashes, hash)
		}
		sort.Strings(hashes)
		out.OrderUpdates = make([]OrderUpdate, 0, len(hashes))
		for _, hash := range hashes {
			out.OrderUpdates = append(out.OrderUpdates, c.touchedOrders[hash].update())
		}
	}
}

// sweepExpired performs the mandatory lazy expiration sweep for one command.
// Only unmatched shares are affected; in-flight pending shares always continue
// to settlement finality.
func (e *Engine) sweepExpired(book *orderBook, atUnix int64, ctx *commandContext) {
	for len(book.expiry) != 0 {
		top := book.expiry[0]
		if top.deadline > atUnix {
			break
		}
		heap.Pop(&book.expiry)
		o := top.order
		if !o.inBook || o.closed || o.unmatched == 0 || o.deadlineUnix > atUnix {
			continue
		}
		amount := o.unmatched
		ctx.mutateOrder(o, func() {
			o.unmatched = 0
			o.closedUnfilled += amount
		})
		ctx.touchOrder(o)
		book.closeIfTerminal(o)
	}
}

func (e *Engine) applyCancel(cmd Command, book *orderBook, ctx *commandContext, out *Output) {
	if book == nil {
		out.Rejected = RejectUnknownOrder
		return
	}
	o, ok := e.orders[cmd.OrderHash]
	if !ok || o.conditionID != cmd.ConditionID {
		out.Rejected = RejectUnknownOrder
		return
	}

	// Cancellation of a closed order is idempotent and is neither an error nor
	// a rejection. The update deliberately reflects the unchanged terminal state.
	ctx.touchOrder(o)
	if o.closed {
		return
	}

	amount := o.unmatched
	ctx.mutateOrder(o, func() {
		o.unmatched = 0
		o.closedUnfilled += amount
		o.canceled = true
	})
	book.closeIfTerminal(o)
}

func (e *Engine) applySettlementResult(cmd Command, book *orderBook, ctx *commandContext, out *Output) {
	input := cmd.Settlement
	batch, ok := e.batches[input.BatchID]
	if !ok || batch.conditionID != cmd.ConditionID || book == nil {
		out.Rejected = RejectUnknownBatch
		return
	}
	if input.Status != protocol.Confirmed && input.Status != protocol.Failed {
		out.Rejected = RejectBadStatus
		return
	}

	if input.Status == protocol.Confirmed {
		if len(input.Restores) != 0 {
			out.Rejected = RejectBadRestores
			return
		}
	} else if !e.validFailedRestores(batch, input.Restores, cmd.AtUnix) {
		out.Rejected = RejectBadRestores
		return
	}

	hashes := sortedBatchHashes(batch)
	if input.Status == protocol.Confirmed {
		for _, hash := range hashes {
			amount := batch.pending[hash]
			o := e.orders[hash]
			if o == nil || o.pending != amount {
				panic("matcher: in-flight batch accounting invariant violated")
			}
			ctx.mutateOrder(o, func() {
				o.pending -= amount
				o.confirmed += amount
				o.frozen = false
			})
			book.closeIfTerminal(o)
			ctx.touchOrder(o)
		}
	} else {
		restores := make(map[string]int64, len(input.Restores))
		for _, restore := range input.Restores {
			restores[restore.OrderHash] = restore.Shares
		}
		for _, hash := range hashes {
			amount := batch.pending[hash]
			restore := restores[hash]
			o := e.orders[hash]
			if o == nil || o.pending != amount {
				panic("matcher: in-flight batch accounting invariant violated")
			}
			wasInBook := o.inBook
			ctx.mutateOrder(o, func() {
				o.pending -= amount
				o.unmatched += restore
				o.closedUnfilled += amount - restore
				o.frozen = false
				if !o.inBook && o.unmatched != 0 {
					// Fully consumed takers are not resting while pending. If the writer
					// restores part of their failed fill, insertion by acceptance sequence
					// reconstructs the FIFO position they would have occupied.
					book.attachByAcceptedSeq(o)
				}
			})
			if restore > 0 && wasInBook {
				// The original deadline heap entry may already have been consumed while
				// the order was a zero-share placeholder. Duplicates are lazy and safe.
				heap.Push(&book.expiry, expiryEntry{deadline: o.deadlineUnix, order: o})
			}
			book.closeIfTerminal(o)
			ctx.touchOrder(o)
		}
	}
	delete(e.batches, input.BatchID)
	e.uncrossBook(cmd, book, ctx, out)
}

// uncrossBook continuously resolves price crosses left behind when frozen
// liquidity becomes active again at settlement finality (MATCHER_DESIGN.md
// §13.1). The later-accepted order of the best crossing pair aggresses as the
// taker, so execution prices match what a continuous market would have
// produced had the freeze never existed. Every uncross batch strictly consumes
// active liquidity, so the loop terminates; a cross that yields no fills is an
// engine invariant violation.
func (e *Engine) uncrossBook(cmd Command, book *orderBook, ctx *commandContext, out *Output) {
	for {
		bidOrder := bestActiveOrder(book, BID)
		askOrder := bestActiveOrder(book, ASK)
		if bidOrder == nil || askOrder == nil || bidOrder.normTick < askOrder.normTick {
			return
		}
		aggressor := bidOrder
		if askOrder.acceptedSeq > bidOrder.acceptedSeq {
			aggressor = askOrder
		}
		fills, _ := collectFills(book, aggressor)
		if len(fills) == 0 {
			panic("matcher: crossed book produced no uncross fills")
		}
		out.Intents = append(out.Intents, e.commitBatch(cmd, book, aggressor, fills, ctx))
	}
}

// bestActiveOrder returns the highest-priority matchable order on one side:
// for bids the highest tick, for asks the lowest, FIFO within the level.
func bestActiveOrder(book *orderBook, side BookSide) *orderState {
	if side == BID {
		for tick := TickMax; tick >= TickMin; tick-- {
			lvl := book.level(side, uint8(tick))
			if lvl.activeQueue.Len() == 0 {
				continue
			}
			if front := lvl.activeQueue.Front(); front != nil {
				return front.Value.(*orderState)
			}
		}
		return nil
	}
	for tick := TickMin; tick <= TickMax; tick++ {
		lvl := book.level(side, uint8(tick))
		if lvl.activeQueue.Len() == 0 {
			continue
		}
		if front := lvl.activeQueue.Front(); front != nil {
			return front.Value.(*orderState)
		}
	}
	return nil
}

// validFailedRestores enforces exact batch coverage plus the restoration
// eligibility boundary of MATCHER_DESIGN.md §13.3: positive restores are only
// legal for resting order types (GTC/GTD) that have not been canceled and have
// not expired by the resolution time. Canceled, expired, and immediate-close
// (FAK/FOK) orders can only ever move failed shares to closedUnfilled. The
// whole restore vector is additionally simulated against MaxLevelShares before
// any mutation: positive restoration is a writer decision, not reserved depth
// capacity, and it may not reintroduce aggregate overflow through settlement.
func (e *Engine) validFailedRestores(batch *batchState, restores []Restore, atUnix int64) bool {
	if len(restores) != len(batch.pending) {
		return false
	}
	book := e.books[batch.conditionID]
	if book == nil {
		return false
	}
	seen := make(map[string]struct{}, len(restores))
	depthAdditions := make(map[levelKey]int64)
	for _, restore := range restores {
		pending, ok := batch.pending[restore.OrderHash]
		if !ok {
			return false
		}
		if _, duplicate := seen[restore.OrderHash]; duplicate {
			return false
		}
		seen[restore.OrderHash] = struct{}{}
		if restore.Shares < 0 || restore.Shares > pending || restore.Shares%SizeStep != 0 {
			return false
		}
		if restore.Shares != 0 {
			o := e.orders[restore.OrderHash]
			if o == nil {
				return false
			}
			if o.timeInForce != GTC && o.timeInForce != GTD {
				return false
			}
			if o.canceled || o.deadlineUnix <= atUnix {
				return false
			}
			// Positive restores are the other operation, besides resting a PLACE
			// residual, that can increase level depth. They are writer-controlled
			// input rather than a reserved right: validate the whole vector before
			// mutation so an over-cap restoration rejects atomically as BAD_RESTORES.
			// Zero restoration remains available in every state, so the batch can
			// still be finalized without violating the anti-abuse invariant.
			key := levelKey{side: o.normSide, tick: o.normTick}
			if restore.Shares > MaxLevelShares-depthAdditions[key] {
				return false
			}
			depthAdditions[key] += restore.Shares
		}
	}
	for key, added := range depthAdditions {
		lvl := book.level(key.side, key.tick)
		if lvl.unmatched < 0 || lvl.unmatched > MaxLevelShares-added {
			return false
		}
	}
	return true
}

func sortedBatchHashes(batch *batchState) []string {
	hashes := make([]string, 0, len(batch.pending))
	for hash := range batch.pending {
		hashes = append(hashes, hash)
	}
	sort.Strings(hashes)
	return hashes
}
