package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strings"
	"unicode"
	"unicode/utf8"
)

const ME278MaxRows = 8192
const ME278MaxAssets = 16
const ME278MaxEvents = 128
const ME278MaxHorizon = 128

type ME278Identity struct{ Scope, Dataset, Version, Source, Venue, Calendar, ReturnUnit, TimeUnit string }
type ME278Event struct {
	ID, Kind, Origin string
	RegisteredAt, At int64
}
type ME278Plan struct {
	Identity                                       ME278Identity
	FrozenAt, Cutoff, Step, ResponseThresholdMicro int64
	Assets                                         []string
	Events                                         []ME278Event
	BaselineSlots                                  int
	Horizons                                       []int
}
type ME278Return struct {
	Identity                          ME278Identity
	PlanSHA, EventID, Asset           string
	Start, End, AvailableAt, LogMicro int64
	Known                             bool
}
type ME278Window struct {
	HorizonSlots, Expected, Known, Missing, NotDue int
	KnownTotal                                     bool
	SumMicro                                       int64
	MeanMicro, ResponseStatus                      string
}
type ME278AssetEvent struct {
	EventID, Kind, Origin, Asset string
	At                           int64
	Baseline                     ME278Window
	Responses                    []ME278Window
	FirstDeclaredResponseSlots   int
	FirstResponseKnown           bool
}
type ME278Count struct {
	Asset, Kind                                                                                             string
	HorizonSlots, ExpectedEvents, KnownEvents, MissingEvents, PendingEvents, Positive, Negative, NoResponse int
}
type ME278Report struct {
	Identity                         ME278Identity
	PlanSHA                          string
	Cutoff                           int64
	Rows                             []ME278AssetEvent
	Counts                           []ME278Count
	Status                           string
	ActualVerified, TradingPermitted bool
}

func me278Token(s string) bool {
	return s != "" && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func me278Synthetic(s string) bool {
	return me278Token(s) && strings.HasPrefix(s, "SYNTH-") && len(s) > 6
}
func ME278PlanSHA(p ME278Plan) string {
	id := p.Identity
	if id.Scope != "SYNTHETIC_METADATA_ONLY" || id.Calendar != "SYNTHETIC_CONTIGUOUS_UTC_GRID" || id.ReturnUnit != "MICRO_NATURAL_LOG_RETURN" || id.TimeUnit != "UTC_UNIX_MS" || !me278Token(id.Dataset) || !me278Token(id.Version) || !me278Token(id.Source) || !me278Token(id.Venue) || p.Step <= 0 || p.Step > 86400000 || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.ResponseThresholdMicro <= 0 || p.ResponseThresholdMicro > 1e12 || len(p.Assets) < 2 || len(p.Assets) > ME278MaxAssets || len(p.Events) < 1 || len(p.Events) > ME278MaxEvents || p.BaselineSlots < 1 || p.BaselineSlots > ME278MaxHorizon || len(p.Horizons) < 1 || len(p.Horizons) > ME278MaxHorizon {
		return ""
	}
	assets := map[string]bool{}
	for _, a := range p.Assets {
		if !me278Synthetic(a) || assets[a] {
			return ""
		}
		assets[a] = true
	}
	maxH := 0
	for _, h := range p.Horizons {
		if h <= maxH || h > ME278MaxHorizon {
			return ""
		}
		maxH = h
	}
	if len(p.Assets)*len(p.Events)*(maxH+p.BaselineSlots) > ME278MaxRows {
		return ""
	}
	pre := int64(p.BaselineSlots) * p.Step
	post := int64(maxH) * p.Step
	seen := map[string]bool{}
	last := p.FrozenAt
	for _, e := range p.Events {
		if !me278Token(e.ID) || seen[e.ID] || (e.Kind != "SHOCK" && e.Kind != "CONTROL") || !assets[e.Origin] || e.RegisteredAt <= 0 || e.RegisteredAt > p.FrozenAt || e.At <= pre || e.At%p.Step != 0 || e.At-pre < last || e.At-pre <= p.FrozenAt || e.At > math.MaxInt64-post {
			return ""
		}
		last = e.At + post
		seen[e.ID] = true
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("ME278-plan-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// ME278Audit evaluates only synthetic identities on the caller's same
// frozen UTC calendar. Every return belongs to a half-open interval
// [Start,End), known only after its actual receipt. First crossing is among
// declared horizons only, not optimized. No causal or forecast claim.
func ME278Audit(p ME278Plan, rows []ME278Return) (ME278Report, error) {
	var z ME278Report
	bad := func() (ME278Report, error) { return z, fmt.Errorf("invalid ME278 frozen synthetic cross response") }
	sha := ME278PlanSHA(p)
	if sha == "" || len(rows) > 2*ME278MaxRows {
		return bad()
	}
	assets := map[string]bool{}
	for _, a := range p.Assets {
		assets[a] = true
	}
	events := map[string]ME278Event{}
	for _, e := range p.Events {
		events[e.ID] = e
	}
	maxH := p.Horizons[len(p.Horizons)-1]
	type key struct {
		event, asset string
		start        int64
	}
	by := map[key]ME278Return{}
	for _, x := range rows {
		if x.AvailableAt > p.Cutoff || (!x.Known && x.AvailableAt == 0 && x.End > p.Cutoff) {
			continue
		}
		if !me278Token(x.EventID) {
			return bad()
		}
		e, ok := events[x.EventID]
		if !ok {
			return bad()
		}
		// Event identity is bounded solely to route baseline availability;
		// post-event baseline receipts cannot poison historical validation.
		if x.Start < e.At && x.AvailableAt > e.At {
			continue
		}
		if !me278Synthetic(x.Asset) {
			return bad()
		}
		lo := e.At - int64(p.BaselineSlots)*p.Step
		hi := e.At + int64(maxH)*p.Step
		if !ok || !assets[x.Asset] || x.Identity != p.Identity || x.PlanSHA != sha || x.Start < lo || x.Start >= hi || (x.Start-lo)%p.Step != 0 || x.End != x.Start+p.Step || x.End > p.Cutoff {
			return bad()
		}
		if !x.Known {
			if x.AvailableAt != 0 || x.LogMicro != 0 {
				return bad()
			}
			continue
		}
		if x.AvailableAt < x.End || x.LogMicro < -1e9 || x.LogMicro > 1e9 {
			return bad()
		}
		k := key{x.EventID, x.Asset, x.Start}
		if _, ok := by[k]; ok {
			return bad()
		}
		by[k] = x
	}
	r := ME278Report{Identity: p.Identity, PlanSHA: sha, Cutoff: p.Cutoff, Status: "SYNTHETIC_CONDITIONAL_RESPONSES_NOT_CAUSAL"}
	type countKey struct {
		asset, kind string
		h           int
	}
	counts := map[countKey]*ME278Count{}
	for _, a := range p.Assets {
		for _, kind := range []string{"SHOCK", "CONTROL"} {
			for _, h := range p.Horizons {
				counts[countKey{a, kind, h}] = &ME278Count{Asset: a, Kind: kind, HorizonSlots: h}
			}
		}
	}
	for _, e := range p.Events {
		for _, a := range p.Assets {
			q := ME278AssetEvent{EventID: e.ID, Kind: e.Kind, Origin: e.Origin, Asset: a, At: e.At}
			calc := func(start int64, n int) ME278Window {
				w := ME278Window{HorizonSlots: n, Expected: n, ResponseStatus: "UNKNOWN_MISSING"}
				var sum int64
				for j := 0; j < n; j++ {
					t := start + int64(j)*p.Step
					if t+p.Step > p.Cutoff {
						w.NotDue++
						continue
					}
					x, ok := by[key{e.ID, a, t}]
					if !ok {
						w.Missing++
						continue
					}
					w.Known++
					sum += x.LogMicro
				}
				if w.Missing == 0 && w.NotDue == 0 {
					w.KnownTotal = true
					w.SumMicro = sum
					w.MeanMicro = big.NewRat(sum, int64(n)).RatString()
					w.ResponseStatus = "KNOWN"
				} else if w.NotDue > 0 && w.Missing == 0 {
					w.ResponseStatus = "PENDING"
				}
				return w
			}
			q.Baseline = calc(e.At-int64(p.BaselineSlots)*p.Step, p.BaselineSlots)
			priorComplete := true
			for _, h := range p.Horizons {
				w := calc(e.At, h)
				c := counts[countKey{a, e.Kind, h}]
				c.ExpectedEvents++
				if w.KnownTotal {
					w.ResponseStatus = "NO_RESPONSE"
					if w.SumMicro >= p.ResponseThresholdMicro {
						w.ResponseStatus = "POSITIVE"
					} else if w.SumMicro <= -p.ResponseThresholdMicro {
						w.ResponseStatus = "NEGATIVE"
					}
				}
				if w.KnownTotal && q.Baseline.KnownTotal {
					c.KnownEvents++
					switch w.ResponseStatus {
					case "POSITIVE":
						c.Positive++
					case "NEGATIVE":
						c.Negative++
					default:
						c.NoResponse++
					}
					if !q.FirstResponseKnown && priorComplete && w.ResponseStatus != "NO_RESPONSE" {
						q.FirstResponseKnown = true
						q.FirstDeclaredResponseSlots = h
					}
				} else {
					priorComplete = false
					if w.Missing > 0 || q.Baseline.Missing > 0 {
						c.MissingEvents++
					} else {
						c.PendingEvents++
					}
				}
				q.Responses = append(q.Responses, w)
			}
			r.Rows = append(r.Rows, q)
		}
	}
	for _, a := range p.Assets {
		for _, kind := range []string{"SHOCK", "CONTROL"} {
			for _, h := range p.Horizons {
				c := counts[countKey{a, kind, h}]
				r.Counts = append(r.Counts, *c)
			}
		}
	}
	return r, nil
}
