package strategy

import "math"

// NetExposure returns the net exposure of a combined long/short position.
// A positive value indicates a net long position, negative a net short.
func KRAC090NetExposure(long, short float64) float64 {
	return long - short
}

// GrossExposure returns the total absolute exposure of a combined position.
// It is the sum of the absolute long and short amounts.
func KRAC090GrossExposure(long, short float64) float64 {
	return math.Abs(long) + math.Abs(short)
}
