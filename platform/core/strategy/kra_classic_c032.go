package strategy

import (
	"errors"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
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

// This is a generic synthetic quality hypothesis, not the verified QMJ method.
// Caller supplies independently pre-normalized, dimensionless profitability,
// growth and safety scores, higher means better, using a frozen training recipe.
// No report-derived transformation is fitted on this cross-section or future data.
type T900x342Plan struct {
	Dataset, RecipeVersion, Source string
	Assets                         []string
	TrainEnd, Cutoff, MaxAge       int64
}
type T900x342Metric struct {
	Known                  bool
	Score                  float64
	PeriodEnd, AvailableAt int64
	EvidenceID             string
}
type T900x342Fundamental struct {
	Asset, Dataset, RecipeVersion, Source string
	Profitability, Growth, Safety         T900x342Metric
}
type T900x342Rank struct {
	Asset   string
	Quality float64
	Rank    int
}
type T900x342Report struct {
	ExpectedAssets, ObservedAssets, CompleteAssets, MissingAssets, ExpectedMetrics, KnownMetrics int
	Status, Execution, Costs, Empirical                                                          string
	Ranking                                                                                      []T900x342Rank
}

func t900x342ID(s string) bool      { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func t900x342Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

// T900x342AuditSyntheticQuality returns a complete-universe descriptive rank
// only if every frozen asset has all 3 timestamped, available and fresh metrics.
// Scores must have absolute value <=100, in the frozen recipe's dimensionless
// normalized unit. Missing inputs suppress entire ranking (selection bias).
// A future/mismatched/invalid record rejects the entire report. No actual data
// admissibility, source proof, real profitability, signal, order or promotion.
func T900x342AuditSyntheticQuality(p T900x342Plan, in []T900x342Fundamental) (T900x342Report, error) {
	bad := T900x342Report{Status: "INVALID", Execution: "NOT_EVALUATED", Costs: "NOT_EVALUATED", Empirical: "HOLD"}
	if !t900x342ID(p.Dataset) || !t900x342ID(p.RecipeVersion) || !t900x342ID(p.Source) || p.TrainEnd < 0 || p.Cutoff <= p.TrainEnd || p.MaxAge <= 0 || len(p.Assets) == 0 || len(p.Assets) > T900x342MaxAssets || len(in) > len(p.Assets) {
		return bad, errors.New("invalid frozen quality plan")
	}
	members := map[string]bool{}
	for _, a := range p.Assets {
		if !t900x342ID(a) || members[a] {
			return bad, errors.New("invalid frozen quality universe")
		}
		members[a] = true
	}
	r := T900x342Report{ExpectedAssets: len(p.Assets), ObservedAssets: len(in), ExpectedMetrics: 3 * len(p.Assets), Status: "UNKNOWN", Execution: "NOT_EVALUATED", Costs: "NOT_EVALUATED", Empirical: "HOLD"}
	seen := map[string]bool{}
	ranks := make([]T900x342Rank, 0, len(in))
	for _, f := range in {
		if !members[f.Asset] || seen[f.Asset] || f.Dataset != p.Dataset || f.RecipeVersion != p.RecipeVersion || f.Source != p.Source {
			return bad, errors.New("duplicate or mismatched quality evidence")
		}
		seen[f.Asset] = true
		sum := 0.
		complete := true
		for _, m := range []T900x342Metric{f.Profitability, f.Growth, f.Safety} {
			if !m.Known {
				if m != (T900x342Metric{}) {
					return bad, errors.New("unknown quality metric contains payload")
				}
				complete = false
				continue
			}
			if !t900x342Finite(m.Score) || math.Abs(m.Score) > 100 || m.PeriodEnd < 0 || m.AvailableAt < m.PeriodEnd || m.AvailableAt > p.Cutoff || !t900x342ID(m.EvidenceID) {
				return bad, errors.New("invalid or future quality metric")
			}
			if p.Cutoff-m.PeriodEnd > p.MaxAge {
				complete = false
				continue
			}
			r.KnownMetrics++
			sum += m.Score
		}
		if complete {
			r.CompleteAssets++
			ranks = append(ranks, T900x342Rank{Asset: f.Asset, Quality: sum / 3})
		}
	}
	r.MissingAssets = r.ExpectedAssets - r.CompleteAssets
	if r.MissingAssets != 0 || r.ExpectedAssets < 2 {
		return r, nil
	}
	sort.Slice(ranks, func(i, j int) bool {
		if ranks[i].Quality == ranks[j].Quality {
			return ranks[i].Asset < ranks[j].Asset
		}
		return ranks[i].Quality > ranks[j].Quality
	})
	for i := range ranks {
		if i == 0 || ranks[i].Quality != ranks[i-1].Quality {
			ranks[i].Rank = i + 1
		} else {
			ranks[i].Rank = ranks[i-1].Rank
		}
	}
	r.Ranking = ranks
	r.Status = "SYNTHETIC_DIAGNOSTIC_ONLY"
	return r, nil
}
