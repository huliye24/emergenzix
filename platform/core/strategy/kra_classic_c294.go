package strategy

// SimulateC294 returns a deterministic sequence of returns based on a seed and
// number of steps. The sequence emulates a mixed conditional return
// distribution that includes continuous small losses, jump losses, and
// progressively larger gains. It is a lightweight offline simulation
// suitable for model diagnostics.
//
// The returned slice has length `steps`. The pattern is defined by the
// following array:
//   [-0.6, -0.2, -0.01, 0.02, 0.05, 0.1, 0.15, 0.2, 0.3, 0.4]
//   Each successive element represents a more optimistic return.
// The `seed` is used to offset the starting position in the pattern to
// generate different deterministic trajectories.
func SimulateC294(seed int64, steps int) []float64 {
    pattern := []float64{-0.6, -0.2, -0.01, 0.02, 0.05, 0.1, 0.15, 0.2, 0.3, 0.4}
    if steps <= 0 {
        return nil
    }
    start := int(seed % int64(len(pattern)))
    if start < 0 {
        start += len(pattern)
    }
    out := make([]float64, steps)
    for i := 0; i < steps; i++ {
        out[i] = pattern[(start+i)%len(pattern)]
    }
    return out
}
