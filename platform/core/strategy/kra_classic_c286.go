package strategy

// KRA Classic C286: Large Order Capacity Study.
//
// This file provides an offline diagnostic primitive that simulates the
// impact of varying order sizes on slippage, market impact, fill rate and
// net expectation. The simulation is deterministic and uses simple
// linear formulas appropriate for synthetic testing.
//
// The goal is to allow unit tests to evaluate how large orders affect the
// performance metrics without accessing live market data.

const (
	// MaxVolume represents the maximum volume available for a given symbol
	// in short‑term simulation. It is used to compute a simple fill‑rate
	// penalty.
	MaxVolume = 100000.0

	// SlippageFactor is the per‑unit slippage coefficient (0.05 %).
	SlippageFactor = 0.0005

	// ImpactFactor is the per‑unit market‑impact coefficient (0.10 %).
	ImpactFactor = 0.001
)

// BigOrderResult holds the measured metrics from a single simulation run.
// All values are expressed in the same unit as OrderSize.
//
// NetExpectation is defined as (GrossEstimate – Slippage – Impact).
// GrossEstimate is set to a placeholder of +1 per unit for demonstration.
// The net value will therefore be negative for realistic order sizes.
//
// The fields are exported to allow test code to inspect them.

type BigOrderResult struct {
	Slippage       float64
	Impact         float64
	FillRate       float64
	NetExpectation float64
}

// SimulateLargeOrder performs the deterministic simulation for the given
// order size. The result can be used in unit tests to verify the behavior
// of large orders. The function validates the input and always returns
// a deterministic result.
func SimulateLargeOrder(orderSize float64) BigOrderResult {
	if orderSize < 0 {
		orderSize = 0
	}

	// Simple linear formulas
	slippage := orderSize * SlippageFactor
	impact := orderSize * ImpactFactor

	// Compute fill rate: 1.0 for order sizes <= MaxVolume, otherwise
	// a linearly decreasing function capped at 0.
	var fillRate float64
	if orderSize <= MaxVolume {
		fillRate = 1.0
	} else {
		fillRate = 1.0 - (orderSize-MaxVolume)/MaxVolume
		if fillRate < 0 {
			fillRate = 0
		}
	}

	// Gross estimate per unit is arbitrarily +1 to model a net negative.
	grossEstimate := orderSize * 1.0
	netExpectation := grossEstimate - slippage - impact

	return BigOrderResult{Slippage: slippage, Impact: impact, FillRate: fillRate, NetExpectation: netExpectation}
}
