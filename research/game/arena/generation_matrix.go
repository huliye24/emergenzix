package arena

import "fmt"

// Result represents an integer net result for a target generation playing against a rival
// generation with a seed.
type Result struct {
    TargetGen int
    RivalGen  int
    Seed      int
    Net       int
}

// GenerationMatrix holds the cross‑generation matchup results organized by target vs rival.
type GenerationMatrix struct {
    targets []int
    rivals  []int
    cells   map[int]map[int]cell
}

type cell struct {
    seedSet []int
    nets    []int
}

// NewGenerationMatrix constructs a matrix from a slice of Result. It validates that the
// matchups form a complete rectangle, that the seed set is identical for each cell,
// and that no seed is duplicated within a cell.
func NewGenerationMatrix(rs []Result) (*GenerationMatrix, error) {
    cells := make(map[int]map[int]cell)
    targetSet := map[int]struct{}{}
    rivalSet := map[int]struct{}{}

    for _, r := range rs {
        targetSet[r.TargetGen] = struct{}{}
        rivalSet[r.RivalGen] = struct{}{}
        if cells[r.TargetGen] == nil {
            cells[r.TargetGen] = make(map[int]cell)
        }
        c := cells[r.TargetGen][r.RivalGen]
        // duplicate seed check
        for _, s := range c.seedSet {
            if s == r.Seed {
                return nil, fmt.Errorf("duplicate seed %d in target=%d rival=%d", r.Seed, r.TargetGen, r.RivalGen)
            }
        }
        c.seedSet = append(c.seedSet, r.Seed)
        c.nets = append(c.nets, r.Net)
        cells[r.TargetGen][r.RivalGen] = c
    }

    targets := setToSlice(targetSet)
    rivals := setToSlice(rivalSet)

    // ensure every target has every rival
    for _, t := range targets {
        for _, r := range rivals {
            if _, ok := cells[t][r]; !ok {
                return nil, fmt.Errorf("missing matchup target=%d rival=%d", t, r)
            }
        }
    }

    // seed set consistency
    var common []int
    firstSeen := false
    for _, rgMap := range cells {
        for _, c := range rgMap {
            if !firstSeen {
                common = append([]int(nil), c.seedSet...)
                firstSeen = true
            } else {
                if !slicesEqual(common, c.seedSet) {
                    return nil, fmt.Errorf("inconsistent seed set at a cell")
                }
            }
        }
    }

    return &GenerationMatrix{
        targets: targets,
        rivals:  rivals,
        cells:   cells,
    }, nil
}

// CellCount returns the total number of cells in the matrix.
func (g *GenerationMatrix) CellCount() int {
    count := 0
    for _, rgMap := range g.cells {
        count += len(rgMap)
    }
    return count
}

// Sum returns the sum of all integer nets in the matrix.
func (g *GenerationMatrix) Sum() int {
    total := 0
    for _, rgMap := range g.cells {
        for _, c := range rgMap {
            for _, n := range c.nets {
                total += n
            }
        }
    }
    return total
}

// WorstRivalByMean returns the rival generation with the lowest mean net for the given target.
// In case of ties the lowest rival generation number is selected.
func (g *GenerationMatrix) WorstRivalByMean(target int) (int, error) {
    rgMap, ok := g.cells[target]
    if !ok {
        return 0, fmt.Errorf("unknown target generation %d", target)
    }

    var worst int
    var worstMean float64
    first := true
    for rg, c := range rgMap {
        sum := 0
        for _, n := range c.nets {
            sum += n
        }
        mean := float64(sum) / float64(len(c.nets))

        if first || mean < worstMean || (mean == worstMean && rg < worst) {
            worst = rg
            worstMean = mean
            first = false
        }
    }
    return worst, nil
}

// Helpers

func setToSlice(s map[int]struct{}) []int {
    out := make([]int, 0, len(s))
    for k := range s {
        out = append(out, k)
    }
    return out
}

func slicesEqual(a, b []int) bool {
    if len(a) != len(b) {
        return false
    }
    // compare sorted slices
    as := make([]int, len(a))
    bs := make([]int, len(b))
    copy(as, a)
    copy(bs, b)
    sortInts(as)
    sortInts(bs)
    for i := range as {
        if as[i] != bs[i] {
            return false
        }
    }
    return true
}

func sortInts(a []int) {
    for i := 0; i < len(a)-1; i++ {
        for j := i + 1; j < len(a); j++ {
            if a[j] < a[i] {
                a[i], a[j] = a[j], a[i]
            }
        }
    }
}
