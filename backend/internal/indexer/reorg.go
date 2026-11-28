package indexer

import (
	"fmt"

	"github.com/ethereum/go-ethereum/common"
)

type storedHeader struct {
	Number     uint64
	Hash       common.Hash
	ParentHash common.Hash
}

type reorgDivergence struct {
	Height uint64
	Old    *storedHeader
	New    *Header
}

type reorgPlan struct {
	Ancestor     uint64
	AncestorHash common.Hash
	HasAncestor  bool
	RestartAt    uint64
	Diverged     []reorgDivergence // descending heights, in walk order
}

type storedLookup func(height uint64) (*storedHeader, error)
type chainLookup func(height uint64) (*Header, error)

// planReorg compares the stored canonical chain with the node's canonical
// chain downward from initial. It is deliberately independent of database and
// RPC types so fork-shape decisions can be table-tested. The first matching
// hash is the common ancestor; reaching floor without a match means the whole
// indexed range must be replayed.
func planReorg(initial, floor uint64, storedAt storedLookup, chainAt chainLookup) (reorgPlan, error) {
	if initial < floor {
		return reorgPlan{}, fmt.Errorf("reorg initial height %d below floor %d", initial, floor)
	}
	plan := reorgPlan{RestartAt: floor}
	var higher *Header
	for height := initial; ; {
		stored, err := storedAt(height)
		if err != nil {
			return reorgPlan{}, fmt.Errorf("lookup stored block %d: %w", height, err)
		}
		chain, err := chainAt(height)
		if err != nil {
			return reorgPlan{}, fmt.Errorf("lookup chain header %d: %w", height, err)
		}
		if stored != nil && stored.Number != height {
			return reorgPlan{}, fmt.Errorf("stored lookup returned height %d for %d", stored.Number, height)
		}
		if chain != nil && chain.Number != height {
			return reorgPlan{}, fmt.Errorf("chain lookup returned height %d for %d", chain.Number, height)
		}

		if chain != nil && higher != nil && higher.Number == height+1 && higher.ParentHash != chain.Hash {
			// Each height is an independent observation. A reorg landing between
			// two consecutive reads — or a load-balanced endpoint switching nodes
			// at different reorg stages — can make the lower header incompatible
			// with the child already read. The plan is still purely in memory, so
			// the safe recovery is to abandon this round and resample the chain.
			return reorgPlan{}, transientChainErrorf("inconsistent chain observations: header %d does not parent header %d", height, height+1)
		}
		if chain == nil && higher != nil {
			// Heights above the first replacement header may legitimately be
			// empty when the new fork is shorter. Once a non-nil header has been
			// observed, though, every lower height must exist; a hole means the
			// node is transiently inconsistent or pruned, not that the chain
			// diverged. Treating it as divergence would retire the true common
			// ancestor and splice headers across the hole into a hybrid chain.
			return reorgPlan{}, transientChainErrorf("chain observation gap: header %d missing below observed header %d", height, higher.Number)
		}

		if stored != nil && chain != nil && stored.Hash == chain.Hash {
			plan.HasAncestor = true
			plan.Ancestor = height
			plan.AncestorHash = chain.Hash
			plan.RestartAt = height + 1
			return plan, nil
		}

		divergence := reorgDivergence{Height: height}
		if stored != nil {
			old := *stored
			divergence.Old = &old
		}
		if chain != nil {
			newHeader := copyHeader(chain)
			divergence.New = &newHeader
		}
		plan.Diverged = append(plan.Diverged, divergence)

		if height == floor || height == 0 {
			return plan, nil
		}
		higher = chain
		height--
	}
}

func copyHeader(header *Header) Header {
	if header == nil {
		return Header{}
	}
	copyValue := *header
	copyValue.TxHashes = append([]common.Hash(nil), header.TxHashes...)
	return copyValue
}
