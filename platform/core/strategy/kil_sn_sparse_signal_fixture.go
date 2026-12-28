package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"math/rand"
)

const KILSN04MaxRows = 1024
const KILSN04MaxFeatures = 64

type KILSN04FeatureSpec struct {
	ID     string
	Weight int64
}
type KILSN04Anchor struct {
	ObservationAt, DecisionAt, TargetAt int64
	Sign                                int64
}
type KILSN04Plan struct {
	Scope, DatasetSHA, SourceSHA, FeatureUnit, TargetUnit, NoiseSeedID, DesignVarianceBasis string
	FrozenAt, HorizonMillis, NoiseSeed, SignalScale, NoiseScale, DesignSignedScoreVariance  int64
	Features                                                                                []KILSN04FeatureSpec
	Anchors                                                                                 []KILSN04Anchor
}
type KILSN04Feature struct {
	ID, DatasetSHA, SourceSHA, Unit string
	EventAt, AvailableAt            int64
	Known                           bool
	Value                           float64
}
type KILSN04Frame struct {
	ObservationAt int64
	Features      []KILSN04Feature
}
type KILSN04Row struct {
	ObservationAt, DecisionAt, TargetAt, NoiseAtoms, SignalAtoms, TargetAtoms int64
	Known                                                                     bool
}
type KILSN04Report struct {
	PlanSHA, NoiseSHA, Status, TargetSNR, RealizedSNR, SignalVariance, NoiseVariance string
	TargetSNRBasis                                                                   string
	TargetSNRKnown, RealizedSNRKnown, ActualVerified                                 bool
	Expected, Known, Unknown                                                         int
	Rows                                                                             []KILSN04Row
}

func kILSN04SHA(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func kILSN04Token(s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	for _, c := range s {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}
func kILSN04Hash(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(append([]byte("KILSN04-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func kILSN04Variance(v []int64) *big.Rat {
	n := big.NewInt(int64(len(v)))
	a, b := new(big.Int), new(big.Int)
	for _, x := range v {
		z := big.NewInt(x)
		a.Add(a, z)
		b.Add(b, new(big.Int).Mul(z, z))
	}
	num := new(big.Int).Sub(new(big.Int).Mul(b, n), new(big.Int).Mul(a, a))
	return new(big.Rat).SetFrac(num, new(big.Int).Mul(n, n))
}
func KILSN04PlanDigest(p KILSN04Plan) string {
	if p.DesignVarianceBasis != "SIGNED_WEIGHTED_SCORE_PRE_SCALE_POPULATION_VARIANCE" || p.Scope != "SYNTHETIC_DEVELOPMENT" || !kILSN04SHA(p.DatasetSHA) || !kILSN04SHA(p.SourceSHA) || !kILSN04Token(p.NoiseSeedID) || p.FeatureUnit != "INTEGER_FEATURE_ATOMS" || p.TargetUnit != "SYNTHETIC_TARGET_ATOMS" || p.NoiseSeed < 1 || p.NoiseSeed > 2147483646 || p.FrozenAt <= 0 || p.HorizonMillis <= 0 || p.SignalScale < 0 || p.SignalScale > 1000000 || p.NoiseScale < 0 || p.NoiseScale > 1000000 || p.DesignSignedScoreVariance < 0 || p.DesignSignedScoreVariance > 1000000000000000000 || len(p.Features) < 1 || len(p.Features) > KILSN04MaxFeatures || len(p.Anchors) < 2 || len(p.Anchors) > KILSN04MaxRows {
		return ""
	}
	seen := map[string]bool{}
	active := 0
	for _, f := range p.Features {
		if !kILSN04Token(f.ID) || seen[f.ID] || f.Weight < -1000 || f.Weight > 1000 {
			return ""
		}
		seen[f.ID] = true
		if f.Weight != 0 {
			active++
		}
	}
	if (p.SignalScale > 0 && active == 0) || active == len(p.Features) {
		return ""
	}
	for i, a := range p.Anchors {
		if a.ObservationAt <= p.FrozenAt || a.ObservationAt > math.MaxInt64-p.HorizonMillis || a.TargetAt != a.ObservationAt+p.HorizonMillis || a.DecisionAt < a.ObservationAt || a.DecisionAt >= a.TargetAt || (a.Sign != 1 && a.Sign != -1) || (i > 0 && a.ObservationAt <= p.Anchors[i-1].ObservationAt) {
			return ""
		}
	}
	return kILSN04Hash(p)
}

// Signal = frozen integer weighted score * signal scale * regime sign;
// noise is independent seeded Rademacher +/- noise scale, consumed for every
// anchor irrespective of feature availability, sign or signal scale. Target
// SNR uses caller-preregistered population variance of the signed score (weighted raw score multiplied by the frozen regime sign, before signal scale) and design noise variance;
// realized SNR uses exact population variances of matched known rows only.
// These are synthetic labels, not observed outcomes, empirical alpha or training.
func KILSN04Generate(p KILSN04Plan, frames []KILSN04Frame) (KILSN04Report, error) {
	bad := func() (KILSN04Report, error) {
		return KILSN04Report{}, fmt.Errorf("INVALID frozen synthetic sparse fixture")
	}
	h := KILSN04PlanDigest(p)
	if h == "" || len(frames) != len(p.Anchors) {
		return bad()
	}
	out := KILSN04Report{PlanSHA: h, Status: "SYNTHETIC_LABELS_ONLY", Expected: len(p.Anchors), TargetSNRBasis: "CALLER_ASSERTED_SIGNED_WEIGHTED_SCORE_PRE_SCALE_POPULATION_VARIANCE"}
	if p.NoiseScale != 0 {
		sv := new(big.Int).Mul(big.NewInt(p.DesignSignedScoreVariance), big.NewInt(p.SignalScale*p.SignalScale))
		out.TargetSNR = new(big.Rat).SetFrac(sv, big.NewInt(p.NoiseScale*p.NoiseScale)).RatString()
		out.TargetSNRKnown = true
	}
	rng := rand.New(rand.NewSource(p.NoiseSeed))
	rawNoise := []int64{}
	signals, noises := []int64{}, []int64{}
	for i, a := range p.Anchors {
		if frames[i].ObservationAt != a.ObservationAt || len(frames[i].Features) != len(p.Features) {
			return bad()
		}
		noise := p.NoiseScale
		if rng.Intn(2) == 0 {
			noise = -noise
		}
		rawNoise = append(rawNoise, noise)
		r := KILSN04Row{ObservationAt: a.ObservationAt, DecisionAt: a.DecisionAt, TargetAt: a.TargetAt, NoiseAtoms: noise, Known: true}
		var score int64
		for j, f := range frames[i].Features {
			spec := p.Features[j]
			if f.AvailableAt > a.DecisionAt {
				if spec.Weight != 0 {
					r.Known = false
				}
				continue
			}
			if f.ID != spec.ID || f.DatasetSHA != p.DatasetSHA || f.SourceSHA != p.SourceSHA || f.Unit != p.FeatureUnit || f.EventAt != a.ObservationAt || math.IsNaN(f.Value) || math.IsInf(f.Value, 0) || math.Abs(f.Value) > 1000000 || math.Trunc(f.Value) != f.Value {
				return bad()
			}
			if f.Known {
				if f.AvailableAt < f.EventAt {
					return bad()
				}
				score += spec.Weight * int64(f.Value)
			} else {
				if f.Value != 0 || f.AvailableAt != 0 {
					return bad()
				}
				if spec.Weight != 0 {
					r.Known = false
				}
			}
		}
		if r.Known {
			r.SignalAtoms = score * p.SignalScale * a.Sign
			r.TargetAtoms = r.SignalAtoms + noise
			out.Known++
			signals = append(signals, r.SignalAtoms)
			noises = append(noises, noise)
		} else {
			out.Unknown++
		}
		out.Rows = append(out.Rows, r)
	}
	out.NoiseSHA = kILSN04Hash(struct {
		ID      string
		Seed    int64
		Anchors []int64
		Noise   []int64
	}{p.NoiseSeedID, p.NoiseSeed, kILSN04Times(p.Anchors), rawNoise})
	if len(signals) >= 2 {
		sv, nv := kILSN04Variance(signals), kILSN04Variance(noises)
		out.SignalVariance = sv.RatString()
		out.NoiseVariance = nv.RatString()
		if nv.Sign() > 0 {
			out.RealizedSNR = new(big.Rat).Quo(sv, nv).RatString()
			out.RealizedSNRKnown = true
		}
	}
	if out.Unknown > 0 || !out.RealizedSNRKnown {
		out.Status = "UNKNOWN_OR_DEGENERATE_SNR"
	}
	return out, nil
}
func kILSN04Times(a []KILSN04Anchor) []int64 {
	v := make([]int64, len(a))
	for i, x := range a {
		v[i] = x.ObservationAt
	}
	return v
}
