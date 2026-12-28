package historical

import (
	"errors"
	"math"
	"math/big"
	"strings"
)

const H66MaxLossRows = 4096

// H66LossRow pairs candidate and fixed benchmark nonnegative losses at one
// window slot. Each input row represents one expected slot, not an estimate
// of returns. Missingness must be supplied explicitly and is not imputed.
type H66LossRow struct {
	Candidate, Benchmark       float64
	HasCandidate, HasBenchmark bool
}

// H66SkillInput describes one frozen window and one caller-declared loss
// unit (same metric and unit on both sides). NearZero is a prespecified
// threshold in that unit, never selected using the returned skill.
type H66SkillInput struct {
	WindowID, LossUnit string
	NearZero           float64
	Rows               []H66LossRow
}

// H66SkillResult uses only complete pairs in both means. Zero or near-zero
// benchmark loss, or no complete pairs, leaves skill undefined with Status.
// A negative skill is retained; it means worse paired loss, not negative P&L.
type H66SkillResult struct {
	WindowID, LossUnit                 string
	Expected, Complete, Missing        int
	CandidateMissing, BenchmarkMissing int
	MeanCandidate, MeanBenchmark       float64
	Skill                              float64
	MeansDefined, SkillDefined         bool
	Status                             string
}

func H66ForecastSkill(in H66SkillInput) (H66SkillResult, error) {
	finite := func(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
	validText := func(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
	if !validText(in.WindowID) || !validText(in.LossUnit) || !finite(in.NearZero) || in.NearZero < 0 || len(in.Rows) > H66MaxLossRows {
		return H66SkillResult{}, errors.New("invalid frozen loss window metadata or budget")
	}
	out := H66SkillResult{WindowID: in.WindowID, LossUnit: in.LossUnit, Expected: len(in.Rows)}
	// Exact binary64-to-rational conversion avoids overflow of intermediate
	// sums and cancellation in 1-candidate/benchmark. Float64 output must
	// be finite and may not erase nonzero results by underflow.
	c, b := new(big.Rat), new(big.Rat)
	for _, r := range in.Rows {
		if !finite(r.Candidate) || !finite(r.Benchmark) || r.Candidate < 0 || r.Benchmark < 0 {
			return H66SkillResult{}, errors.New("invalid nonnegative paired loss")
		}
		if !r.HasCandidate {
			out.CandidateMissing++
		}
		if !r.HasBenchmark {
			out.BenchmarkMissing++
		}
		if !r.HasCandidate || !r.HasBenchmark {
			out.Missing++
			continue
		}
		out.Complete++
		c.Add(c, new(big.Rat).SetFloat64(r.Candidate))
		b.Add(b, new(big.Rat).SetFloat64(r.Benchmark))
	}
	if out.Complete == 0 {
		out.Status = "NO_COMPLETE_PAIRS"
		return out, nil
	}
	n := big.NewRat(int64(out.Complete), 1)
	cm, bm := new(big.Rat).Quo(c, n), new(big.Rat).Quo(b, n)
	convert := func(r *big.Rat) (float64, error) {
		f, _ := r.Float64()
		if !finite(f) || (f == 0 && r.Sign() != 0) {
			return 0, errors.New("loss or skill outside nonzero finite float64 range")
		}
		return f, nil
	}
	var err error
	out.MeanCandidate, err = convert(cm)
	if err != nil {
		return H66SkillResult{}, err
	}
	out.MeanBenchmark, err = convert(bm)
	if err != nil {
		return H66SkillResult{}, err
	}
	out.MeansDefined = true
	if b.Sign() == 0 {
		out.Status = "ZERO_BENCHMARK"
		return out, nil
	}
	if bm.Cmp(new(big.Rat).SetFloat64(in.NearZero)) <= 0 {
		out.Status = "NEAR_ZERO_BENCHMARK"
		return out, nil
	}
	skill := new(big.Rat).Quo(new(big.Rat).Sub(b, c), b)
	out.Skill, err = convert(skill)
	if err != nil {
		return H66SkillResult{}, err
	}
	out.SkillDefined = true
	out.Status = "DEFINED"
	return out, nil
}
