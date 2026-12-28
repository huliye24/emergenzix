package strategy

import (
	"errors"
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

type T900x366C056Config struct {
	BoxSize       float64
	ReversalBoxes int
}

type T900x366C056Column struct {
	Direction int
	HighBox   int64
	LowBox    int64
	High      float64
	Low       float64
	Reversal  bool
	Breakout  bool
	Gap       bool
}

func T900x366c056Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// BuildC056PointFigure constructs non-repainting Point & Figure columns from
// caller-supplied bars. Box indices are integer arithmetic so gaps and
// multi-box moves are handled without floating accumulation.
func T900x366BuildC056PointFigure(bars []domain.Bar, cfg T900x366C056Config) ([]T900x366C056Column, error) {
	if cfg.BoxSize <= 0 || !T900x366c056Finite(cfg.BoxSize) || cfg.ReversalBoxes < 1 {
		return nil, errors.New("invalid Point & Figure configuration")
	}
	for _, b := range bars {
		if !T900x366c056Finite(b.Open) || !T900x366c056Finite(b.High) || !T900x366c056Finite(b.Low) || !T900x366c056Finite(b.Close) || b.High <= 0 || b.Low <= 0 || b.Close <= 0 || b.High < b.Low {
			return nil, errors.New("invalid input bar")
		}
	}
	if len(bars) == 0 {
		return nil, errors.New("empty bars")
	}
	box := cfg.BoxSize
	dir := 1
	if bars[0].Close < bars[0].Open {
		dir = -1
	}
	highBox := int64(math.Floor(bars[0].High / box))
	lowBox := int64(math.Floor(bars[0].Low / box))
	if dir > 0 {
		lowBox = highBox
	} else {
		highBox = lowBox
	}
	cols := []T900x366C056Column{{Direction: dir, HighBox: highBox, LowBox: lowBox, High: float64(highBox) * box, Low: float64(lowBox) * box}}
	prev := cols[0]
	for _, b := range bars[1:] {
		cur := &cols[len(cols)-1]
		bh := int64(math.Floor(b.High / box))
		bl := int64(math.Floor(b.Low / box))
		if cur.Direction > 0 {
			if bh > cur.HighBox {
				if bh > prev.HighBox {
					cur.Breakout = true
				}
				if bh > cur.HighBox+1 {
					cur.Gap = true
				}
				cur.HighBox = bh
				cur.High = float64(bh) * box
				continue
			}
			if cur.HighBox-bl >= int64(cfg.ReversalBoxes) {
				nc := T900x366C056Column{Direction: -1, HighBox: cur.HighBox, LowBox: bl, Reversal: true, Breakout: cur.HighBox <= prev.LowBox, Gap: cur.HighBox-bl > int64(cfg.ReversalBoxes)}
				nc.Low = float64(nc.LowBox) * box
				nc.High = float64(nc.HighBox) * box
				cols = append(cols, nc)
				prev = *cur
			}
		} else {
			if bl < cur.LowBox {
				if bl < prev.LowBox {
					cur.Breakout = true
				}
				if bl < cur.LowBox-1 {
					cur.Gap = true
				}
				cur.LowBox = bl
				cur.Low = float64(bl) * box
				continue
			}
			if bh-cur.LowBox >= int64(cfg.ReversalBoxes) {
				nc := T900x366C056Column{Direction: 1, LowBox: cur.LowBox, HighBox: bh, Reversal: true, Breakout: cur.LowBox >= prev.HighBox, Gap: bh-cur.LowBox > int64(cfg.ReversalBoxes)}
				nc.Low = float64(nc.LowBox) * box
				nc.High = float64(nc.HighBox) * box
				cols = append(cols, nc)
				prev = *cur
			}
		}
	}
	return cols, nil
}
