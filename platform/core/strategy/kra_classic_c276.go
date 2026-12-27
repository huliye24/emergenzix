package strategy

// C276ID uniquely identifies the C276 strategy.
const C276ID = "c276"

// C276Strategy represents the structural type of the C276 strategy.
// Currently it does not hold any state but is provided for symmetry with other strategy types.
type C276Strategy struct{}

// ComputeC276Metrics performs a deterministic calculation based on input volumes.
// It simply returns the summed volume and serves as an offline diagnostic primitive.
func ComputeC276Metrics(volumes ...float64) float64 {
	sum := 0.0
	for _, v := range volumes {
		sum += v
	}
	return sum
}
