package strategy

import "math"

// Renko is a minimal Renko brick breakout implementation.
// It builds a sequence of brick closing prices based on a fixed
// brick size and an input price time‑series.
//
// Example:
//
//	r := NewRenko(10)
//	bricks := r.BuildBricks([]float64{100,115,125})
//
// The returned slice contains the closing price of each generated brick.
type T900x368Renko struct {
	BrickSize float64
}

// NewRenko constructs a Renko builder with the given brick size.
func T900x368NewRenko(brickSize float64) *T900x368Renko {
	return &T900x368Renko{BrickSize: brickSize}
}

// BuildBricks walks the provided price series and returns the closing
// price of each generated brick. The first price is regarded as the
// starting brick value. If BrickSize <= 0 or the slice is empty, an
// empty slice is returned.
func (r *T900x368Renko) BuildBricks(prices []float64) []float64 {
	if r.BrickSize <= 0 || len(prices) == 0 {
		return nil
	}

	var bricks []float64
	current := prices[0]

	for _, p := range prices[1:] {
		diff := p - current

		if diff >= r.BrickSize {
			num := int(math.Floor(diff / r.BrickSize))
			for i := 0; i < num; i++ {
				current += r.BrickSize
				bricks = append(bricks, current)
			}
		} else if diff <= -r.BrickSize {
			num := int(math.Floor((-diff) / r.BrickSize))
			for i := 0; i < num; i++ {
				current -= r.BrickSize
				bricks = append(bricks, current)
			}
		}
	}

	return bricks
}
