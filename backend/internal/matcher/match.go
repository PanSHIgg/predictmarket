package matcher

import (
	"strconv"

	"predictmarket/internal/protocol"
)

type proposedFill struct {
	maker  *orderState
	shares int64
	kind   protocol.MatchKind
}

func validatePlace(e *Engine, book *orderBook, cmd Command) string {
	p := cmd.Place
	if book == nil {
		return RejectUnknownMarket
	}
	if !validToken(p.Token) {
		return RejectBadToken
	}
	if !validSide(p.Side) {
		return RejectBadSide
	}
	if p.Tick < TickMin || p.Tick > TickMax {
		return RejectBadTick
	}
	if p.Shares <= 0 || p.Shares%SizeStep != 0 || p.Shares > MaxOrderShares {
		return RejectBadShares
	}
	if p.DeadlineUnix <= cmd.AtUnix {
		return RejectExpired
	}
	if _, exists := e.orders[p.OrderHash]; exists {
		return RejectDuplicate
	}
	if !validTIF(p.TimeInForce) {
		return RejectBadTIF
	}
	return ""
}

func matchKind(taker, maker *orderState) protocol.MatchKind {
	if taker.token == maker.token {
		if taker.side != maker.side {
			return protocol.Complementary
		}
		panic("matcher: same-token same-side orders crossed normalized book")
	}
	if taker.side == protocol.Buy && maker.side == protocol.Buy {
		return protocol.Mint
	}
	if taker.side == protocol.Sell && maker.side == protocol.Sell {
		return protocol.Merge
	}
	panic("matcher: different-token different-side orders crossed normalized book")
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// collectFills is a read-only matching simulation. It is used both for FOK
// preflight and as the commit plan for the other time-in-force modes.
func collectFills(book *orderBook, taker *orderState) ([]proposedFill, int64) {
	fills := make([]proposedFill, 0, MaxFillsPerBatch)
	remaining := taker.unmatched

	scanLevel := func(side BookSide, tick uint8) {
		if remaining == 0 || len(fills) == MaxFillsPerBatch {
			return
		}
		lvl := book.level(side, tick)
		if lvl.activeQueue.Len() == 0 {
			return
		}
		for element := lvl.activeQueue.Front(); element != nil; element = element.Next() {
			maker := element.Value.(*orderState)
			if maker.closed || !maker.inBook || maker.frozen || maker.unmatched <= 0 {
				continue
			}
			shares := minInt64(remaining, maker.unmatched)
			fills = append(fills, proposedFill{
				maker:  maker,
				shares: shares,
				kind:   matchKind(taker, maker),
			})
			remaining -= shares
			if remaining == 0 || len(fills) == MaxFillsPerBatch {
				break
			}
		}
	}

	if taker.normSide == BID {
		for tick := TickMin; tick <= int(taker.normTick); tick++ {
			scanLevel(ASK, uint8(tick))
			if remaining == 0 || len(fills) == MaxFillsPerBatch {
				break
			}
		}
	} else {
		for tick := TickMax; tick >= int(taker.normTick); tick-- {
			scanLevel(BID, uint8(tick))
			if remaining == 0 || len(fills) == MaxFillsPerBatch {
				break
			}
		}
	}
	return fills, taker.unmatched - remaining
}

func (e *Engine) applyPlace(cmd Command, book *orderBook, ctx *commandContext, out *Output) {
	if rejection := validatePlace(e, book, cmd); rejection != "" {
		out.Rejected = rejection
		return
	}
	p := cmd.Place
	taker := newOrderState(cmd, p)
	fills, matchedShares := collectFills(book, taker)

	if p.TimeInForce == FOK && matchedShares < p.Shares {
		// FOK preflight failure is a complete no-op apart from the mandatory
		// expiration sweep. In particular the hash is not consumed.
		out.Rejected = RejectFOKUnfilled
		return
	}

	// The level cap applies to the exact residual that can rest, not to the
	// full signed size. In particular a fully consumed taker does not consume
	// depth capacity merely because it might later be restored; restoration is
	// a separate writer input and is cap-checked at settlement finality. The
	// check is still admission-time and atomic: collectFills is read-only, and
	// no hash, intent, custody, or queue state has been consumed yet.
	if (p.TimeInForce == GTC || p.TimeInForce == GTD) && matchedShares < p.Shares {
		restingShares := p.Shares - matchedShares
		if !book.canAddDepth(taker.normSide, taker.normTick, restingShares) {
			out.Rejected = RejectLevelFull
			return
		}
	}

	// From here the order is accepted, even when it closes immediately as a
	// no-fill FAK. Its hash is therefore consumed permanently.
	e.orders[taker.orderHash] = taker
	book.orders[taker.orderHash] = taker
	ctx.touchOrder(taker)

	if len(fills) != 0 {
		out.Intents = append(out.Intents, e.commitBatch(cmd, book, taker, fills, ctx))
		if taker.timeInForce == FAK {
			// FAK immediately closes whatever the same command could not fill.
			leftover := taker.unmatched
			taker.unmatched = 0
			taker.closedUnfilled += leftover
		}

		// Only GTC/GTD residual liquidity rests. Fully consumed takers and all
		// FAK/FOK takers stay out of the queue while pending; if the writer later
		// restores shares after a failure, settlement handling inserts them by
		// original acceptance sequence.
		if (taker.timeInForce == GTC || taker.timeInForce == GTD) && taker.unmatched > 0 {
			ctx.mutateOrder(taker, func() {
				book.attach(taker)
			})
		}
		return
	}

	switch taker.timeInForce {
	case GTC, GTD:
		ctx.mutateOrder(taker, func() {
			book.attach(taker)
		})
	case FAK:
		leftover := taker.unmatched
		taker.unmatched = 0
		taker.closedUnfilled += leftover
		book.closeIfTerminal(taker)
	case FOK:
		// Unreachable for a positive valid order: either preflight filled it in
		// full and len(fills) != 0, or applyPlace returned FOK_UNFILLED above.
		panic("matcher: accepted FOK order had no fills")
	}
}

// commitBatch atomically moves the planned shares from unmatched to pending
// and constructs the single settlement intent belonging to this PLACE command.
func (e *Engine) commitBatch(cmd Command, book *orderBook, taker *orderState, fills []proposedFill, ctx *commandContext) *protocol.SettlementIntent {
	participants := make(map[string]int64, len(fills)+1)
	intentFills := make([]protocol.MakerFill, 0, len(fills))
	var takerMatched int64

	for _, fill := range fills {
		maker := fill.maker
		if fill.shares <= 0 || fill.shares%SizeStep != 0 || maker.unmatched < fill.shares || taker.unmatched < fill.shares {
			panic("matcher: invalid fill plan")
		}

		ctx.mutateOrder(maker, func() {
			maker.unmatched -= fill.shares
			maker.pending += fill.shares
			maker.frozen = true
		})
		ctx.touchOrder(maker)

		// The taker goes through the same aggregate accounting. In the PLACE
		// path it is not in the book yet, so the depth delta is zero; in the
		// uncross path it is a resting order whose level depth must shrink.
		ctx.mutateOrder(taker, func() {
			taker.unmatched -= fill.shares
			taker.pending += fill.shares
			taker.frozen = true
		})
		takerMatched += fill.shares

		participants[maker.orderHash] += fill.shares
		intentFills = append(intentFills, protocol.MakerFill{
			Maker:        maker.signed,
			Shares:       strconv.FormatInt(fill.shares, 10),
			YesPriceTick: maker.normTick,
			Kind:         fill.kind,
		})
	}
	participants[taker.orderHash] = takerMatched
	// PLACE already touches a newly accepted taker, but an uncross taker is a
	// resting order that may not belong to the batch being resolved. Register it
	// here so writers receive its post-uncross custody and freeze state.
	ctx.touchOrder(taker)

	batchID := ctx.nextBatchID(cmd.Seq)
	e.batches[batchID] = &batchState{
		batchID:     batchID,
		conditionID: cmd.ConditionID,
		pending:     participants,
	}
	return &protocol.SettlementIntent{
		BatchID:     batchID,
		ConditionID: cmd.ConditionID,
		Taker:       taker.signed,
		Fills:       intentFills,
	}
}
