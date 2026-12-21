package arena

import "testing"

func TestGenerationMatrix(t *testing.T) {
    tests := []struct {
        name         string
        results      []Result
        wantErr      bool
        wantCellCnt  int
        wantSum      int
        wantWorst    map[int]int
    }{
        {
            name: "Normal 2x2",
            results: []Result{
                {TargetGen: 1, RivalGen: 1, Seed: 1, Net: 10},
                {TargetGen: 1, RivalGen: 1, Seed: 2, Net: 12},
                {TargetGen: 1, RivalGen: 2, Seed: 1, Net: 5},
                {TargetGen: 1, RivalGen: 2, Seed: 2, Net: 7},
                {TargetGen: 2, RivalGen: 1, Seed: 1, Net: 20},
                {TargetGen: 2, RivalGen: 1, Seed: 2, Net: 21},
                {TargetGen: 2, RivalGen: 2, Seed: 1, Net: 3},
                {TargetGen: 2, RivalGen: 2, Seed: 2, Net: 4},
            },
            wantErr:     false,
            wantCellCnt: 4,
            wantSum:     10 + 12 + 5 + 7 + 20 + 21 + 3 + 4, // 82
            wantWorst: map[int]int{1: 2, 2: 2},
        },
        {
            name: "Missing matchup",
            results: []Result{
                {TargetGen: 1, RivalGen: 1, Seed: 1, Net: 10},
                {TargetGen: 1, RivalGen: 1, Seed: 2, Net: 12},
                {TargetGen: 1, RivalGen: 2, Seed: 1, Net: 5},
                {TargetGen: 1, RivalGen: 2, Seed: 2, Net: 7},
                {TargetGen: 2, RivalGen: 1, Seed: 1, Net: 20},
                {TargetGen: 2, RivalGen: 1, Seed: 2, Net: 21},
                // G2 vs G2 is missing
            },
            wantErr:     true,
            wantCellCnt: 0,
        },
        {
            name: "Duplicate seed",
            results: []Result{
                {TargetGen: 1, RivalGen: 1, Seed: 1, Net: 10},
                {TargetGen: 1, RivalGen: 1, Seed: 1, Net: 12}, // duplicate
                {TargetGen: 1, RivalGen: 2, Seed: 1, Net: 5},
                {TargetGen: 1, RivalGen: 2, Seed: 2, Net: 7},
                {TargetGen: 2, RivalGen: 1, Seed: 1, Net: 20},
                {TargetGen: 2, RivalGen: 1, Seed: 2, Net: 21},
                {TargetGen: 2, RivalGen: 2, Seed: 1, Net: 3},
                {TargetGen: 2, RivalGen: 2, Seed: 2, Net: 4},
            },
            wantErr:     true,
            wantCellCnt: 0,
        },
        {
            name: "Permutation",
            results: []Result{
                {TargetGen: 1, RivalGen: 1, Seed: 2, Net: 10}, // seed order reversed
                {TargetGen: 1, RivalGen: 1, Seed: 1, Net: 12},
                {TargetGen: 1, RivalGen: 2, Seed: 1, Net: 5},
                {TargetGen: 1, RivalGen: 2, Seed: 2, Net: 7},
                {TargetGen: 2, RivalGen: 1, Seed: 1, Net: 20},
                {TargetGen: 2, RivalGen: 1, Seed: 2, Net: 21},
                {TargetGen: 2, RivalGen: 2, Seed: 1, Net: 3},
                {TargetGen: 2, RivalGen: 2, Seed: 2, Net: 4},
            },
            wantErr:     false,
            wantCellCnt: 4,
            wantSum:     82,
            wantWorst: map[int]int{1: 2, 2: 2},
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            gm, err := NewGenerationMatrix(tt.results)
            if (err != nil) != tt.wantErr {
                t.Fatalf("expected error: %v, got: %v", tt.wantErr, err)
            }
            if err != nil {
                return
            }
            if cnt := gm.CellCount(); cnt != tt.wantCellCnt {
                t.Errorf("cell count %d, want %d", cnt, tt.wantCellCnt)
            }
            if sum := gm.Sum(); sum != tt.wantSum {
                t.Errorf("sum %d, want %d", sum, tt.wantSum)
            }
            for tgen, wrr := range tt.wantWorst {
                w, err := gm.WorstRivalByMean(tgen)
                if err != nil {
                    t.Errorf("error computing worst rival for target %d: %v", tgen, err)
                }
                if w != wrr {
                    t.Errorf("worst rival for target %d: got %d, want %d", tgen, w, wrr)
                }
            }
        })
    }
}
