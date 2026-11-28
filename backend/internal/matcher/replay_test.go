package matcher

import (
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"strconv"
	"testing"

	"predictmarket/internal/protocol"
)

var replayConditions = []string{"cond-alpha", "cond-beta", "cond-gamma"}

type replayCoverage struct {
	placesAccepted       int
	cancelsAccepted      int
	expireCommands       int
	expireSweeps         int
	intents              int
	matchesByKind        [3]int
	confirmedBatches     int
	failedBatches        int
	fullRestores         int
	partialRestores      int
	zeroRestores         int
	batchesWithPositive  int
	fokAccepted          int
	fokRejected          int
	fakAccepted          int
	partials             int
	uncrossIntents       int
	uncrossCommands      int
	multiUncrossCommands int
	conditionsMatched    map[string]int
	accounts             map[string]int
}

type generatorOrder struct {
	hash        string
	conditionID string
	tif         TIF
	closed      bool
	unmatched   int64
	pending     int64
}

type generatorBatch struct {
	conditionID  string
	participants map[string]int64
}

type commandGenerator struct {
	t            *testing.T
	e            *Engine
	rng          *rand.Rand
	seq          uint64
	at           int64
	orderCounter int

	orders      map[string]*generatorOrder
	orderHashes []string
	batches     map[string]*generatorBatch
	batchIDs    []string
	commands    []Command
	outputs     []Output
	coverage    replayCoverage
}

func generateMixedCommandLog(t *testing.T, count int) (Snapshot, []Command, []Output, replayCoverage) {
	t.Helper()
	return generateMixedCommandLogWithSeed(t, count, 0x5eed1234)
}

func generateMixedCommandLogWithSeed(t *testing.T, count int, seed int64) (Snapshot, []Command, []Output, replayCoverage) {
	t.Helper()
	e := NewEngine(replayConditions...)
	initial := e.Snapshot()
	g := &commandGenerator{
		t:        t,
		e:        e,
		rng:      rand.New(rand.NewSource(seed)),
		at:       10_000,
		orders:   make(map[string]*generatorOrder),
		batches:  make(map[string]*generatorBatch),
		coverage: replayCoverage{conditionsMatched: make(map[string]int), accounts: make(map[string]int)},
	}

	for len(g.commands) < count {
		g.generateOne()
	}
	return initial, g.commands, g.outputs, g.coverage
}

func (g *commandGenerator) nextSeq() uint64 {
	g.seq++
	return g.seq
}

func (g *commandGenerator) generateOne() {
	roll := g.rng.Intn(100)
	switch {
	case roll < 62:
		g.generatePlace()
	case roll < 74:
		if !g.generateCancel() {
			g.generateExpire()
		}
	case roll < 84:
		g.generateExpire()
	default:
		if !g.generateSettlement() {
			g.generatePlace()
		}
	}
}

func (g *commandGenerator) condition() string {
	return replayConditions[g.rng.Intn(len(replayConditions))]
}

func (g *commandGenerator) maybeAdvanceTime() {
	if g.rng.Intn(100) < 18 {
		g.at++
	}
}

func (g *commandGenerator) generatePlace() {
	g.maybeAdvanceTime()
	conditionID := g.condition()
	token := YES
	if g.rng.Intn(2) == 1 {
		token = NO
	}
	side := protocol.Buy
	if g.rng.Intn(2) == 1 {
		side = protocol.Sell
	}
	// A central-price bias keeps the mixed load match-heavy while still using
	// all four token/side combinations and both ordinary and immediate-or-cancel
	// order types.
	tick := uint8(25 + g.rng.Intn(51))
	if g.rng.Intn(100) < 8 {
		tick = uint8(1 + g.rng.Intn(99))
	}
	shareUnits := int64(1 + g.rng.Intn(12))
	if g.rng.Intn(100) < 15 {
		shareUnits = int64(15 + g.rng.Intn(45))
	}

	tifRoll := g.rng.Intn(100)
	tif := GTC
	switch {
	case tifRoll < 68:
		tif = GTC
	case tifRoll < 78:
		tif = GTD
	case tifRoll < 89:
		tif = FAK
	default:
		tif = FOK
	}
	lifetime := int64(500 + g.rng.Intn(1_500))
	if tif == GTD || g.rng.Intn(100) < 18 {
		lifetime = int64(5 + g.rng.Intn(80))
	}

	g.orderCounter++
	hash := fmt.Sprintf("ord-%05d", g.orderCounter)
	maker := fmt.Sprintf("acct-%02d", g.rng.Intn(16))
	place := makePlace(hash, maker, token, side, tick, shareUnits, g.at+lifetime, tif)
	cmd := Command{
		Seq:         g.nextSeq(),
		AtUnix:      g.at,
		ConditionID: conditionID,
		Kind:        protocol.PlaceCommand,
		Place:       place,
	}
	candidate := &generatorOrder{hash: hash, conditionID: conditionID, tif: tif, unmatched: place.Shares}
	out := g.apply(cmd, candidate)
	if out.Rejected == "" {
		g.coverage.placesAccepted++
		g.coverage.accounts[maker]++
		if tif == FOK {
			g.coverage.fokAccepted++
		}
		if tif == FAK {
			g.coverage.fakAccepted++
		}
	} else if out.Rejected == RejectFOKUnfilled {
		g.coverage.fokRejected++
	} else if out.Rejected != "" {
		g.t.Fatalf("generated valid-looking place %s rejected: %s", hash, out.Rejected)
	}
}

func (g *commandGenerator) generateCancel() bool {
	candidates := make([]string, 0, len(g.orderHashes))
	for _, hash := range g.orderHashes {
		o := g.orders[hash]
		if o != nil && !o.closed && o.unmatched > 0 {
			candidates = append(candidates, hash)
		}
	}
	if len(candidates) == 0 {
		return false
	}
	hash := candidates[g.rng.Intn(len(candidates))]
	o := g.orders[hash]
	g.maybeAdvanceTime()
	cmd := Command{
		Seq:         g.nextSeq(),
		AtUnix:      g.at,
		ConditionID: o.conditionID,
		Kind:        protocol.CancelCommand,
		OrderHash:   hash,
	}
	out := g.apply(cmd, nil)
	if out.Rejected == "" {
		g.coverage.cancelsAccepted++
	}
	return true
}

func (g *commandGenerator) generateExpire() {
	g.at += int64(1 + g.rng.Intn(4))
	conditionID := g.condition()
	cmd := Command{
		Seq:         g.nextSeq(),
		AtUnix:      g.at,
		ConditionID: conditionID,
		Kind:        protocol.ExpireCommand,
	}
	g.coverage.expireCommands++
	out := g.apply(cmd, nil)
	if len(out.OrderUpdates) != 0 {
		g.coverage.expireSweeps++
	}
}

func (g *commandGenerator) generateSettlement() bool {
	if len(g.batchIDs) == 0 {
		return false
	}
	batchID := g.batchIDs[g.rng.Intn(len(g.batchIDs))]
	batch := g.batches[batchID]
	if batch == nil {
		return false
	}
	g.maybeAdvanceTime()
	failed := g.rng.Intn(100) < 38
	status := protocol.Confirmed
	var restores []Restore
	if failed {
		status = protocol.Failed
		hashes := make([]string, 0, len(batch.participants))
		for hash := range batch.participants {
			hashes = append(hashes, hash)
		}
		sort.Strings(hashes)
		positive := false
		for _, hash := range hashes {
			amount := batch.participants[hash]
			shareUnits := amount / SizeStep
			var restoreUnits int64
			participant := g.e.orders[hash]
			eligible := participant != nil &&
				(participant.timeInForce == GTC || participant.timeInForce == GTD) &&
				!participant.canceled &&
				participant.deadlineUnix > g.at
			if !eligible {
				// MATCHER_DESIGN.md §13.3 makes this boundary mandatory rather than
				// writer-policy-only: canceled, expired, and immediate-close orders
				// may not receive positive restores. A realistic writer therefore
				// requests zero for them; asking for more would reject the batch.
				restoreUnits = 0
				g.coverage.zeroRestores++
			} else {
				switch mode := g.rng.Intn(10); {
				case mode < 3:
					restoreUnits = 0
					g.coverage.zeroRestores++
				case mode < 7:
					restoreUnits = shareUnits
					g.coverage.fullRestores++
				default:
					restoreUnits = g.rng.Int63n(shareUnits + 1)
					if restoreUnits == 0 {
						g.coverage.zeroRestores++
					} else if restoreUnits == shareUnits {
						g.coverage.fullRestores++
					} else {
						g.coverage.partialRestores++
					}
				}
			}
			restore := restoreUnits * SizeStep
			if restore > 0 {
				positive = true
			}
			restores = append(restores, Restore{OrderHash: hash, Shares: restore})
		}
		if positive {
			g.coverage.batchesWithPositive++
		}
	}

	cmd := Command{
		Seq:         g.nextSeq(),
		AtUnix:      g.at,
		ConditionID: batch.conditionID,
		Kind:        protocol.SettlementCommand,
		Settlement:  &SettlementResultInput{BatchID: batchID, Status: status, Restores: restores},
	}
	out := g.apply(cmd, nil)
	if out.Rejected != "" {
		g.t.Fatalf("generated invalid settlement for %s: %s", batchID, out.Rejected)
	}
	if failed {
		g.coverage.failedBatches++
	} else {
		g.coverage.confirmedBatches++
	}
	delete(g.batches, batchID)
	for i, id := range g.batchIDs {
		if id == batchID {
			g.batchIDs = append(g.batchIDs[:i], g.batchIDs[i+1:]...)
			break
		}
	}
	return true
}

func (g *commandGenerator) apply(cmd Command, candidate *generatorOrder) Output {
	out, err := g.e.Apply(cmd)
	if err != nil {
		g.t.Fatalf("generated command %d (%s) returned error: %v", cmd.Seq, cmd.Kind, err)
	}
	g.commands = append(g.commands, cmd)
	g.outputs = append(g.outputs, out)

	if candidate != nil && out.Rejected == "" {
		g.orders[candidate.hash] = candidate
		g.orderHashes = append(g.orderHashes, candidate.hash)
	}
	for _, update := range out.OrderUpdates {
		if o := g.orders[update.OrderHash]; o != nil {
			o.unmatched = update.UnmatchedShares
			o.pending = update.PendingShares
			o.closed = update.Closed
		}
	}

	if cmd.Kind == protocol.SettlementCommand && len(out.Intents) != 0 {
		// Settlement finality itself never recreates the settled intent; every
		// intent attached to such a command is an uncross batch. Register each
		// one below because all of them are independently settleable.
		g.coverage.uncrossCommands++
		g.coverage.uncrossIntents += len(out.Intents)
		if len(out.Intents) > 1 {
			g.coverage.multiUncrossCommands++
		}
	}
	for _, intent := range out.Intents {
		participants := make(map[string]int64, len(intent.Fills)+1)
		var takerPending int64
		for _, fill := range intent.Fills {
			shares, err := strconv.ParseInt(fill.Shares, 10, 64)
			if err != nil {
				g.t.Fatalf("bad fill shares %q: %v", fill.Shares, err)
			}
			participants[fill.Maker.OrderHash] += shares
			takerPending += shares
			g.coverage.matchesByKind[fill.Kind]++
		}
		participants[intent.Taker.OrderHash] = takerPending
		g.batches[intent.BatchID] = &generatorBatch{conditionID: intent.ConditionID, participants: participants}
		g.batchIDs = append(g.batchIDs, intent.BatchID)
		g.coverage.intents++
		g.coverage.conditionsMatched[intent.ConditionID]++
		if update := findGeneratedUpdate(out, intent.Taker.OrderHash); update != nil && update.PendingShares > 0 && (update.UnmatchedShares > 0 || update.ClosedUnfilledShares > 0) {
			g.coverage.partials++
		}
	}
	return out
}

func findGeneratedUpdate(out Output, hash string) *OrderUpdate {
	for i := range out.OrderUpdates {
		if out.OrderUpdates[i].OrderHash == hash {
			return &out.OrderUpdates[i]
		}
	}
	return nil
}

func TestDeterministicReplay10000(t *testing.T) {
	initial, commands, wantOutputs, coverage := generateMixedCommandLog(t, 10_000)
	if len(commands) != 10_000 || len(wantOutputs) != 10_000 {
		t.Fatalf("generated %d commands and %d outputs", len(commands), len(wantOutputs))
	}
	assertReplayCoverage(t, coverage)
	t.Logf("fixed-seed generator coverage: %+v", coverage)

	replayed, captures, finalHash := replayCommands(t, initial, commands, map[int]bool{2_500: true, 5_000: true, 7_500: true})
	for i := range wantOutputs {
		if !reflect.DeepEqual(wantOutputs[i], replayed[i]) {
			t.Fatalf("output mismatch at index %d seq %d\nwant: %#v\ngot:  %#v", i, commands[i].Seq, wantOutputs[i], replayed[i])
		}
	}

	original := NewEngine(replayConditions...)
	for _, cmd := range commands {
		if _, err := original.Apply(cmd); err != nil {
			t.Fatalf("original replay apply seq %d: %v", cmd.Seq, err)
		}
	}
	if original.StateHash() != finalHash {
		t.Fatalf("final state hash mismatch: original %x replay %x", original.StateHash(), finalHash)
	}

	for _, point := range []int{2_500, 5_000, 7_500} {
		snapshot, ok := captures[point]
		if !ok {
			t.Fatalf("missing intermediate snapshot at %d", point)
		}
		t.Run(fmt.Sprintf("tail-from-%d", point), func(t *testing.T) {
			tail, _, tailHash := replayCommands(t, snapshot, commands[point:], nil)
			for i := range tail {
				wantIndex := point + i
				if !reflect.DeepEqual(wantOutputs[wantIndex], tail[i]) {
					t.Fatalf("tail output mismatch at index %d seq %d\nwant: %#v\ngot:  %#v", wantIndex, commands[wantIndex].Seq, wantOutputs[wantIndex], tail[i])
				}
			}
			if tailHash != finalHash {
				t.Fatalf("tail final hash mismatch at %d: tail %x full %x", point, tailHash, finalHash)
			}
		})
	}
}

func replayCommands(t *testing.T, initial Snapshot, commands []Command, capturePoints map[int]bool) ([]Output, map[int]Snapshot, [32]byte) {
	t.Helper()
	e, err := RestoreSnapshot(initial)
	if err != nil {
		t.Fatalf("restore replay snapshot: %v", err)
	}
	outputs := make([]Output, 0, len(commands))
	var captures map[int]Snapshot
	if capturePoints != nil {
		captures = make(map[int]Snapshot, len(capturePoints))
	}
	for i, cmd := range commands {
		out, err := e.Apply(cmd)
		if err != nil {
			t.Fatalf("replay command index %d seq %d: %v", i, cmd.Seq, err)
		}
		outputs = append(outputs, out)
		if capturePoints != nil && capturePoints[i+1] {
			captures[i+1] = e.Snapshot()
		}
	}
	return outputs, captures, e.StateHash()
}

func assertReplayCoverage(t *testing.T, coverage replayCoverage) {
	t.Helper()
	checks := []struct {
		name string
		got  int
	}{
		{"accepted places", coverage.placesAccepted},
		{"accepted cancels", coverage.cancelsAccepted},
		{"expire sweeps", coverage.expireSweeps},
		{"intents", coverage.intents},
		{"complementary fills", coverage.matchesByKind[protocol.Complementary]},
		{"mint fills", coverage.matchesByKind[protocol.Mint]},
		{"merge fills", coverage.matchesByKind[protocol.Merge]},
		{"confirmed batches", coverage.confirmedBatches},
		{"failed batches", coverage.failedBatches},
		{"full restores", coverage.fullRestores},
		{"partial restores", coverage.partialRestores},
		{"zero restores", coverage.zeroRestores},
		{"batches with positive restore", coverage.batchesWithPositive},
		{"accepted FOK", coverage.fokAccepted},
		{"rejected FOK", coverage.fokRejected},
		{"accepted FAK", coverage.fakAccepted},
		{"partial immediate executions", coverage.partials},
		{"settlement uncross commands", coverage.uncrossCommands},
		{"settlement uncross intents", coverage.uncrossIntents},
	}
	for _, check := range checks {
		if check.got == 0 {
			t.Fatalf("fixed-seed replay generator did not cover %s", check.name)
		}
	}
	if len(coverage.conditionsMatched) < 2 {
		t.Fatalf("fixed-seed replay matched in only %d books", len(coverage.conditionsMatched))
	}
	if len(coverage.accounts) < 8 {
		t.Fatalf("fixed-seed replay used only %d accounts", len(coverage.accounts))
	}
}
