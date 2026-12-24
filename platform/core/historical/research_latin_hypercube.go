package historical

import (
	"errors"
	"math"
	"math/rand"
)

type LatinDesign struct {
	Seed   int64
	N, D   int
	Points [][]float64
}

// LatinHypercube samples exactly one point per marginal stratum. The
// reproducibility contract uses the Go 1.22 local math/rand generator.
func LatinHypercube(seed int64, n, d int) (LatinDesign, error) {
	if n < 1 || d < 1 || n > 10000 || d > 32 || n > 320000/d {
		return LatinDesign{}, errors.New("Latin design budget")
	}
	rng := rand.New(rand.NewSource(seed))
	p := make([][]float64, n)
	for i := range p {
		p[i] = make([]float64, d)
	}
	for j := 0; j < d; j++ {
		for i, k := range rng.Perm(n) {
			x := (float64(k) + rng.Float64()) / float64(n)
			// Respect the open upper stratum boundary after floating point rounding.
			if int(x*float64(n)) != k || x >= 1 {
				x = math.Nextafter(float64(k+1)/float64(n), 0)
			}
			if int(x*float64(n)) != k {
				x = (float64(k) + .5) / float64(n)
			}
			p[i][j] = x
		}
	}
	return LatinDesign{seed, n, d, p}, nil
}
