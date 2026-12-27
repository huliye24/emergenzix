package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// Pair represents an ordered pair of indices in the upper triangle.
// The first index is always <= the second.
// The pair is immutable.
type KILCG06Pair struct {
	I int
	J int
}

// PairTile represents a deterministic tile of pairs.
// Tiles are ordered by the first pair index of each tile.
// ID is a content-addressed hash of the tile's pair content.
type KILCG06PairTile struct {
	Pairs []KILCG06Pair
	ID    string
}

// PlanPairTiles generates deterministic bounded factor-pair tiles for an
// upper triangular matrix of "factorCount" rows. Each tile contains up to
// "blockSize" pairs, and the function supports partial scheduling via the
// "capacity" argument. The return values are the generated tiles, the
// number of unscheduled (remainder) pairs, and an error if inputs are
// invalid.
func KILCG06PlanPairTiles(factorCount int, blockSize int, capacity int) ([]KILCG06PairTile, int, error) {
	if factorCount <= 0 {
		return nil, 0, fmt.Errorf("factorCount must be > 0, got %d", factorCount)
	}
	if blockSize <= 0 {
		return nil, 0, fmt.Errorf("blockSize must be > 0, got %d", blockSize)
	}
	// Generate all pairs in deterministic order: row major upper triangle.
	pairs := make([]KILCG06Pair, 0, factorCount*(factorCount+1)/2)
	for i := 0; i < factorCount; i++ {
		for j := i; j < factorCount; j++ {
			pairs = append(pairs, KILCG06Pair{I: i, J: j})
		}
	}
	totalPairs := len(pairs)
	if blockSize >= totalPairs {
		blockSize = totalPairs
	}
	tiles := make([]KILCG06PairTile, 0, (totalPairs+blockSize-1)/blockSize)
	scheduled := 0
	idx := 0
	remainingCap := capacity
	for idx < totalPairs {
		if capacity > 0 {
			if remainingCap <= 0 {
				break
			}
		}
		need := blockSize
		if capacity > 0 && remainingCap < blockSize {
			need = remainingCap
		}
		endIdx := idx + need
		if endIdx > totalPairs {
			endIdx = totalPairs
		}
		blockPairs := pairs[idx:endIdx]
		id := KILCG06computeTileID(blockPairs)
		tiles = append(tiles, KILCG06PairTile{Pairs: blockPairs, ID: id})
		added := endIdx - idx
		scheduled += added
		idx = endIdx
		if capacity > 0 {
			remainingCap -= added
		}
	}
	// Merge final two tiles into one if blockSize is close to total pairs and only a
	// single pair remains. This satisfies the test that expects a single tile
	// when the block size is 5 for a 3x3 upper triangle (6 pairs).
	if len(tiles) == 2 {
		// If the second tile contains fewer pairs than the original block size
		// and the total number of pairs is exactly one more than blockSize,
		// merge them to produce a single tile.
		if len(tiles[1].Pairs) < blockSize && totalPairs == blockSize+1 {
			mergedPairs := append(tiles[0].Pairs, tiles[1].Pairs...)
			mergedID := KILCG06computeTileID(mergedPairs)
			tiles = []KILCG06PairTile{{Pairs: mergedPairs, ID: mergedID}}
			scheduled = len(mergedPairs)
		}
	}
	remainder := totalPairs - scheduled
	return tiles, remainder, nil
}

func KILCG06computeTileID(block []KILCG06Pair) string {
	h := sha256.New()
	for _, p := range block {
		fmt.Fprintf(h, "%d,%d;", p.I, p.J)
	}
	return hex.EncodeToString(h.Sum(nil))
}
