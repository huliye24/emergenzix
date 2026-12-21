package arena

import "testing"

// TestScoreTable runs a set of table‑driven tests covering
// symmetric long/short positions, fee loss, open positions, zero cash flow
// and an overflow scenario.
func TestScoreTable(t *testing.T) {
    scorer := NewOwnScore()
    tests := []struct {
        name       string
        entryTick  int64
        exitTick   int64
        lots       int64
        entryFee   int64
        exitFee    int64
        want       int64
        wantErr    bool
    }{
        {
            name:      "symmetric long",
            entryTick: 100,
            exitTick:  110,
            lots:      10,
            entryFee:  5,
            exitFee:   5,
            want:      90,
            wantErr:   false,
        },
        {
            name:      "symmetric short",
            entryTick: 110,
            exitTick:  100,
            lots:      -10,
            entryFee:  5,
            exitFee:   5,
            want:      90,
            wantErr:   false,
        },
        {
            name:      "fee loss",
            entryTick: 100,
            exitTick:  105,
            lots:      10,
            entryFee:  100,
            exitFee:   50,
            want:      -100, // 10*(5) - (150) = -100
            wantErr:   false,
        },
        {
            name:      "unclosed round",
            entryTick: 100,
            exitTick:  0,
            lots:      10,
            entryFee:  5,
            exitFee:   5,
            wantErr:   true,
        },
        {
            name:      "zero cash flow",
            entryTick: 100,
            exitTick:  100,
            lots:      10,
            entryFee:  0,
            exitFee:   0,
            wantErr:   true,
        },
        {
            name:      "overflow",
            entryTick: 1,
            exitTick:  1 << 10,
            lots:      1 << 60, // product exceeds int64
            entryFee:  0,
            exitFee:   0,
            wantErr:   true,
        },
    }

    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            got, err := scorer.Score(tc.entryTick, tc.exitTick, tc.lots, tc.entryFee, tc.exitFee)
            if tc.wantErr {
                if err == nil {
                    t.Fatalf("expected error, got score %d", got)
                }
                return
            }
            if err != nil {
                t.Fatalf("unexpected error: %v", err)
            }
            if got != tc.want {
                t.Fatalf("got %d, want %d", got, tc.want)
            }
        })
    }
}
