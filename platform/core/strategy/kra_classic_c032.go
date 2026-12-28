package strategy

import (
	"encoding/hex"
	"errors"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"math/big"
	"sort"
	"strings"
)

// The legacy bar-only adapter does not possess point-in-time fundamentals.
// Never substitute candle momentum for quality or emit a strategy decision.
type T900x342KRAClassicC032 struct{}

func (k *T900x342KRAClassicC032) ID() string                                      { return "KRA-Classic-C032" }
func (k *T900x342KRAClassicC032) Version() int                                    { return 1 }
func (k *T900x342KRAClassicC032) OnBar(_ Context, _ domain.Bar) []domain.Decision { return nil }

const T900x342MaxAssets = 4096
const T900x342SyntheticScope = "SYNTHETIC_ONLY"
const T900x342DimensionlessUnit = "DIMENSIONLESS_FROZEN_SCORE"

// This is a generic synthetic quality hypothesis, not the verified QMJ method.
// Caller supplies independently pre-normalized, dimensionless profitability,
// growth and safety scores, higher means better, using a frozen training recipe.
// No report-derived transformation is fitted on this cross-section or future data.
type T900x342Plan struct {
	Dataset, RecipeVersion, Source string
	Scope, Unit, RecipeSHA256      string
	MetricSpecSHA256               [3]string
	Assets                         []string
	TrainEnd, Cutoff, MaxAge       int64
}
type T900x342Metric struct {
	Known                                       bool
	Score                                       float64
	PeriodEnd, AvailableAt                      int64
	EvidenceID                                  string
	Kind, Scope, Unit, RecipeSHA256, SpecSHA256 string
}
type T900x342Fundamental struct {
	Asset, Dataset, RecipeVersion, Source string
	Profitability, Growth, Safety         T900x342Metric
}
type T900x342Rank struct {
	Asset        string
	Quality      float64
	Rank         int
	QualityExact string
}
type T900x342Report struct {
	ExpectedAssets, ObservedAssets, CompleteAssets, MissingAssets, ExpectedMetrics, KnownMetrics, UnrepresentableScores int
	Status, Execution, Costs, Empirical                                                                                 string
	Ranking                                                                                                             []T900x342Rank
}

func t900x342ID(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func t900x342Digest(s string) bool {
	if len(s) != 64 || strings.ToLower(s) != s {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func t900x342Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

// T900x342AuditSyntheticQuality returns a complete-universe descriptive rank
// only if every frozen asset has all 3 timestamped, available and fresh metrics.
// Scores must have absolute value <=100, in the frozen recipe's dimensionless
// normalized unit. Plan and each metric bind explicit synthetic-only scope,
// canonical dimensionless unit, recipe and distinct metric-spec digests. These
// are frozen caller claims, not evidence of real-world provenance. Exact binary64
// rational averages determine rank/ties; float score is rounded display, and
// nonzero scores too small to represent suppress the ranking. Missing inputs
// suppress entire ranking (selection bias).
// A future/mismatched/invalid record rejects the entire report. No actual data
// admissibility, source proof, real profitability, signal, order or promotion.
func T900x342AuditSyntheticQuality(p T900x342Plan, in []T900x342Fundamental) (T900x342Report, error) {
	bad := T900x342Report{Status: "INVALID", Execution: "NOT_EVALUATED", Costs: "NOT_EVALUATED", Empirical: "HOLD"}
	if p.Scope != T900x342SyntheticScope || p.Unit != T900x342DimensionlessUnit || !t900x342Digest(p.RecipeSHA256) || !t900x342ID(p.Dataset) || !t900x342ID(p.RecipeVersion) || !t900x342ID(p.Source) || p.TrainEnd < 0 || p.Cutoff <= p.TrainEnd || p.MaxAge <= 0 || len(p.Assets) == 0 || len(p.Assets) > T900x342MaxAssets || len(in) > len(p.Assets) {
		return bad, errors.New("invalid frozen quality plan")
	}
	for i, h := range p.MetricSpecSHA256 {
		if !t900x342Digest(h) {
			return bad, errors.New("missing frozen quality metric spec digest")
		}
		for j := 0; j < i; j++ {
			if p.MetricSpecSHA256[j] == h {
				return bad, errors.New("quality metrics require distinct definitions")
			}
		}
	}
	kinds := [3]string{"PROFITABILITY", "GROWTH", "SAFETY"}
	members := map[string]bool{}
	for _, a := range p.Assets {
		if !t900x342ID(a) || members[a] {
			return bad, errors.New("invalid frozen quality universe")
		}
		members[a] = true
	}
	r := T900x342Report{ExpectedAssets: len(p.Assets), ObservedAssets: len(in), ExpectedMetrics: 3 * len(p.Assets), Status: "UNKNOWN", Execution: "NOT_EVALUATED", Costs: "NOT_EVALUATED", Empirical: "HOLD"}
	seen := map[string]bool{}
	type exactRank struct {
		rank  T900x342Rank
		score *big.Rat
	}
	ranks := make([]exactRank, 0, len(in))
	for _, f := range in {
		if !members[f.Asset] || seen[f.Asset] || f.Dataset != p.Dataset || f.RecipeVersion != p.RecipeVersion || f.Source != p.Source {
			return bad, errors.New("duplicate or mismatched quality evidence")
		}
		seen[f.Asset] = true
		var sum big.Rat
		complete := true
		for i, m := range []T900x342Metric{f.Profitability, f.Growth, f.Safety} {
			if !m.Known {
				if m != (T900x342Metric{}) {
					return bad, errors.New("unknown quality metric contains payload")
				}
				complete = false
				continue
			}
			if m.Kind != kinds[i] || m.Scope != p.Scope || m.Unit != p.Unit || m.RecipeSHA256 != p.RecipeSHA256 || m.SpecSHA256 != p.MetricSpecSHA256[i] || !t900x342Finite(m.Score) || math.Abs(m.Score) > 100 || m.PeriodEnd < 0 || m.AvailableAt < m.PeriodEnd || m.AvailableAt > p.Cutoff || !t900x342ID(m.EvidenceID) {
				return bad, errors.New("invalid or future quality metric")
			}
			if p.Cutoff-m.PeriodEnd > p.MaxAge {
				complete = false
				continue
			}
			r.KnownMetrics++
			sum.Add(&sum, new(big.Rat).SetFloat64(m.Score))
		}
		if complete {
			r.CompleteAssets++
			quality := new(big.Rat).Quo(&sum, big.NewRat(3, 1))
			displayed, _ := quality.Float64()
			if displayed == 0 && quality.Sign() != 0 {
				r.UnrepresentableScores++
				continue
			}
			ranks = append(ranks, exactRank{T900x342Rank{Asset: f.Asset, Quality: displayed, QualityExact: quality.RatString()}, quality})
		}
	}
	r.MissingAssets = r.ExpectedAssets - r.CompleteAssets
	if r.MissingAssets != 0 || r.ExpectedAssets < 2 || len(ranks) != r.ExpectedAssets {
		return r, nil
	}
	sort.Slice(ranks, func(i, j int) bool {
		cmp := ranks[i].score.Cmp(ranks[j].score)
		if cmp == 0 {
			return ranks[i].rank.Asset < ranks[j].rank.Asset
		}
		return cmp > 0
	})
	for i := range ranks {
		if i == 0 || ranks[i].score.Cmp(ranks[i-1].score) != 0 {
			ranks[i].rank.Rank = i + 1
		} else {
			ranks[i].rank.Rank = ranks[i-1].rank.Rank
		}
		r.Ranking = append(r.Ranking, ranks[i].rank)
	}
	r.Status = "SYNTHETIC_DIAGNOSTIC_ONLY"
	return r, nil
}
