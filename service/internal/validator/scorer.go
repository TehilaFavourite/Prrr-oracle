package validator

import (
	"bytes"
	"fmt"
	"math/big"
	"sort"

	"github.com/ethereum/go-ethereum/common"

	"github.com/prrr/internal/vrf"
	"github.com/prrr/pkg/types"
)

// Scorer scores agent report hashes and finds the top 2.
type Scorer struct{}

// FindTop2 returns the two highest-scoring report hashes for an epoch.
//
// C3 fix: when two reports have equal scores (both RMAX or both RMIN), the
// tie-break is ascending hash order — matching Algorithm 2 line 4 of the paper:
// "Break ties by ascending order of H(Rpt)".
//
// Without the tie-break, the validator and excluded agents may compute different
// rank orderings for equal-score epochs, causing challenge decisions that fail
// on-chain and wasting gas.
func (s *Scorer) FindTop2(Sk [32]byte, entries []types.Report) ([32]byte, [32]byte, error) {
	if len(entries) == 0 {
		return [32]byte{}, [32]byte{}, fmt.Errorf("no entries for epoch")
	}

	type scored struct {
		hash  [32]byte
		score *big.Int
	}

	results := make([]scored, 0, len(entries))
	for _, e := range entries {
		var h [32]byte
		hBytes := common.FromHex(e.ReportHash)
		copy(h[:], hBytes)
		sc := vrf.Score(Sk, h)
		results = append(results, scored{h, sc})
	}

	// Sort: descending score, then ascending hash as tie-break.
	// This MUST match Algorithm 2 line 4.
	sort.Slice(results, func(i, j int) bool {
		cmp := results[i].score.Cmp(results[j].score)
		if cmp != 0 {
			return cmp > 0 // descending score
		}
		// ascending hash tie-break
		return bytes.Compare(results[i].hash[:], results[j].hash[:]) < 0
	})

	rank1 := results[0].hash
	var rank2 [32]byte
	if len(results) > 1 {
		rank2 = results[1].hash
	}
	return rank1, rank2, nil
}

// ScoreAll returns scores for all entries — used to populate the explorer.
func (s *Scorer) ScoreAll(Sk [32]byte, entries []types.Report) map[string]*big.Int {
	out := make(map[string]*big.Int, len(entries))
	for _, e := range entries {
		var h [32]byte
		copy(h[:], common.FromHex(e.ReportHash))
		out[e.ReportHash] = vrf.Score(Sk, h)
	}
	return out
}
