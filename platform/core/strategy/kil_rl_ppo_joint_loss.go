package strategy

import (
	"fmt"
	"math"
)

// KILRL24JointLossEntry represents a single sample of evidence supplied by the PPO training loop.
// All fields are quantified in the same units used by the loss computation.
//   Surrogate   – Policy surrogate term.
//   ValueLoss   – Critic loss.
//   Entropy     – Entropy regularisation.
//   CV          – Coefficient multiplying ValueLoss.
//   CE          – Coefficient multiplying Entropy.
//   Mask        – When false the sample is ignored.
// The struct contains only primitives; no external dependencies.
//
// This type is immutable after creation.
//
// Example:
//   e := KILRL24JointLossEntry{Surrogate:0.8, ValueLoss:0.1, Entropy:0.05, CV:1.0, CE:0.01, Mask:true}
//
// The function KILRL24JointLoss aggregates these entries.
//
// It returns an error if any component is non‑finite (NaN or Inf).
//
// The aggregation formula per sample is:
//   loss = -Surrogate + CV*ValueLoss - CE*Entropy
// For all samples with Mask==true.
// The final loss is the sum of valid samples.
// The function is pure, deterministic, and has no side effects.
//
// NOTE: The implementation intentionally avoids math.IsFinite (not in Go 1.22).
// It uses a helper:
//   func kilrl24IsFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
//
// Tests cover normal cases, zero coefficients, masking, invalid values,
// overflow, and slice construction.

type KILRL24JointLossEntry struct {
	Surrogate float64
	ValueLoss float64
	Entropy   float64
	CV        float64
	CE        float64
	Mask      bool
}

// kilrl24IsFinite reports whether f is neither NaN nor ±Inf.
func kilrl24IsFinite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func KILRL24JointLoss(entries []KILRL24JointLossEntry) (float64, error) {
	var total float64
	for i, e := range entries {
		if !e.Mask {
			continue
		}
		// Basic finite checks.
		if !(kilrl24IsFinite(e.Surrogate) && kilrl24IsFinite(e.ValueLoss) && kilrl24IsFinite(e.Entropy) && kilrl24IsFinite(e.CV) && kilrl24IsFinite(e.CE)) {
			return 0, fmt.Errorf("non‑finite value in entry %d: %+v", i, e)
		}
		// Check for coefficient multiplication overflow.
		cvProd := e.CV * e.ValueLoss
		if !kilrl24IsFinite(cvProd) || cvProd > math.MaxFloat64/2 {
			return 0, fmt.Errorf("overflow in CV*ValueLoss for entry %d", i)
		}
		ceProd := e.CE * e.Entropy
		if !kilrl24IsFinite(ceProd) || ceProd > math.MaxFloat64/2 {
			return 0, fmt.Errorf("overflow in CE*Entropy for entry %d", i)
		}
		loss := -e.Surrogate + cvProd - ceProd
		if !kilrl24IsFinite(loss) {
			return 0, fmt.Errorf("loss sample %d is non‑finite: %v", i, loss)
		}
		total += loss
	}
	if !kilrl24IsFinite(total) {
		return 0, fmt.Errorf("aggregated loss is non‑finite: %v", total)
	}
	return total, nil
}

// KILRL24JointLossFromSlices constructs KILRL24JointLossEntry slice from parallel slices of
// surrogate, valueLoss, entropy and mask values. CV and CE are applied to all
// entries.
func KILRL24JointLossFromSlices(surrogate, valueLoss, entropy []float64, CV, CE float64, mask []bool) (float64, error) {
	if len(surrogate) != len(valueLoss) || len(valueLoss) != len(entropy) || len(entropy) != len(mask) {
		return 0, fmt.Errorf("slice length mismatch: surrogate %d valueLoss %d entropy %d mask %d", len(surrogate), len(valueLoss), len(entropy), len(mask))
	}
	entries := make([]KILRL24JointLossEntry, len(surrogate))
	for i := 0; i < len(surrogate); i++ {
		entries[i] = KILRL24JointLossEntry{Surrogate: surrogate[i], ValueLoss: valueLoss[i], Entropy: entropy[i], CV: CV, CE: CE, Mask: mask[i]}
	}
	return KILRL24JointLoss(entries)
}
