package matcher

import (
	"container/heap"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"

	"predictmarket/internal/protocol"
)

const SnapshotVersion = 1

// Snapshot is the complete deterministic matcher state. All slices that are
// derived from maps are sorted before serialization, so json.Marshal of two
// equal snapshots is byte-for-byte identical.
type Snapshot struct {
	Version         int             `json:"version"`
	LastSeq         uint64          `json:"lastSeq"`
	LastAtUnix      int64           `json:"lastAtUnix"`
	Markets         []string        `json:"markets"`
	Books           []BookSnapshot  `json:"books"`
	Batches         []BatchSnapshot `json:"batches"`
	SeenOrderHashes []string        `json:"seenOrderHashes"`
}

type BookSnapshot struct {
	ConditionID string          `json:"conditionId"`
	BookSeq     uint64          `json:"bookSeq"`
	Orders      []OrderSnapshot `json:"orders"`
	Levels      []LevelSnapshot `json:"levels"`
}

type LevelSnapshot struct {
	Side        BookSide `json:"side"`
	Tick        uint8    `json:"tick"`
	OrderHashes []string `json:"orderHashes"`
}

type OrderSnapshot struct {
	OrderHash            string               `json:"orderHash"`
	ConditionID          string               `json:"conditionId"`
	Maker                string               `json:"maker"`
	Token                TokenSide            `json:"token"`
	Side                 protocol.Side        `json:"side"`
	Tick                 uint8                `json:"tick"`
	Shares               int64                `json:"shares"`
	DeadlineUnix         int64                `json:"deadlineUnix"`
	TimeInForce          TIF                  `json:"timeInForce"`
	Signed               protocol.SignedOrder `json:"signed"`
	AcceptedSeq          uint64               `json:"acceptedSeq"`
	UnmatchedShares      int64                `json:"unmatchedShares"`
	PendingShares        int64                `json:"pendingShares"`
	ConfirmedShares      int64                `json:"confirmedShares"`
	ClosedUnfilledShares int64                `json:"closedUnfilledShares"`
	InBook               bool                 `json:"inBook"`
	Frozen               bool                 `json:"frozen"`
	Canceled             bool                 `json:"canceled"`
	Closed               bool                 `json:"closed"`
}

type BatchSnapshot struct {
	BatchID     string                     `json:"batchId"`
	ConditionID string                     `json:"conditionId"`
	Pending     []BatchParticipantSnapshot `json:"pending"`
}

type BatchParticipantSnapshot struct {
	OrderHash string `json:"orderHash"`
	Shares    int64  `json:"shares"`
}

// Snapshot captures a deep, JSON-serializable copy of the engine state.
func (e *Engine) Snapshot() Snapshot {
	markets := make([]string, 0, len(e.books))
	for conditionID := range e.books {
		markets = append(markets, conditionID)
	}
	sort.Strings(markets)

	seen := make([]string, 0, len(e.orders))
	for hash := range e.orders {
		seen = append(seen, hash)
	}
	sort.Strings(seen)

	ordersByCondition := make(map[string][]OrderSnapshot, len(markets))
	for _, hash := range seen {
		o := e.orders[hash]
		ordersByCondition[o.conditionID] = append(ordersByCondition[o.conditionID], OrderSnapshot{
			OrderHash:            o.orderHash,
			ConditionID:          o.conditionID,
			Maker:                o.maker,
			Token:                o.token,
			Side:                 o.side,
			Tick:                 o.tick,
			Shares:               o.shares,
			DeadlineUnix:         o.deadlineUnix,
			TimeInForce:          o.timeInForce,
			Signed:               o.signed,
			AcceptedSeq:          o.acceptedSeq,
			UnmatchedShares:      o.unmatched,
			PendingShares:        o.pending,
			ConfirmedShares:      o.confirmed,
			ClosedUnfilledShares: o.closedUnfilled,
			InBook:               o.inBook,
			Frozen:               o.frozen,
			Canceled:             o.canceled,
			Closed:               o.closed,
		})
	}

	books := make([]BookSnapshot, 0, len(markets))
	for _, conditionID := range markets {
		book := e.books[conditionID]
		bs := BookSnapshot{
			ConditionID: conditionID,
			BookSeq:     book.bookSeq,
			Orders:      ordersByCondition[conditionID],
		}
		for _, side := range []BookSide{BID, ASK} {
			for tick := TickMin; tick <= TickMax; tick++ {
				lvl := book.level(side, uint8(tick))
				if lvl.queue.Len() == 0 {
					continue
				}
				ls := LevelSnapshot{Side: side, Tick: uint8(tick)}
				for element := lvl.queue.Front(); element != nil; element = element.Next() {
					ls.OrderHashes = append(ls.OrderHashes, element.Value.(*orderState).orderHash)
				}
				bs.Levels = append(bs.Levels, ls)
			}
		}
		books = append(books, bs)
	}

	batchIDs := make([]string, 0, len(e.batches))
	for batchID := range e.batches {
		batchIDs = append(batchIDs, batchID)
	}
	sort.Strings(batchIDs)
	batches := make([]BatchSnapshot, 0, len(batchIDs))
	for _, batchID := range batchIDs {
		batch := e.batches[batchID]
		participants := make([]BatchParticipantSnapshot, 0, len(batch.pending))
		for _, hash := range sortedBatchHashes(batch) {
			participants = append(participants, BatchParticipantSnapshot{
				OrderHash: hash,
				Shares:    batch.pending[hash],
			})
		}
		batches = append(batches, BatchSnapshot{
			BatchID:     batch.batchID,
			ConditionID: batch.conditionID,
			Pending:     participants,
		})
	}

	return Snapshot{
		Version:         SnapshotVersion,
		LastSeq:         e.lastSeq,
		LastAtUnix:      e.lastAtUnix,
		Markets:         markets,
		Books:           books,
		Batches:         batches,
		SeenOrderHashes: seen,
	}
}

// RestoreSnapshot reconstructs an engine from Snapshot. The expiry heap is
// rebuilt from live book orders; stale lazy heap entries are not semantic
// state and do not need to be serialized.
func RestoreSnapshot(snapshot Snapshot) (*Engine, error) {
	if snapshot.Version != SnapshotVersion {
		return nil, fmt.Errorf("matcher: unsupported snapshot version %d", snapshot.Version)
	}
	e := &Engine{
		lastSeq:    snapshot.LastSeq,
		lastAtUnix: snapshot.LastAtUnix,
		books:      make(map[string]*orderBook, len(snapshot.Markets)),
		orders:     make(map[string]*orderState),
		batches:    make(map[string]*batchState),
	}
	for _, conditionID := range snapshot.Markets {
		if conditionID == "" {
			return nil, fmt.Errorf("matcher: snapshot contains empty market id")
		}
		if _, exists := e.books[conditionID]; exists {
			return nil, fmt.Errorf("matcher: snapshot duplicates market %q", conditionID)
		}
		e.books[conditionID] = newOrderBook(conditionID)
	}

	bookSnapshots := make(map[string]BookSnapshot, len(snapshot.Books))
	for _, bookSnapshot := range snapshot.Books {
		if _, ok := e.books[bookSnapshot.ConditionID]; !ok {
			return nil, fmt.Errorf("matcher: snapshot has unregistered book %q", bookSnapshot.ConditionID)
		}
		if _, duplicate := bookSnapshots[bookSnapshot.ConditionID]; duplicate {
			return nil, fmt.Errorf("matcher: snapshot duplicates book %q", bookSnapshot.ConditionID)
		}
		bookSnapshots[bookSnapshot.ConditionID] = bookSnapshot
	}
	if len(bookSnapshots) != len(e.books) {
		return nil, fmt.Errorf("matcher: snapshot market/catalog mismatch")
	}

	// First pass: recreate every order object, including closed orders needed
	// for global hash de-duplication.
	for _, bookSnapshot := range snapshot.Books {
		book := e.books[bookSnapshot.ConditionID]
		book.bookSeq = bookSnapshot.BookSeq
		for _, os := range bookSnapshot.Orders {
			if os.ConditionID != bookSnapshot.ConditionID {
				return nil, fmt.Errorf("matcher: order %q has wrong condition in snapshot", os.OrderHash)
			}
			if !validToken(os.Token) || !validSide(os.Side) || !validTIF(os.TimeInForce) {
				return nil, fmt.Errorf("matcher: order %q has invalid enum in snapshot", os.OrderHash)
			}
			if os.Tick < TickMin || os.Tick > TickMax || os.Shares <= 0 || os.Shares%SizeStep != 0 || os.Shares > MaxOrderShares {
				return nil, fmt.Errorf("matcher: order %q has invalid size or tick in snapshot", os.OrderHash)
			}
			if os.AcceptedSeq == 0 || os.AcceptedSeq > snapshot.LastSeq {
				return nil, fmt.Errorf("matcher: order %q has invalid acceptance sequence in snapshot", os.OrderHash)
			}
			if _, duplicate := e.orders[os.OrderHash]; duplicate {
				return nil, fmt.Errorf("matcher: snapshot duplicates order %q", os.OrderHash)
			}
			normSide, normTick := normalizeOrder(os.Token, os.Side, os.Tick)
			o := &orderState{
				orderHash:      os.OrderHash,
				conditionID:    os.ConditionID,
				maker:          os.Maker,
				token:          os.Token,
				side:           os.Side,
				tick:           os.Tick,
				normSide:       normSide,
				normTick:       normTick,
				shares:         os.Shares,
				deadlineUnix:   os.DeadlineUnix,
				timeInForce:    os.TimeInForce,
				signed:         os.Signed,
				acceptedSeq:    os.AcceptedSeq,
				unmatched:      os.UnmatchedShares,
				pending:        os.PendingShares,
				confirmed:      os.ConfirmedShares,
				closedUnfilled: os.ClosedUnfilledShares,
				inBook:         os.InBook,
				frozen:         os.Frozen,
				canceled:       os.Canceled,
				closed:         os.Closed,
			}
			if !o.accountingConsistent() {
				return nil, fmt.Errorf("matcher: order %q violates accounting conservation", os.OrderHash)
			}
			if o.closed && o.inBook {
				return nil, fmt.Errorf("matcher: closed order %q is still in book", os.OrderHash)
			}
			e.orders[o.orderHash] = o
			book.orders[o.orderHash] = o
		}
	}

	// Second pass: recreate FIFO queues and level aggregates exactly in the
	// serialized order.
	for _, bookSnapshot := range snapshot.Books {
		book := e.books[bookSnapshot.ConditionID]
		queued := make(map[string]bool)
		for _, levelSnapshot := range bookSnapshot.Levels {
			if levelSnapshot.Side != BID && levelSnapshot.Side != ASK {
				return nil, fmt.Errorf("matcher: snapshot has invalid book side")
			}
			if levelSnapshot.Tick < TickMin || levelSnapshot.Tick > TickMax {
				return nil, fmt.Errorf("matcher: snapshot has invalid level tick")
			}
			lvl := book.level(levelSnapshot.Side, levelSnapshot.Tick)
			if lvl.queue.Len() != 0 {
				return nil, fmt.Errorf("matcher: snapshot duplicates a price level")
			}
			var previousAcceptedSeq uint64
			for _, hash := range levelSnapshot.OrderHashes {
				o := e.orders[hash]
				if o == nil || o.conditionID != bookSnapshot.ConditionID {
					return nil, fmt.Errorf("matcher: snapshot queue references unknown order %q", hash)
				}
				if !o.inBook || o.element != nil || o.normSide != levelSnapshot.Side || o.normTick != levelSnapshot.Tick {
					return nil, fmt.Errorf("matcher: snapshot queue placement inconsistent for order %q", hash)
				}
				if previousAcceptedSeq != 0 && o.acceptedSeq <= previousAcceptedSeq {
					return nil, fmt.Errorf("matcher: snapshot queue is not in acceptance FIFO order")
				}
				previousAcceptedSeq = o.acceptedSeq
				o.element = lvl.queue.PushBack(o)
				queued[hash] = true
				// Snapshot input is untrusted even though fixed engines cannot create
				// an over-cap level. Reject rather than tolerate it: allowing the
				// aggregate to be constructed first could wrap int64 arithmetic and
				// would reintroduce exactly the corrupt depth this bound exists to
				// prevent.
				if !book.canAddDepth(levelSnapshot.Side, levelSnapshot.Tick, o.unmatched) {
					return nil, fmt.Errorf("matcher: snapshot level %s/%d exceeds aggregate depth cap", levelSnapshot.Side, levelSnapshot.Tick)
				}
				lvl.unmatched += o.unmatched
				if isActiveOrder(o) {
					if lvl.activeUnmatched < 0 || lvl.activeUnmatched > MaxLevelShares-o.unmatched {
						return nil, fmt.Errorf("matcher: snapshot level %s/%d exceeds active depth cap", levelSnapshot.Side, levelSnapshot.Tick)
					}
					lvl.activeUnmatched += o.unmatched
					if lvl.activeUnmatched > lvl.unmatched {
						return nil, fmt.Errorf("matcher: snapshot level %s/%d active depth exceeds total depth", levelSnapshot.Side, levelSnapshot.Tick)
					}
					o.activeElement = lvl.activeQueue.PushBack(o)
				}
				heap.Push(&book.expiry, expiryEntry{deadline: o.deadlineUnix, order: o})
			}
		}
		for _, os := range bookSnapshot.Orders {
			if os.InBook != queued[os.OrderHash] {
				return nil, fmt.Errorf("matcher: snapshot inBook flag inconsistent for order %q", os.OrderHash)
			}
			if !os.Closed && !os.InBook && (os.UnmatchedShares != 0 || os.PendingShares == 0) {
				return nil, fmt.Errorf("matcher: live order %q has neither queue position nor in-flight custody", os.OrderHash)
			}
		}
	}

	// Validate the explicitly serialized seen-hash set. Its ordering is not a
	// semantic concern, but Snapshot always emits it sorted.
	if len(snapshot.SeenOrderHashes) != len(e.orders) {
		return nil, fmt.Errorf("matcher: snapshot seen-order count mismatch")
	}
	for _, hash := range snapshot.SeenOrderHashes {
		if _, ok := e.orders[hash]; !ok {
			return nil, fmt.Errorf("matcher: snapshot seen-order set mismatch")
		}
	}

	// Recreate in-flight batches and validate exact per-order pending custody.
	batchParticipantOwner := make(map[string]string)
	for _, batchSnapshot := range snapshot.Batches {
		if batchSnapshot.BatchID == "" {
			return nil, fmt.Errorf("matcher: snapshot contains empty batch id")
		}
		if _, duplicate := e.batches[batchSnapshot.BatchID]; duplicate {
			return nil, fmt.Errorf("matcher: snapshot duplicates batch %q", batchSnapshot.BatchID)
		}
		if _, ok := e.books[batchSnapshot.ConditionID]; !ok {
			return nil, fmt.Errorf("matcher: snapshot batch %q has unknown condition", batchSnapshot.BatchID)
		}
		if len(batchSnapshot.Pending) < 2 {
			return nil, fmt.Errorf("matcher: snapshot batch %q has too few participants", batchSnapshot.BatchID)
		}
		pending := make(map[string]int64, len(batchSnapshot.Pending))
		for _, participant := range batchSnapshot.Pending {
			if _, duplicate := pending[participant.OrderHash]; duplicate {
				return nil, fmt.Errorf("matcher: snapshot batch %q duplicates participant", batchSnapshot.BatchID)
			}
			o := e.orders[participant.OrderHash]
			if o == nil || o.conditionID != batchSnapshot.ConditionID {
				return nil, fmt.Errorf("matcher: snapshot batch %q references unknown order", batchSnapshot.BatchID)
			}
			if participant.Shares <= 0 || participant.Shares%SizeStep != 0 || o.pending != participant.Shares || !o.frozen {
				return nil, fmt.Errorf("matcher: snapshot batch %q pending accounting inconsistent", batchSnapshot.BatchID)
			}
			if owner, exists := batchParticipantOwner[participant.OrderHash]; exists {
				return nil, fmt.Errorf("matcher: order %q appears in both batches %q and %q", participant.OrderHash, owner, batchSnapshot.BatchID)
			}
			batchParticipantOwner[participant.OrderHash] = batchSnapshot.BatchID
			pending[participant.OrderHash] = participant.Shares
		}
		e.batches[batchSnapshot.BatchID] = &batchState{
			batchID:     batchSnapshot.BatchID,
			conditionID: batchSnapshot.ConditionID,
			pending:     pending,
		}
	}
	return e, nil
}

// StateHash hashes the canonical JSON snapshot. JSON struct field order and
// all snapshot slice ordering are fixed, so equal states have equal hashes.
func (e *Engine) StateHash() [32]byte {
	encoded, err := json.Marshal(e.Snapshot())
	if err != nil {
		panic("matcher: canonical snapshot serialization failed: " + err.Error())
	}
	return sha256.Sum256(encoded)
}

// StateHashHex is the hexadecimal representation of StateHash, intended for
// logs and golden tests.
func (e *Engine) StateHashHex() string {
	hash := e.StateHash()
	return hex.EncodeToString(hash[:])
}
