package indexer

import (
	"reflect"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestPlanReorg(t *testing.T) {
	type fixture struct {
		initial uint64
		floor   uint64
		stored  map[uint64]storedHeader
		chain   map[uint64]Header
	}
	buildFixture := func() fixture {
		shared, sharedTip := makeBranch(1, 8, 0x00, common.Hash{})
		oldFork, _ := makeBranch(9, 10, 0xa1, sharedTip)
		newFork, _ := makeBranch(9, 10, 0xb1, sharedTip)
		return fixture{
			initial: 10,
			floor:   1,
			stored:  storedChain(mergeChain(shared, oldFork)),
			chain:   mergeChain(shared, newFork),
		}
	}

	tests := []struct {
		name          string
		setup         func() fixture
		wantAncestor  uint64
		wantHas       bool
		wantRestart   uint64
		wantHeights   []uint64
		wantErr       bool
		wantTransient bool
	}{
		{
			name:         "shallow fork",
			setup:        buildFixture,
			wantAncestor: 8,
			wantHas:      true,
			wantRestart:  9,
			wantHeights:  []uint64{10, 9},
		},
		{
			name: "deep fork reaches indexing floor",
			setup: func() fixture {
				oldChain, _ := makeBranch(1, 5, 0xa2, common.Hash{})
				newChain, _ := makeBranch(1, 5, 0xb2, common.Hash{})
				return fixture{initial: 5, floor: 1, stored: storedChain(oldChain), chain: newChain}
			},
			wantRestart: 1,
			wantHeights: []uint64{5, 4, 3, 2, 1},
		},
		{
			name: "common ancestor exactly at indexing floor",
			setup: func() fixture {
				shared, sharedTip := makeBranch(1, 1, 0x00, common.Hash{})
				oldFork, _ := makeBranch(2, 5, 0xa3, sharedTip)
				newFork, _ := makeBranch(2, 5, 0xb3, sharedTip)
				return fixture{
					initial: 5,
					floor:   1,
					stored:  storedChain(mergeChain(shared, oldFork)),
					chain:   mergeChain(shared, newFork),
				}
			},
			wantAncestor: 1,
			wantHas:      true,
			wantRestart:  2,
			wantHeights:  []uint64{5, 4, 3, 2},
		},
		{
			name: "replacement chain is shorter",
			setup: func() fixture {
				shared, sharedTip := makeBranch(1, 8, 0x00, common.Hash{})
				oldFork, _ := makeBranch(9, 10, 0xa4, sharedTip)
				return fixture{
					initial: 10,
					floor:   1,
					stored:  storedChain(mergeChain(shared, oldFork)),
					chain:   shared,
				}
			},
			wantAncestor: 8,
			wantHas:      true,
			wantRestart:  9,
			wantHeights:  []uint64{10, 9},
		},
		{
			name: "stored canonical chain has a gap",
			setup: func() fixture {
				chain, _ := makeBranch(1, 5, 0xa5, common.Hash{})
				stored := storedChain(chain)
				delete(stored, 5)
				delete(stored, 4)
				return fixture{initial: 5, floor: 1, stored: stored, chain: chain}
			},
			wantAncestor: 3,
			wantHas:      true,
			wantRestart:  4,
			wantHeights:  []uint64{5, 4},
		},
		{
			name: "initial height is already the common ancestor",
			setup: func() fixture {
				chain, _ := makeBranch(1, 5, 0xa6, common.Hash{})
				return fixture{initial: 5, floor: 1, stored: storedChain(chain), chain: chain}
			},
			wantAncestor: 5,
			wantHas:      true,
			wantRestart:  6,
			wantHeights:  nil,
		},
		{
			name: "stored lookup height mismatch is not transient",
			setup: func() fixture {
				base := buildFixture()
				broken := base.stored[10]
				broken.Number = 9
				base.stored[10] = broken
				return base
			},
			wantErr: true,
		},
		{
			name: "chain lookup height mismatch is not transient",
			setup: func() fixture {
				base := buildFixture()
				broken := base.chain[10]
				broken.Number = 9
				base.chain[10] = broken
				return base
			},
			wantErr: true,
		},
		{
			name: "inconsistent chain observations are transiently rejected",
			setup: func() fixture {
				base := buildFixture()
				broken := base.chain[9]
				broken.ParentHash = testHash(0xff, 9)
				base.chain[9] = broken
				return base
			},
			wantErr:       true,
			wantTransient: true,
		},
		{
			name: "chain observation gap below an observed header is transiently rejected",
			setup: func() fixture {
				shared, sharedTip := makeBranch(1, 3, 0x00, common.Hash{})
				oldFork, _ := makeBranch(4, 5, 0xa8, sharedTip)
				newFork, _ := makeBranch(4, 5, 0xb8, sharedTip)
				chain := mergeChain(shared, newFork)
				delete(chain, 3)
				return fixture{
					initial: 5,
					floor:   1,
					stored:  storedChain(mergeChain(shared, oldFork)),
					chain:   chain,
				}
			},
			wantErr:       true,
			wantTransient: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := test.setup()
			storedAt := func(height uint64) (*storedHeader, error) {
				if header, ok := fixture.stored[height]; ok {
					copyValue := header
					return &copyValue, nil
				}
				return nil, nil
			}
			chainAt := func(height uint64) (*Header, error) {
				if header, ok := fixture.chain[height]; ok {
					copyValue := copyHeader(&header)
					return &copyValue, nil
				}
				return nil, nil
			}
			plan, err := planReorg(fixture.initial, fixture.floor, storedAt, chainAt)
			if test.wantErr {
				if err == nil {
					t.Fatal("planReorg succeeded, want error")
				}
				if got := isTransientChainError(err); got != test.wantTransient {
					t.Fatalf("planReorg error %v transient=%v, want %v", err, got, test.wantTransient)
				}
				return
			}
			if err != nil {
				t.Fatalf("planReorg: %v", err)
			}
			if plan.HasAncestor != test.wantHas {
				t.Fatalf("HasAncestor=%v, want %v", plan.HasAncestor, test.wantHas)
			}
			if plan.Ancestor != test.wantAncestor {
				t.Fatalf("Ancestor=%d, want %d", plan.Ancestor, test.wantAncestor)
			}
			if plan.RestartAt != test.wantRestart {
				t.Fatalf("RestartAt=%d, want %d", plan.RestartAt, test.wantRestart)
			}
			var heights []uint64
			for _, divergence := range plan.Diverged {
				heights = append(heights, divergence.Height)
				if divergence.New != nil && divergence.New.Number != divergence.Height {
					t.Fatalf("new header at height %d has number %d", divergence.Height, divergence.New.Number)
				}
				if divergence.Old != nil && divergence.Old.Number != divergence.Height {
					t.Fatalf("old header at height %d has number %d", divergence.Height, divergence.Old.Number)
				}
			}
			if !reflect.DeepEqual(heights, test.wantHeights) {
				t.Fatalf("divergence heights=%v, want %v", heights, test.wantHeights)
			}
		})
	}
}

func TestPlanReorgShorterChainDivergencesHaveNoReplacementHeader(t *testing.T) {
	shared, sharedTip := makeBranch(1, 4, 0x00, common.Hash{})
	oldFork, _ := makeBranch(5, 6, 0xa7, sharedTip)
	stored := storedChain(mergeChain(shared, oldFork))
	storedAt := func(height uint64) (*storedHeader, error) {
		if header, ok := stored[height]; ok {
			copyValue := header
			return &copyValue, nil
		}
		return nil, nil
	}
	chainAt := func(height uint64) (*Header, error) {
		if header, ok := shared[height]; ok {
			copyValue := copyHeader(&header)
			return &copyValue, nil
		}
		return nil, nil
	}
	plan, err := planReorg(6, 1, storedAt, chainAt)
	if err != nil {
		t.Fatalf("planReorg: %v", err)
	}
	if len(plan.Diverged) != 2 {
		t.Fatalf("divergence count=%d, want 2", len(plan.Diverged))
	}
	for _, divergence := range plan.Diverged {
		if divergence.Old == nil {
			t.Fatalf("height %d has no old header", divergence.Height)
		}
		if divergence.New != nil {
			t.Fatalf("height %d unexpectedly has replacement header", divergence.Height)
		}
	}
}
