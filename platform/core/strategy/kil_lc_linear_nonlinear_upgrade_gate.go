package strategy

// ILLikelihood that you can not import other packages yet.
// We create a simple gate that compares evidence for linear baseline and
// nonlinear models and decides whether the upgrade should be accepted.
// All logic is deterministic and does not depend on external services or
// state.  The gate is kept very lightweight so that it can be unit
// tested in isolation.

// KILLC09ModelEvidence holds inference results for a given model.
// The struct is intentionally minimal: it only contains the metrics that
// the gate needs to make a decision.  All numeric values are expected to be
// in the same units: returns, cost, etc.
//
// The semantics of the fields are:
//   TrainReturn and OOSReturn   – relative returns on train and out‑of‑sample
//                                windows (positive for gains, negative for
//                                losses).
//   Cost                        – non‑negative cost or slippage associated
//                                with the strategy.
//   Seed                        – the random seed used; all seeds must match.
//   Horizon                     – decision horizon in days.
//   Effort                      – an opaque string summarising the search
//                                effort; it must be identical for both
//                                models.
//   MaxRisk                     – the maximum risk allowed; must be equal.
//   ComplexityScore             – a numeric score representing complexity;
//                                higher indicates more complex.
//
// The gate will answer `true` if the upgrade is accepted, otherwise
// `false`.  It will return an error if any of the required invariants
// (e.g. matching seeds) are violated.

type KILLC09ModelEvidence struct {
	Name            string
	TrainReturn     float64
	OOSReturn       float64
	Cost            float64
	Seed            int
	Horizon         int
	Effort          string
	MaxRisk         float64
	ComplexityScore float64
}

// GateResult holds the outcome of the comparison and a human readable
// justification.
// The approval flag is true if the nonlinear model upgrades the
// performance while respecting all safety bounds.
// The RejectReason is empty if approved.
//
// The logic is intentionally conservative: it only approves upgrades
// that are clearly better on both train and out‑of‑sample metrics, and
// that do not increase cost beyond a guard threshold.
//
// The net benefit is computed as (TrainReturn + OOSReturn) – Cost.
// The complexity penalty is the difference of ComplexityScore; higher
// value indicates that the nonlinear model is more complex.
//
// An upgrade is rejected if any of the following holds:
//   * Seeds or horizons differ.
//   * Effort or MaxRisk differ.
//   * Linear baseline outperforms nonlinear on train.
//   * Linear baseline outperforms nonlinear on OOS.
//   * Net benefit of nonlinear is less than or equal to linear.
//   * Cost of nonlinear exceeds an arbitrary cost increase limit.
//
// In practice thresholds would be loaded from configuration; for unit
// testing we hard‑code a small guard (e.g., 5% cost increase).
//
// The guard values can be tweaked by the caller if needed.

const (
	costIncreaseGuard = 0.01 // absolute cost increase allowed
	netBenefitGuard   = 0.0  // nonlinear must strictly exceed linear
)

func KILLC09EvaluateGate(linear, nonlinear KILLC09ModelEvidence) (bool, string) {
	// basic invariant checks
	if linear.Seed != nonlinear.Seed || linear.Horizon != nonlinear.Horizon {
		return false, "seed or horizon mismatch"
	}
	if linear.Effort != nonlinear.Effort || linear.MaxRisk != nonlinear.MaxRisk {
		return false, "effort or risk mismatch"
	}

	// compute net benefits
	linearNet := linear.TrainReturn + linear.OOSReturn - linear.Cost
	nonlinNet := nonlinear.TrainReturn + nonlinear.OOSReturn - nonlinear.Cost

	// cost guard
	if nonlinear.Cost > linear.Cost+costIncreaseGuard {
		return false, "cost increase beyond guard"
	}

	// net benefit guard
	if nonlinNet <= linearNet+netBenefitGuard {
		return false, "net benefit not strictly better"
	}

	// training performance guard
	if nonlinear.TrainReturn <= linear.TrainReturn {
		return false, "linear better or equal on training"
	}

	// OOS performance guard
	if nonlinear.OOSReturn <= linear.OOSReturn {
		return false, "linear better or equal on out‑of‑sample"
	}

	// Complexity guard: non‑linear should not be wildly more complex
	// Allow up to 2x increase.
	if nonlinear.ComplexityScore > linear.ComplexityScore*2 {
		return false, "complexity penalty too high"
	}

	return true, "upgrade accepted"
}

// Test helpers: we expose a function that generates example evidence
// for quick unit tests.
func KILLC09NewExampleEvidence(name string, train, oos, cost float64, seed, horizon int,
	effort string, maxRisk, complexity float64) KILLC09ModelEvidence {
	return KILLC09ModelEvidence{
		Name:            name,
		TrainReturn:     train,
		OOSReturn:       oos,
		Cost:            cost,
		Seed:            seed,
		Horizon:         horizon,
		Effort:          effort,
		MaxRisk:         maxRisk,
		ComplexityScore: complexity,
	}
}
