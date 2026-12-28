package strategy

import (
	"errors"
	"math"
	"math/big"
	"sort"
	"strings"
)

const C043MaxEvents = 1024
const C043MaxPoints = 256
const C043MaxPrice int64 = 1000000000000

func c043ID(s string) bool      { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c043Positive(x int64) bool { return x > 0 && x <= C043MaxPrice }
func c043Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

// Legacy price-only ordinal return, never PEAD evidence. Invalid or
// insufficient samples are undefined, not measured zero.
func T900x356CalculatePEAD(prices []float64) float64 {
	if len(prices) < 2 || !c043Finite(prices[0]) || !c043Finite(prices[1]) || prices[0] <= 0 || prices[1] <= 0 {
		return math.NaN()
	}
	a, b := new(big.Rat).SetFloat64(prices[0]), new(big.Rat).SetFloat64(prices[1])
	v, _ := new(big.Rat).Quo(new(big.Rat).Sub(b, a), a).Float64()
	if !c043Finite(v) {
		return math.NaN()
	}
	return v
}

type C043Identity struct{ Scope, DatasetVersion, Asset, Instrument, AssetClass, Venue, Source, PriceUnit, FinancialUnit, Benchmark, ExpectationVersion string }
type C043EventPlan struct {
	ID, Period, ExpectationID                                string
	EarliestPublish, PublishDeadline, WindowStart, WindowEnd int64
}
type C043Plan struct {
	Identity               C043Identity
	FrozenAt, Cutoff, Step int64
	Events                 []C043EventPlan
}
type C043Expectation struct {
	Identity                       C043Identity
	EventID, Period, ExpectationID string
	Known                          bool
	AvailableAt, Value             int64
}
type C043Announcement struct {
	Identity                         C043Identity
	EventID, Period, ReleaseID       string
	Revision                         int
	PublishedAt, AvailableAt, Actual int64
}
type C043PricePoint struct {
	Identity                                                               C043Identity
	EventID                                                                string
	At, AssetAvailableAt, BenchmarkAvailableAt, AssetPrice, BenchmarkPrice int64
	AssetKnown, BenchmarkKnown                                             bool
}
type C043Row struct {
	EventID       string
	Expectation   C043Expectation
	Announcements []C043Announcement
	Prices        []C043PricePoint
}
type C043EventResult struct {
	ID, Status                                                                   string
	ExpectedPoints, MatchedPoints, MissingPoints, LatePoints, LaterRevisionCount int
	ExpectationKnown, AnnouncementKnown, SurpriseKnown, DriftKnown               bool
	AnnouncementAt, AnnouncementKnownAt, Surprise                                int64
	AssetReturn, BenchmarkReturn, AbnormalDrift                                  float64
}
type C043Report struct {
	Identity                                                                                        C043Identity
	Scope, Status, EconomicStatus                                                                   string
	Expected, Received, DriftKnown, MissingEvents, PositiveSurprise, NegativeSurprise, ZeroSurprise int
	Results                                                                                         []C043EventResult
}

func c043Value(x int64) bool         { return x >= -C043MaxPrice && x <= C043MaxPrice }
func c043Return(a, b int64) *big.Rat { return big.NewRat(b-a, a) }

// Explicit synthetic financial-report event study. Fixed expectation as of
// pre-announcement cutoff, first release only, later revisions diagnostic-only;
// no backfill from a revised report or price known after cutoff. Fixed price
// observation grid begins strictly after initial actual announcement arrival.
// Drift is endpoint asset simple return minus benchmark simple return, not
// a fill, trading PnL, strategy reconstruction, or empirical proof.
func C043FrozenPEAD(p C043Plan, rows []C043Row) (C043Report, error) {
	fail := func() (C043Report, error) {
		return C043Report{Status: "INVALID"}, errors.New("invalid C043 frozen financial event study")
	}
	id := p.Identity
	for _, s := range []string{id.DatasetVersion, id.Asset, id.Instrument, id.Venue, id.Source, id.PriceUnit, id.FinancialUnit, id.Benchmark, id.ExpectationVersion} {
		if !c043ID(s) {
			return fail()
		}
	}
	if id.Scope != "SYNTHETIC_OFFLINE" || id.AssetClass != "FINANCIAL_REPORTING_EQUITY" || id.Asset == id.Benchmark || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.Step <= 0 || len(p.Events) == 0 || len(p.Events) > C043MaxEvents || len(rows) > len(p.Events) {
		return fail()
	}
	expected := map[string]C043EventPlan{}
	periods := map[string]bool{}
	for _, s := range p.Events {
		if !c043ID(s.ID) || !c043ID(s.Period) || !c043ID(s.ExpectationID) || periods[s.Period] || s.EarliestPublish <= p.FrozenAt || s.PublishDeadline < s.EarliestPublish || s.WindowStart <= s.PublishDeadline || s.WindowEnd <= s.WindowStart || (s.WindowEnd-s.WindowStart)%p.Step != 0 || (s.WindowEnd-s.WindowStart)/p.Step >= C043MaxPoints {
			return fail()
		}
		if _, ok := expected[s.ID]; ok {
			return fail()
		}
		expected[s.ID] = s
		periods[s.Period] = true
	}
	by := map[string]C043Row{}
	for _, r := range rows {
		if _, ok := expected[r.EventID]; !ok {
			return fail()
		}
		if _, ok := by[r.EventID]; ok {
			return fail()
		}
		by[r.EventID] = r
	}
	out := C043Report{Identity: id, Scope: "SYNTHETIC_POST_ANNOUNCEMENT_ENDPOINT_DRIFT_NOT_EXECUTION", Status: "UNKNOWN_INCOMPLETE_EVENTS", EconomicStatus: "UNKNOWN_NO_FILL_EXIT_COST_OR_PNL_EVIDENCE", Expected: len(p.Events), Received: len(rows), MissingEvents: len(p.Events) - len(rows)}
	releaseIDs := map[string]bool{}
	for _, s := range p.Events {
		n := int((s.WindowEnd-s.WindowStart)/p.Step) + 1
		q := C043EventResult{ID: s.ID, Status: "UNKNOWN_MISSING_EVENT", ExpectedPoints: n, MissingPoints: n}
		r, ok := by[s.ID]
		if !ok {
			out.Results = append(out.Results, q)
			continue
		}
		q.Status = "UNKNOWN_EXPECTATION_OR_INITIAL_RELEASE"
		ex := r.Expectation
		if ex.Identity != id || ex.EventID != s.ID || ex.Period != s.Period || ex.ExpectationID != s.ExpectationID {
			return fail()
		}
		if !ex.Known {
			if ex.AvailableAt != 0 || ex.Value != 0 {
				return fail()
			}
		} else {
			if ex.AvailableAt <= 0 {
				return fail()
			}
			if ex.AvailableAt <= p.FrozenAt {
				if !c043Value(ex.Value) {
					return fail()
				}
				q.ExpectationKnown = true
			}
		}
		if len(r.Announcements) > C043MaxPoints || len(r.Prices) > n {
			return fail()
		}
		seen := map[int]bool{}
		publication := map[int]int64{}
		revisions := make([]int, 0, len(r.Announcements))
		var initial *C043Announcement
		for j := range r.Announcements {
			a := &r.Announcements[j]
			if a.Identity != id || a.EventID != s.ID || a.Period != s.Period || a.Revision < 1 || a.Revision > C043MaxPoints || !c043ID(a.ReleaseID) || seen[a.Revision] || releaseIDs[a.ReleaseID] || a.PublishedAt < s.EarliestPublish || a.AvailableAt < a.PublishedAt {
				return fail()
			}
			seen[a.Revision] = true
			publication[a.Revision] = a.PublishedAt
			revisions = append(revisions, a.Revision)
			releaseIDs[a.ReleaseID] = true
			if a.Revision == 1 {
				initial = a
			} else if a.AvailableAt <= p.Cutoff {
				q.LaterRevisionCount++
			}
		}
		// Revision order must have nondecreasing publication timestamps. Equal
		// milliseconds are allowed because distinct declared revision IDs order
		// coarse clocks; actual delivery can be out of order, never inferred.
		sort.Ints(revisions)
		for j := 1; j < len(revisions); j++ {
			if publication[revisions[j]] < publication[revisions[j-1]] {
				return fail()
			}
		}
		if initial != nil {
			if initial.AvailableAt <= p.Cutoff && initial.AvailableAt <= s.PublishDeadline {
				if !c043Value(initial.Actual) {
					return fail()
				}
				q.AnnouncementKnown = true
				q.AnnouncementAt = initial.PublishedAt
				q.AnnouncementKnownAt = initial.AvailableAt
				if q.ExpectationKnown {
					q.Surprise = initial.Actual - ex.Value
					q.SurpriseKnown = true
				}
			}
		}
		// Route price observations by exact frozen timestamp. Inspect payload only
		// when actually available by cutoff. Late or missing points are not zero.
		previous := int64(-1)
		var first, last C043PricePoint
		for _, x := range r.Prices {
			if x.Identity != id || x.EventID != s.ID || x.At < s.WindowStart || x.At > s.WindowEnd || (x.At-s.WindowStart)%p.Step != 0 || x.At <= previous {
				return fail()
			}
			previous = x.At
			check := func(known bool, at, price int64) int {
				if !known {
					if at != 0 || price != 0 {
						return -1
					}
					return 0
				}
				if at < x.At {
					return -1
				}
				if at > p.Cutoff {
					return 2
				}
				if !c043Positive(price) {
					return -1
				}
				return 1
			}
			a, b := check(x.AssetKnown, x.AssetAvailableAt, x.AssetPrice), check(x.BenchmarkKnown, x.BenchmarkAvailableAt, x.BenchmarkPrice)
			if a < 0 || b < 0 {
				return fail()
			}
			if a == 2 || b == 2 {
				q.LatePoints++
			}
			if a != 1 || b != 1 {
				continue
			}
			q.MatchedPoints++
			if x.At == s.WindowStart {
				first = x
			}
			if x.At == s.WindowEnd {
				last = x
			}
		}
		q.MissingPoints = n - q.MatchedPoints
		if q.SurpriseKnown {
			q.Status = "UNKNOWN_INCOMPLETE_POST_WINDOW"
			if q.MatchedPoints == n {
				a, b := c043Return(first.AssetPrice, last.AssetPrice), c043Return(first.BenchmarkPrice, last.BenchmarkPrice)
				q.AssetReturn, _ = a.Float64()
				q.BenchmarkReturn, _ = b.Float64()
				q.AbnormalDrift, _ = new(big.Rat).Sub(a, b).Float64()
				q.DriftKnown = true
				q.Status = "COMPLETE_SYNTHETIC_EVENT"
				out.DriftKnown++
				if q.Surprise > 0 {
					out.PositiveSurprise++
				} else if q.Surprise < 0 {
					out.NegativeSurprise++
				} else {
					out.ZeroSurprise++
				}
			}
		}
		out.Results = append(out.Results, q)
	}
	if out.DriftKnown == out.Expected {
		out.Status = "COMPLETE_SYNTHETIC_EVENT_STUDY"
	}
	return out, nil
}
