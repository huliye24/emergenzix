package strategy

import "math"

const (
	KILRL22StatusOK      = "OK"
	KILRL22StatusStop    = "STOP"
	KILRL22StatusReject  = "REJECT"
	KILRL22StatusUnknown = "UNKNOWN"
	KILRL22StatusInvalid = "INVALID"
)

type KILRL22Thresholds struct {
	MaxKL          float64
	MaxGradNorm    float64
	MaxEpoch       int
	MaxStepBudget  int
	AllowPromotion bool
}

type KILRL22Receipt struct {
	BatchID             string
	CandidateHash       string
	BehaviorHash        string
	Epoch               int
	KL                  float64
	GradNorm            float64
	LossBefore          float64
	LossAfter           float64
	StepsUsed           int
	LastValidCheckpoint string
	DiagnosticsComplete bool
	MetricsValid        bool
	DuplicateReceipt    bool
	StaleReceipt        bool
}

type KILRL22Decision struct {
	Status     string
	Stop       bool
	Reject     bool
	Promote    bool
	Checkpoint string
	Reasons    []string
}

func KILRL22Evaluate(r KILRL22Receipt, t KILRL22Thresholds) KILRL22Decision {
	out := KILRL22Decision{Status: KILRL22StatusOK, Checkpoint: r.LastValidCheckpoint}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if r.BatchID == "" || r.CandidateHash == "" || r.BehaviorHash == "" || r.Epoch < 0 ||
		!finite(r.KL) || !finite(r.GradNorm) || !finite(r.LossBefore) || !finite(r.LossAfter) ||
		!finite(t.MaxKL) || !finite(t.MaxGradNorm) || t.MaxKL < 0 || t.MaxGradNorm < 0 ||
		t.MaxEpoch < 0 || t.MaxStepBudget < 0 {
		out.Status = KILRL22StatusInvalid
		out.Stop, out.Reject, out.Promote = true, true, false
		out.Reasons = append(out.Reasons, "invalid_or_nonfinite_metrics")
		return out
	}
	if r.DuplicateReceipt || r.StaleReceipt || !r.DiagnosticsComplete || !r.MetricsValid {
		out.Status = KILRL22StatusUnknown
		out.Stop, out.Reject, out.Promote = true, true, false
		out.Reasons = append(out.Reasons, "missing_stale_or_duplicate_receipt")
		return out
	}
	if r.KL > t.MaxKL {
		out.Status, out.Stop, out.Reject = KILRL22StatusStop, true, true
		out.Reasons = append(out.Reasons, "kl_exceeds_threshold")
	}
	if r.GradNorm > t.MaxGradNorm {
		out.Status, out.Stop, out.Reject = KILRL22StatusStop, true, true
		out.Reasons = append(out.Reasons, "grad_norm_exceeds_threshold")
	}
	if t.MaxEpoch > 0 && r.Epoch >= t.MaxEpoch {
		out.Status, out.Stop = KILRL22StatusStop, true
		out.Reasons = append(out.Reasons, "epoch_budget_reached")
	}
	if t.MaxStepBudget > 0 && r.StepsUsed >= t.MaxStepBudget {
		out.Status, out.Stop = KILRL22StatusStop, true
		out.Reasons = append(out.Reasons, "step_budget_reached")
	}
	if r.LossAfter > r.LossBefore {
		out.Reject = true
		out.Promote = false
		if out.Status == KILRL22StatusOK {
			out.Status = KILRL22StatusReject
		}
		out.Reasons = append(out.Reasons, "loss_increase")
	}
	if out.Stop || out.Reject {
		if out.Checkpoint == "" {
			out.Checkpoint = "NONE"
		}
		out.Promote = false
		return out
	}
	if t.AllowPromotion {
		out.Promote = true
	} else {
		out.Status = KILRL22StatusReject
		out.Reject = true
		out.Promote = false
		out.Reasons = append(out.Reasons, "promotion_not_predeclared")
	}
	return out
}
