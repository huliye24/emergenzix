package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// BuildBatchExitDecisions generates a list of exit decisions that
// partition a position into multiple bundles ("batches") based on the
// supplied price bands. Each decision reduces the full quantity of the
// original position.
//
// Parameters:
//   side      the position side (Long or Short). Side must be non‑Flat.
//   qty       total quantity to be exited. Must be > 0.
//   bandPrices sorted slice of band prices (ascending for Long, descending
//   for Short). An empty slice returns an empty slice.
//
// Returns a slice of domain.Decision, one per band. The decisions have the
// same quantity and are all of Kind "reduce". RiskUSDT is calculated as
// price * qty.
func BuildBatchExitDecisions(side domain.Side, qty float64, bandPrices []float64) []domain.Decision {
	if side.IsFlat() || qty <= 0 || len(bandPrices) == 0 {
		return nil
	}
	decisions := make([]domain.Decision, 0, len(bandPrices))
	for _, price := range bandPrices {
		dec := domain.Decision{
			Kind:       domain.DecisionReduce,
			Instrument: "", // Instrument is deliberately left empty; callers may fill in.
			Side:       side,
			RiskUSDT:   price * qty,
		}
		decisions = append(decisions, dec)
	}
	return decisions
}
