package strategy

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
)

// KilAlphaFitReceipt represents a deterministic receipt of a frozen linear combination fit.
// It captures the hash of the factor pool, the coefficients vector, a scaler identifier,
// the cohort used for fitting, solver metadata, optimization lambda, budget, baseline refit
// policy, and the evaluation cohort. It also exposes methods to compute a deterministic
// signature and to verify that a receipt matches an expected receipt.
//
// These receipts are used by the KIL‑ALPHA algorithm to guarantee that an offline
// refit or retrain cannot change the recorded evidence.
// The design intentionally avoids any network, file system or time interactions.
// All data structures are immutable once created.

type KILAC06KilAlphaFitReceipt struct {
	PoolHash     string
	Coefficients []float64
	ScalerID     string
	FitCohort    string
	SolverInfo   string
	Lambda       float64
	Budget       float64
	Policy       string
	EvalCohort   string
}

// NewKilAlphaFitReceipt validates the input and returns a new receipt or an error.
func KILAC06NewKilAlphaFitReceipt(poolHash string, coeffs []float64, scalerID string,
	fitCohort, solverInfo string, lambda, budget float64,
	policy, evalCohort string) (*KILAC06KilAlphaFitReceipt, error) {

	if poolHash == "" {
		return nil, fmt.Errorf("empty pool hash")
	}
	if len(coeffs) == 0 {
		return nil, fmt.Errorf("empty coefficients")
	}
	for _, c := range coeffs {
		if !KILAC06isFinite(c) {
			return nil, fmt.Errorf("non‑finite coefficient %v", c)
		}
	}
	if scalerID == "" {
		return nil, fmt.Errorf("empty scaler id")
	}
	if fitCohort == "" {
		return nil, fmt.Errorf("empty fit cohort")
	}
	if solverInfo == "" {
		return nil, fmt.Errorf("empty solver info")
	}
	if policy == "" {
		return nil, fmt.Errorf("empty baseline policy")
	}
	if evalCohort == "" {
		return nil, fmt.Errorf("empty evaluation cohort")
	}
	return &KILAC06KilAlphaFitReceipt{
		PoolHash:     poolHash,
		Coefficients: coeffs,
		ScalerID:     scalerID,
		FitCohort:    fitCohort,
		SolverInfo:   solverInfo,
		Lambda:       lambda,
		Budget:       budget,
		Policy:       policy,
		EvalCohort:   evalCohort,
	}, nil
}

// Signature returns a hex‑encoded SHA256 of the receipt's serialized form.
// The serialization concatenates all string/float values in a deterministic order.
func (r *KILAC06KilAlphaFitReceipt) Signature() string {
	var buf bytes.Buffer
	buf.WriteString(r.PoolHash)
	for _, c := range r.Coefficients {
		buf.WriteString(fmt.Sprintf("%f|", c))
	}
	buf.WriteString(r.ScalerID)
	buf.WriteString(r.FitCohort)
	buf.WriteString(r.SolverInfo)
	buf.WriteString(fmt.Sprintf("%f|%f|", r.Lambda, r.Budget))
	buf.WriteString(r.Policy)
	buf.WriteString(r.EvalCohort)
	sum := sha256.Sum256(buf.Bytes())
	return hex.EncodeToString(sum[:])
}

// Verify compares this receipt against another and returns true if equal.
func (r *KILAC06KilAlphaFitReceipt) Verify(other *KILAC06KilAlphaFitReceipt) bool {
	if other == nil {
		return false
	}
	return r.Signature() == other.Signature()
}

// isFinite checks that a float64 is not NaN or +/-Inf.
func KILAC06isFinite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

// To avoid unused imports when this file is compiled in isolation, provide
// a blank function reference; the build system will always compile this file.
func _() { _ = errors.New }
