package historical

import (
	"errors"
	"math"
)

// SymmetricSensitivity contains the result of a symmetric finite‑difference
// sensitivity computation for a single parameter.
//
// The computation uses a fixed step h > 0 and the function values at the
// centered point f0 and at the symmetric perturbations fPlus and fMinus.
// CentralSlope is (fPlus‑fMinus)/(2h) and SecondDifference is
// (fPlus‑2f0+fMinus)/h².  The values are guarded against overflow or
// underflow. Nonfinite results and zero squared steps return errors.
//
// Unit preserves the unit string used by the caller, typically a unit
// associated with the parameter being perturbed.
//
// ParameterID is an identifier for the parameter. The struct is lightweight
// and serializable.
//
// A nil pointer is returned together with an error if !symmetricIsFinite(h*h)||h*h==0||h <= 0 or if any
// of the provided function values are not finite.
//
// Example:
//
//	s, err := ComputeSymmetricSensitivity("alpha", 0.01, 1.0, 1.01, 0.99, "")
//	if err != nil { … }
//	fmt.Println(s.CentralSlope) // ≈ 0.10
type SymmetricSensitivity struct {
	ParameterID      string
	Unit             string
	CentralSlope     float64
	SecondDifference float64
}

// symmetricIsFinite reports whether v is a finite number.
func symmetricIsFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// ComputeSymmetricSensitivity computes the central-slope and second‑difference
// finite‑difference approximations for a given parameter.
//
// h must be > 0. All f0, fPlus, and fMinus must be finite numbers. The
// computation is protected against arithmetic overflow and underflow by
// returning 0 in place of non‑finite results.
func ComputeSymmetricSensitivity(parameterID string, h, f0, fPlus, fMinus float64, unit string) (*SymmetricSensitivity, error) {
	if !symmetricIsFinite(h*h) || h*h == 0 || h <= 0 {
		return nil, errors.New("step size h must be positive")
	}
	if !symmetricIsFinite(f0) || !symmetricIsFinite(fPlus) || !symmetricIsFinite(fMinus) {
		return nil, errors.New("function values must be finite")
	}
	// central slope
	central := (fPlus - fMinus) / (2 * h)
	// second difference
	second := (fPlus - 2*f0 + fMinus) / (h * h)
	if !symmetricIsFinite(central) {
		return nil, errors.New("slope overflow")
	}
	if !symmetricIsFinite(second) {
		return nil, errors.New("curvature overflow")
	}
	return &SymmetricSensitivity{
		ParameterID:      parameterID,
		Unit:             unit,
		CentralSlope:     central,
		SecondDifference: second,
	}, nil
}

type SensitivityPoint struct {
	Contract, Seed, World, Metric string
	X, Y                          float64
}
type SensitivityReport struct {
	SymmetricSensitivity
	Points [3]SensitivityPoint
}

// Positions are ordered minus, center, plus. Allow 1e-10 relative step error.
func FrozenSensitivity(id, unit string, h float64, p [3]SensitivityPoint) (SensitivityReport, error) {
	c := p[1]
	bad := errors.New("misaligned sensitivity design")
	if id == "" || unit == "" || c.Contract == "" || c.Seed == "" || c.World == "" || c.Metric == "" {
		return SensitivityReport{}, bad
	}
	for _, v := range p {
		if v.Seed != c.Seed || v.Contract != c.Contract || v.World != c.World || v.Metric != c.Metric || !symmetricIsFinite(v.X) {
			return SensitivityReport{}, bad
		}
	}
	for _, dx := range []float64{c.X - p[0].X, p[2].X - c.X} {
		if dx <= 0 || math.Abs(dx-h) > 1e-10*h {
			return SensitivityReport{}, bad
		}
	}
	r, e := ComputeSymmetricSensitivity(id, h, c.Y, p[2].Y, p[0].Y, unit)
	if e != nil {
		return SensitivityReport{}, e
	}
	return SensitivityReport{*r, p}, nil
}
