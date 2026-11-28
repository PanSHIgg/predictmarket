// Package matcher implements the deterministic in-memory matching engine for
// PredictMarket binary order books.
//
// The engine is a pure state machine. It does not read clocks, randomness,
// files, networks, or databases, and it does not start goroutines. Every input
// is an explicit Command carrying a global sequence number and timestamp.
// Re-applying the same command stream therefore reproduces the same outputs,
// snapshots, and state hash.
//
// Each binary condition has one order book in YES price coordinates. YES/NO
// and BUY/SELL combinations are normalized as specified in MATCHER_DESIGN.md.
// Execution prices are maker prices. Settlement payloads are passed through as
// protocol.SignedOrder values; authentication, balances, persistence, and
// broadcasting are writer-layer concerns.
//
// Deterministic output ordering choices made by this implementation:
//   - OrderUpdates are sorted by order hash.
//   - BookDelta changes are sorted by normalized side (BID before ASK) and then
//     by ascending tick.
//   - If a writer restores shares for a fully consumed taker that never had a
//     resting queue node, restoration inserts it by its original acceptance
//     sequence. Orders that already had queue nodes never move.
//
// Settlement finality runs the uncross loop of MATCHER_DESIGN.md §13.1: frozen
// liquidity made active again can cross orders that rested during the freeze,
// and the loop matches those pairs with the later-accepted order as taker at
// maker prices. One settlement command can therefore carry several intents in
// Output.Intents, numbered batch-<seq>, batch-<seq>-2, and so on. Participants
// of each uncross batch refreeze, so a displayed price cross whose orders are
// frozen is stable until the next finality; the loop only scans active
// liquidity and always terminates.
//
// Restoration eligibility is enforced by the engine (MATCHER_DESIGN.md §13.3):
// positive restores require a resting order type (GTC/GTD) that is neither
// canceled nor expired at the resolution time. Shares are always int64 minimal
// units and positive order sizes are aligned to SizeStep. Batch restores are
// also required to be SizeStep-aligned so the invariant is preserved for every
// possible writer decision. Level depth aggregates are exact accounting
// counters rather than saturating display values. Every normalized price level
// is bounded by MaxLevelShares: a GTC/GTD PLACE residual that would cross the
// bound is rejected atomically with LEVEL_FULL, and a failed-settlement restore
// vector that would cross it is rejected atomically with BAD_RESTORES. The
// bound is an anti-abuse invariant far above plausible economic depth, not a
// business limit. Snapshot restoration rejects an already over-cap level as
// corrupt input rather than tolerating a state the fixed engine cannot create.
// Matchability is derived from the active-order queue rather than those
// counters, so aggregate bookkeeping can never hide liquidity that is actually
// present.
package matcher
