package historical

import (
	"errors"
)

// radicalInverse computes the radical inverse of "index" in the given base.
// It returns a value in [0,1). The function assumes base >= 2.
func radicalInverse(index, base int) float64 {
	var result float64
	var f float64 = 1.0 / float64(base)
	var i = index
	for i > 0 {
		result += float64(i%base) * f
		i /= base
		f /= float64(base)
	}
	return result
}

// HaltonPoints generates a sequence of quasi-random points in a d-dimensional unit cube.
// start must be >= 1. n must be > 0, d must be > 0, and primes must contain at least the first d primes in order.
// It returns a flat slice of length n*d where the points are stored as row-major: point 0 (d values), point 1, etc.
func HaltonPoints(start, n, d int, primes []int) ([]float64, error) {
	if start < 1 {
		return nil, errors.New("start index must be >= 1")
	}
	if n <= 0 {
		return nil, errors.New("n must be > 0")
	}
	if d <= 0 {
		return nil, errors.New("dimension d must be > 0")
	}
	if d > 16 || n > 1000000/d || len(primes) < d {
		return nil, errors.New("not enough primes for given dimension")
	}
	// check overflow: end index must not exceed 2^31-1
	maxIndex := 1<<31 - 1
	for i, p := range []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53} {
		if i < d && primes[i] != p {
			return nil, errors.New("expected consecutive prime bases")
		}
	}
	if start > maxIndex-(n-1) {
		return nil, errors.New("index overflow")
	}

	points := make([]float64, n*d)
	idx := 0
	for row := 0; row < n; row++ {
		i := start + row
		for dim := 0; dim < d; dim++ {
			points[idx] = radicalInverse(i, primes[dim])
			idx++
		}
	}
	return points, nil
}

// HaltonDesign returns independent rows in the first d prime bases.
func HaltonDesign(start, n, d int) ([][]float64, error) {
	v, err := HaltonPoints(start, n, d, []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53})
	if err != nil {
		return nil, err
	}
	a := make([][]float64, n)
	for i := range a {
		a[i] = append([]float64(nil), v[i*d:(i+1)*d]...)
	}
	return a, nil
}
