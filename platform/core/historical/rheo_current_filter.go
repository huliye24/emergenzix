package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"
	"unicode/utf8"
)

// RHEO-CURRENT v0 estimates persistent log-price level, velocity per slot,
// common transient displacement and perpetual-specific basis. Research only:
// no fitted market parameters, trade signals, orders, or runtime integration.
type RHEOCurrentVector [4]float64
type RHEOCurrentCovariance [4][4]float64

type RHEOCurrentConfig struct {
	Version, SpotSource, PerpSource, Quote, BaseAsset string
	Step, DecisionLag                                 time.Duration
	RhoTransient, RhoBasis                            float64
	ProcessVariance, InitialVariance                  RHEOCurrentVector
	// Observation covariance for [log spot, log perpetual - log spot].
	// The cross covariance is not assumed zero.
	SpotVariance, SpreadVariance, CrossCovariance float64
	RobustZ                                       float64
}

// BaseAsset must be canonical BTC; caller must derive it from authenticated
// instrument metadata, not infer it from price or caller-selected source name.
type RHEOCurrentObservation struct {
	Known                    bool
	Source, Quote, BaseAsset string
	Price                    float64
	EventAt, AvailableAt     time.Time
}
type RHEOCurrentInput struct {
	Slot       time.Time
	Spot, Perp RHEOCurrentObservation
}
type RHEOCurrentState struct {
	ConfigDigest string
	Slot         time.Time
	Mean         RHEOCurrentVector
	Covariance   RHEOCurrentCovariance
}
type RHEOCurrentMode string

const (
	RHEOCurrentComplete    RHEOCurrentMode = "COMPLETE"
	RHEOCurrentPartialSpot RHEOCurrentMode = "PARTIAL_SPOT"
	RHEOCurrentPredictOnly RHEOCurrentMode = "PREDICT_ONLY"
)

type RHEOCurrentEstimate struct {
	State                                       RHEOCurrentState
	Mode                                        RHEOCurrentMode
	DecisionAt                                  time.Time
	Innovation, NormalizedInnovation, Inflation [2]float64
	InnovationKnown                             [2]bool
	// BasisObserved describes this step only, not certainty in latent basis.
	BasisObserved bool
}

func rheoCurrentFinite(x float64) bool   { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func rheoCurrentPositive(x float64) bool { return rheoCurrentFinite(x) && x > 0 }
func rheoCurrentSlot(c RHEOCurrentConfig, t time.Time) bool {
	unix := t.Unix()
	// The Unix conversion can wrap in both directions at extreme times.
	// Check its sign against chronological ordering before trusting the grid.
	return !t.IsZero() && t.Location() == time.UTC && t.Nanosecond() == 0 &&
		(unix < 0) == t.Before(time.Unix(0, 0).UTC()) &&
		time.Unix(unix, 0).UTC().Equal(t) && unix%int64(c.Step/time.Second) == 0
}
func rheoCurrentConfigID(c RHEOCurrentConfig) (string, error) {
	validID := func(s string) bool { return utf8.ValidString(s) && strings.TrimSpace(s) != "" }
	if !validID(c.Version) || !validID(c.SpotSource) || !validID(c.PerpSource) || c.SpotSource == c.PerpSource || !validID(c.Quote) || c.BaseAsset != "BTC" ||
		c.Step < time.Second || c.Step > 24*time.Hour || c.Step%time.Second != 0 ||
		c.DecisionLag < 0 || c.DecisionLag >= c.Step ||
		!rheoCurrentFinite(c.RhoTransient) || math.Abs(c.RhoTransient) >= 1 ||
		!rheoCurrentFinite(c.RhoBasis) || math.Abs(c.RhoBasis) >= 1 ||
		!rheoCurrentPositive(c.SpotVariance) || !rheoCurrentPositive(c.SpreadVariance) ||
		!rheoCurrentFinite(c.CrossCovariance) || !rheoCurrentPositive(c.RobustZ) {
		return "", errors.New("invalid current configuration")
	}
	// Compare the determinant sign exactly for finite binary64 inputs. Rat
	// products avoid overflow, underflow and rounding singular R to SPD.
	cross := new(big.Rat).SetFloat64(c.CrossCovariance)
	varianceProduct := new(big.Rat).Mul(new(big.Rat).SetFloat64(c.SpotVariance), new(big.Rat).SetFloat64(c.SpreadVariance))
	if new(big.Rat).Mul(cross, cross).Cmp(varianceProduct) >= 0 {
		return "", errors.New("observation covariance is not positive definite")
	}
	for i, q := range c.ProcessVariance {
		if !rheoCurrentFinite(q) || q < 0 || !rheoCurrentPositive(c.InitialVariance[i]) {
			return "", errors.New("invalid process or initial variance")
		}
	}
	// The transition is singular along an exactly memoryless component. It
	// still yields a positive definite prediction if that component receives
	// positive process noise. Reject configurations that must predict a zero
	// variance, instead of allowing initialization and failing at step one.
	if (c.RhoTransient == 0 && c.ProcessVariance[2] == 0) ||
		(c.RhoBasis == 0 && c.ProcessVariance[3] == 0) {
		return "", errors.New("memoryless state requires positive process variance")
	}
	b, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}
func rheoCurrentObservation(c RHEOCurrentConfig, slot time.Time, o RHEOCurrentObservation, source string) error {
	if !o.Known {
		return nil
	}
	if o.Source != source || o.Quote != c.Quote || o.BaseAsset != c.BaseAsset || !rheoCurrentPositive(o.Price) ||
		o.EventAt.Location() != time.UTC || !o.EventAt.Equal(slot) ||
		o.AvailableAt.IsZero() || o.AvailableAt.Location() != time.UTC ||
		o.AvailableAt.Before(slot) || o.AvailableAt.After(slot.Add(c.DecisionLag)) {
		return fmt.Errorf("invalid/late/mismatched observation %q", source)
	}
	return nil
}
func rheoCurrentInputOK(c RHEOCurrentConfig, in RHEOCurrentInput) error {
	if !rheoCurrentSlot(c, in.Slot) {
		return errors.New("invalid UTC observation slot")
	}
	cutoff := in.Slot.Add(c.DecisionLag)
	if c.DecisionLag > 0 && (!cutoff.After(in.Slot) || cutoff.Sub(in.Slot) != c.DecisionLag) {
		return errors.New("unrepresentable decision cutoff")
	}
	if err := rheoCurrentObservation(c, in.Slot, in.Spot, c.SpotSource); err != nil {
		return err
	}
	return rheoCurrentObservation(c, in.Slot, in.Perp, c.PerpSource)
}

// Cholesky verifies finite symmetric positive definite 4x4 covariance; do not
// regularize corrupt input or silently manufacture confidence.
func rheoCurrentPD(p RHEOCurrentCovariance) bool {
	// Exact Schur complements on the fixed 4x4 matrix avoid accepting a
	// singular state when a rounded Cholesky pivot happens to be positive.
	var a [4][4]big.Rat
	for i := range p {
		for j := range p[i] {
			if !rheoCurrentFinite(p[i][j]) || p[i][j] != p[j][i] {
				return false
			}
			a[i][j].SetFloat64(p[i][j])
		}
	}
	for k := 0; k < 4; k++ {
		if a[k][k].Sign() <= 0 {
			return false
		}
		for i := k + 1; i < 4; i++ {
			var scale big.Rat
			scale.Quo(&a[i][k], &a[k][k])
			for j := k + 1; j <= i; j++ {
				var term big.Rat
				term.Mul(&scale, &a[j][k])
				a[i][j].Sub(&a[i][j], &term)
			}
		}
	}
	return true
}
func rheoCurrentStateOK(s RHEOCurrentState) bool {
	for _, x := range s.Mean {
		if !rheoCurrentFinite(x) {
			return false
		}
	}
	return rheoCurrentPD(s.Covariance)
}
func rheoCurrentMul(a, b RHEOCurrentCovariance) (r RHEOCurrentCovariance) {
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			for k := 0; k < 4; k++ {
				r[i][j] += a[i][k] * b[k][j]
			}
		}
	}
	return
}
func rheoCurrentTranspose(a RHEOCurrentCovariance) (r RHEOCurrentCovariance) {
	for i := range a {
		for j := range a[i] {
			r[i][j] = a[j][i]
		}
	}
	return
}
func rheoCurrentSym(a RHEOCurrentCovariance) RHEOCurrentCovariance {
	for i := 0; i < 4; i++ {
		for j := i + 1; j < 4; j++ {
			v := a[i][j]/2 + a[j][i]/2
			a[i][j] = v
			a[j][i] = v
		}
	}
	return a
}

// RHEONewCurrent requires a valid synchronous spot/perpetual pair. The
// initial latent split is a convention, not an identified intrinsic value.
func RHEONewCurrent(c RHEOCurrentConfig, in RHEOCurrentInput) (RHEOCurrentState, error) {
	var st RHEOCurrentState
	d, err := rheoCurrentConfigID(c)
	if err != nil {
		return st, err
	}
	if err = rheoCurrentInputOK(c, in); err != nil {
		return st, err
	}
	if !in.Spot.Known || !in.Perp.Known {
		return st, errors.New("initial paired observations required")
	}
	st.ConfigDigest = d
	st.Slot = in.Slot
	s := math.Log(in.Spot.Price)
	f := math.Log(in.Perp.Price)
	st.Mean = RHEOCurrentVector{s, 0, 0, f - s}
	for i, v := range c.InitialVariance {
		st.Covariance[i][i] = v
	}
	if !rheoCurrentStateOK(st) {
		return RHEOCurrentState{}, errors.New("invalid initial numerical state")
	}
	return st, nil
}

// RHEOUpdateCurrent executes exactly one causal step. All exogenous flow
// coefficients and mode selection are intentionally outside this v0.
func RHEOUpdateCurrent(c RHEOCurrentConfig, prev RHEOCurrentState, in RHEOCurrentInput) (RHEOCurrentEstimate, error) {
	var zero RHEOCurrentEstimate
	d, err := rheoCurrentConfigID(c)
	if err != nil {
		return zero, err
	}
	if !rheoCurrentSlot(c, prev.Slot) || prev.ConfigDigest != d || !in.Slot.After(prev.Slot) || in.Slot.Sub(prev.Slot) != c.Step || !in.Slot.Equal(prev.Slot.Add(c.Step)) || !rheoCurrentStateOK(prev) {
		return zero, errors.New("invalid state, configuration change or nonconsecutive slot")
	}
	if err = rheoCurrentInputOK(c, in); err != nil {
		return zero, err
	}
	T := RHEOCurrentCovariance{{1, 1, 0, 0}, {0, 1, 0, 0}, {0, 0, c.RhoTransient, 0}, {0, 0, 0, c.RhoBasis}}
	next := RHEOCurrentState{ConfigDigest: d, Slot: in.Slot}
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			next.Mean[i] += T[i][j] * prev.Mean[j]
		}
	}
	P := rheoCurrentMul(rheoCurrentMul(T, prev.Covariance), rheoCurrentTranspose(T))
	for i, q := range c.ProcessVariance {
		P[i][i] += q
	}
	next.Covariance = rheoCurrentSym(P)
	P = next.Covariance
	if !rheoCurrentStateOK(next) {
		return zero, errors.New("invalid predicted numerical state")
	}
	out := RHEOCurrentEstimate{State: next, Mode: RHEOCurrentPredictOnly, DecisionAt: in.Slot.Add(c.DecisionLag)}
	if !in.Spot.Known {
		return out, nil
	} // no spot anchor, no measurement update
	n := 1
	out.Mode = RHEOCurrentPartialSpot
	if in.Perp.Known {
		n = 2
		out.Mode = RHEOCurrentComplete
		out.BasisObserved = true
	}
	H := [2][4]float64{{1, 0, 1, 0}, {0, 0, 0, 1}}
	y := [2]float64{math.Log(in.Spot.Price), 0}
	if n == 2 {
		y[1] = math.Log(in.Perp.Price) - y[0]
	}
	R := [2][2]float64{{c.SpotVariance, c.CrossCovariance}, {c.CrossCovariance, c.SpreadVariance}}
	var hp [2][4]float64
	var hph [2][2]float64
	for i := 0; i < n; i++ {
		for j := 0; j < 4; j++ {
			for k := 0; k < 4; k++ {
				hp[i][j] += H[i][k] * P[k][j]
			}
			y[i] -= H[i][j] * next.Mean[j]
		}
		for j := 0; j < n; j++ {
			for k := 0; k < 4; k++ {
				hph[i][j] += hp[i][k] * H[j][k]
			}
		}
		out.InnovationKnown[i] = true
		out.Innovation[i] = y[i]
		sii := hph[i][i] + R[i][i]
		if !rheoCurrentPositive(sii) {
			return zero, errors.New("invalid innovation variance")
		}
		z := y[i] / math.Sqrt(sii)
		infl := math.Max(1, math.Abs(z)/c.RobustZ)
		if !rheoCurrentFinite(z) || !rheoCurrentFinite(infl) {
			return zero, errors.New("invalid innovation")
		}
		out.NormalizedInnovation[i] = z
		out.Inflation[i] = infl
	}
	var rr, S [2][2]float64
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			rr[i][j] = out.Inflation[i] * R[i][j] * out.Inflation[j]
			S[i][j] = hph[i][j] + rr[i][j]
			if !rheoCurrentFinite(S[i][j]) || !rheoCurrentFinite(rr[i][j]) {
				return zero, errors.New("invalid robust measurement covariance")
			}
		}
	}
	// Solve the symmetric 1x1/2x2 system using Cholesky rather than forming
	// an unscaled determinant. K_i = solve(S, (H P)[:,i]).
	var K [4][2]float64
	if !rheoCurrentPositive(S[0][0]) {
		return zero, errors.New("nonpositive innovation system")
	}
	l00 := math.Sqrt(S[0][0])
	var l10, l11 float64
	if n == 2 {
		s01 := S[0][1]/2 + S[1][0]/2
		l10 = s01 / l00
		v := S[1][1] - l10*l10
		if !rheoCurrentPositive(v) {
			return zero, errors.New("singular innovation system")
		}
		l11 = math.Sqrt(v)
	}
	for i := 0; i < 4; i++ {
		z0 := hp[0][i] / l00
		if n == 1 {
			K[i][0] = z0 / l00
		} else {
			z1 := (hp[1][i] - l10*z0) / l11
			K[i][1] = z1 / l11
			K[i][0] = (z0 - l10*K[i][1]) / l00
		}
		for j := 0; j < n; j++ {
			next.Mean[i] += K[i][j] * y[j]
		}
	}
	// Joseph update (I-KH)P(I-KH)' + K R_eff K'.
	var A RHEOCurrentCovariance
	for i := 0; i < 4; i++ {
		A[i][i] = 1
		for j := 0; j < 4; j++ {
			for k := 0; k < n; k++ {
				A[i][j] -= K[i][k] * H[k][j]
			}
		}
	}
	pn := rheoCurrentMul(rheoCurrentMul(A, P), rheoCurrentTranspose(A))
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			for k := 0; k < n; k++ {
				for l := 0; l < n; l++ {
					pn[i][j] += K[i][k] * rr[k][l] * K[j][l]
				}
			}
		}
	}
	next.Covariance = rheoCurrentSym(pn)
	if !rheoCurrentStateOK(next) {
		return zero, errors.New("invalid updated numerical state")
	}
	out.State = next
	return out, nil
}
