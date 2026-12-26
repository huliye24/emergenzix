package strategy

// KRAClassicC201 implements post‑trade adverse‑selection analysis.
// It examines the relative price movement following a trade and
// identifies the window that shows the worst execution‑price drift.
//
// The method accepts the trade price, the trade direction (1 for BUY
// and -1 for SELL), and a slice of relative price changes observed at
// successive future windows.
// Relative changes are expressed as decimals (e.g. 0.02 for +2%).
//
// For BUY trades the most adverse movement is the most negative
// relative change; for SELL trades it is the most positive one.
// The method returns that extreme value.

// KRAClassicC201 is a stand‑alone struct so it can be instantiated in tests.
// The struct holds no state.
//
// The function follows the accepted convention for strategy logic: it
// accepts primitive types and returns a primitive type.
//
// Example usage:
//   c := &KRAClassicC201{}
//   worst := c.AdverseSelection(100.0, 1, []float64{0.02, -0.05, 0.01}) // -> -0.05

// A trade direction: 1 for BUY, -1 for SELL
type Direction int

const (
	Buy  Direction = 1
	Sell Direction = -1
)

type KRAClassicC201 struct{}

// AdverseSelection returns the relative price change that represents
// the most adverse movement after the trade for the given direction.
// If the windows slice is empty the method returns 0.0.
func (c *KRAClassicC201) AdverseSelection(price float64, direction Direction, windows []float64) float64 {
	if len(windows) == 0 {
		return 0.0
	}
	// For BUY (direction==1) adverse is the minimum relative change.
	// For SELL (direction==-1) adverse is the maximum relative change.
	extreme := windows[0]
	for _, rel := range windows[1:] {
		if direction == Buy {
			if rel < extreme {
				extreme = rel
			}
		} else if direction == Sell {
			if rel > extreme {
				extreme = rel
			}
		}
	}
	return extreme
}
