package historical

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const Dwell269MaxSlots = 100000
const Dwell269Scope = "SYNTHETIC_OFFLINE"

// DwellObservation is the historical unbound shape, retained for source
// compatibility only. The legacy entry point fails closed because this
// shape cannot establish the frozen dataset or state-definition identity.
type DwellObservation struct {
	Asset, State  string
	At, Available int64
}
type DwellIdentity struct{ Scope, Source, DatasetVersion, StateVersion, TimeUnit string }
type DwellFrozenObservation struct {
	Identity    DwellIdentity
	Observation DwellObservation
}
type DwellPlan struct {
	Identity                      DwellIdentity
	Assets, States                []string
	Upper                         []int // inclusive upper age in bars; contiguous buckets
	FrozenAt, Start, Step, Cutoff int64 // UTC milliseconds; cutoff inclusive
}
type DwellEpisode struct {
	Asset, State          string
	FirstAt, LastAt       int64
	Bars                  int
	Left, Right           bool
	LeftReason, EndReason string
}
type DwellBucket struct {
	Lower, Upper                                           int
	AtRisk, Exits, Censored, GapCensored, TerminalCensored int
	ExitRate                                               *float64 // nil means undefined (not numerical zero)
	Defined                                                bool
	Status                                                 string
}
type DwellAssetCoverage struct {
	Asset                             string
	Expected, Observed, Missing, Late int
}
type DwellReport struct {
	Identity                                                             DwellIdentity
	Status                                                               string
	Expected, Received, Observed, Missing, Late                          int
	KnownOnsets, LeftTruncated, Completed, GapCensored, TerminalCensored int
	Episodes                                                             []DwellEpisode
	Table                                                                map[string][]DwellBucket
	Assets                                                               []DwellAssetCoverage
	// Frozen synthetic identity validated structurally; no actual market
	// provenance, timing authentication or empirical evidence asserted.
	ActualVerified bool
}

func Dwell269ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && !strings.EqualFold(s, "unknown") && strings.IndexFunc(s, unicode.IsControl) < 0
}

// StateDwell is a fail-closed legacy API. Caller should provide the exact
// frozen protocol and rows to StateDwellFrozen; no unbound evidence is scored.
func StateDwell(_ []DwellObservation, _ []string, _ []string, _ []int, _, _, _ int64) (DwellReport, bool) {
	return DwellReport{Status: "UNKNOWN_UNBOUND_IDENTITY"}, false
}

// StateDwellFrozen builds same-asset episodes and discrete age-bucket
// descriptive risk sets; the exit fraction counts observed exits divided by
// episodes at risk at the bucket's start, including censored in the bucket.
// It is not an uncensored/continuous-time survival estimator. Left-truncated
// episodes have unknown onset and are excluded from all age risk sets.
func StateDwellFrozen(p DwellPlan, v []DwellFrozenObservation) (DwellReport, bool) {
	bad := DwellReport{Status: "INVALID"}
	id := p.Identity
	if id.Scope != Dwell269Scope || !Dwell269ID(id.Source) || !Dwell269ID(id.DatasetVersion) || !Dwell269ID(id.StateVersion) || id.TimeUnit != "UTC_UNIX_MS" ||
		p.FrozenAt <= 0 || p.Start < p.FrozenAt || p.Step <= 0 || p.Cutoff < p.Start ||
		len(p.Assets) == 0 || len(p.Assets) > 1000 || len(p.States) == 0 || len(p.States) > 256 || len(p.Upper) == 0 || len(p.Upper) > 128 || len(v) > Dwell269MaxSlots {
		return bad, false
	}
	q := (p.Cutoff - p.Start) / p.Step
	if q >= Dwell269MaxSlots {
		return bad, false
	}
	slots := int(q) + 1
	if slots > Dwell269MaxSlots/len(p.Assets) || p.Upper[len(p.Upper)-1] < slots {
		return bad, false
	}
	lower := 1
	for _, b := range p.Upper {
		if b < lower || b > Dwell269MaxSlots {
			return bad, false
		}
		lower = b + 1
	}
	// The arithmetic is nonnegative and last expected slot <= cutoff.
	lastExpected := p.Start + q*p.Step
	out := DwellReport{Identity: id, Status: "UNKNOWN_INSUFFICIENT_KNOWN_ONSETS", Expected: slots * len(p.Assets), Received: len(v), Table: map[string][]DwellBucket{}}
	for _, s := range p.States {
		if !Dwell269ID(s) || out.Table[s] != nil {
			return bad, false
		}
		t := make([]DwellBucket, len(p.Upper))
		low := 1
		for i, b := range p.Upper {
			t[i] = DwellBucket{Lower: low, Upper: b, Status: "UNKNOWN"}
			low = b + 1
		}
		out.Table[s] = t
	}
	groups := map[string][]DwellObservation{}
	coverage := map[string]DwellAssetCoverage{}
	lastAt := map[string]int64{}
	assets := append([]string(nil), p.Assets...)
	sort.Strings(assets)
	for _, a := range assets {
		if _, exists := groups[a]; exists || !Dwell269ID(a) {
			return bad, false
		}
		groups[a] = nil
		coverage[a] = DwellAssetCoverage{Asset: a, Expected: slots}
	}
	for _, row := range v {
		x := row.Observation
		c, ok := coverage[x.Asset]
		if !ok || row.Identity != id || x.At < p.Start || x.At > lastExpected ||
			(x.At-p.Start)%p.Step != 0 || x.Available < x.At || x.At <= lastAt[x.Asset] {
			return bad, false
		}
		lastAt[x.Asset] = x.At
		if x.Available > p.Cutoff {
			// Actual availability metadata tells comparability; the late
			// state's payload is never inspected or used in a past episode.
			c.Late++
			out.Late++
		} else {
			if out.Table[x.State] == nil {
				return bad, false
			}
			groups[x.Asset] = append(groups[x.Asset], x)
			c.Observed++
			out.Observed++
		}
		coverage[x.Asset] = c
	}
	out.Missing = out.Expected - out.Observed
	for _, a := range assets {
		c := coverage[a]
		c.Missing = c.Expected - c.Observed
		out.Assets = append(out.Assets, c)
		g := groups[a]
		for i := 0; i < len(g); {
			j := i + 1
			for j < len(g) && g[j].At-g[j-1].At == p.Step && g[j].State == g[i].State {
				j++
			}
			e := DwellEpisode{Asset: a, State: g[i].State, FirstAt: g[i].At, LastAt: g[j-1].At, Bars: j - i, LeftReason: "KNOWN_ONSET", EndReason: "EXIT"}
			if i == 0 {
				e.Left = true
				if g[i].At == p.Start {
					e.LeftReason = "WINDOW_START"
				} else {
					e.LeftReason = "AFTER_GAP"
				}
			} else if g[i].At-g[i-1].At > p.Step {
				e.Left = true
				e.LeftReason = "AFTER_GAP"
			}
			if j == len(g) {
				e.Right = true
				if e.LastAt == lastExpected {
					e.EndReason = "CUTOFF"
				} else {
					e.EndReason = "TRAILING_GAP"
				}
			} else if g[j].At-g[j-1].At > p.Step {
				e.Right = true
				e.EndReason = "GAP"
			}
			out.Episodes = append(out.Episodes, e)
			i = j
			if e.Left {
				out.LeftTruncated++
				continue
			}
			out.KnownOnsets++
			k := sort.SearchInts(p.Upper, e.Bars)
			t := out.Table[e.State]
			for b := 0; b <= k; b++ {
				t[b].AtRisk++
			}
			switch e.EndReason {
			case "EXIT":
				t[k].Exits++
				out.Completed++
			case "CUTOFF":
				t[k].Censored++
				t[k].TerminalCensored++
				out.TerminalCensored++
			case "GAP", "TRAILING_GAP":
				t[k].Censored++
				t[k].GapCensored++
				out.GapCensored++
			}
		}
	}
	if out.KnownOnsets > 0 {
		out.Status = "SYNTHETIC_DESCRIPTIVE_ONLY"
	}
	for _, table := range out.Table {
		for i := range table {
			b := &table[i]
			if b.AtRisk > 0 {
				rate := float64(b.Exits) / float64(b.AtRisk)
				b.ExitRate = &rate
				b.Defined = true
				b.Status = "DEFINED_SYNTHETIC"
			}
		}
	}
	return out, true
}
