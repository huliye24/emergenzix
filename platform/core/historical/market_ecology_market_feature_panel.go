package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const ME268MaxFields = 256
const ME268MaxRows = 1024

type ME268Identity struct{ Scope, Dataset, Version, Asset, Venue, Instrument, Timeframe, FeatureVersion, TimeUnit string }
type ME268Field struct {
	Name, Source, Unit, Version string
	Applicable                  bool
	MaxAge                      int64
}
type ME268Plan struct {
	Identity         ME268Identity
	FrozenAt, Cutoff int64
	Fields           []ME268Field
}
type ME268Observation struct {
	Identity                                         ME268Identity
	PlanSHA, Field, Source, Unit, Version, ReceiptID string
	ObservedAt, AvailableAt                          int64
	Applicable, Known                                bool
	Value                                            float64
}
type ME268Receipt struct {
	ReceiptID, SHA, Version string
	ObservedAt, AvailableAt int64
	Known                   bool
}
type ME268Item struct {
	Field                   ME268Field
	Status                  string
	Known                   bool
	Value                   float64
	ObservedAt, AvailableAt int64
	Receipts                []ME268Receipt
}
type ME268Report struct {
	Identity                                                             ME268Identity
	PlanSHA, Fingerprint                                                 string
	FrozenAt, Cutoff                                                     int64
	Expected, Applicable, NotApplicable, Valid, Missing, Stale, Conflict int
	CoverageKnown                                                        bool
	CoverageNumerator, CoverageDenominator                               int
	Fields                                                               []ME268Item
	Status                                                               string
	ActualVerified, TradingPermitted                                     bool
}

func me268Token(s string) bool {
	return s != "" && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func me268Hash(tag string, v any) string {
	b, e := json.Marshal(v)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte(tag+"\x00"), b...))
	return hex.EncodeToString(h[:])
}
func ME268PlanSHA(p ME268Plan) string {
	id := p.Identity
	if id.Scope != "SYNTHETIC_FEATURE_METADATA" || id.TimeUnit != "UTC_UNIX_MS" || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || len(p.Fields) < 1 || len(p.Fields) > ME268MaxFields {
		return ""
	}
	for _, s := range []string{id.Dataset, id.Version, id.Asset, id.Venue, id.Instrument, id.Timeframe, id.FeatureVersion} {
		if !me268Token(s) {
			return ""
		}
	}
	seen := map[string]bool{}
	for _, f := range p.Fields {
		if !me268Token(f.Name) || !me268Token(f.Source) || !me268Token(f.Unit) || !me268Token(f.Version) || f.MaxAge < 0 || seen[f.Name] {
			return ""
		}
		seen[f.Name] = true
	}
	p.Cutoff = 0
	p.Fields = append([]ME268Field(nil), p.Fields...)
	sort.Slice(p.Fields, func(i, j int) bool { return p.Fields[i].Name < p.Fields[j].Name })
	return me268Hash("ME268-plan-v1", p)
}

// ME268Panel groups caller-supplied versioned feature evidence only. Does
// not calculate features or select a newer value from conflicting receipts.
// Coverage denominator is the frozen applicable field roster; not-applicable
// fields excluded explicitly, missing/stale/conflict never used as zero.
func ME268Panel(p ME268Plan, rows []ME268Observation) (ME268Report, error) {
	var z ME268Report
	bad := func() (ME268Report, error) { return z, fmt.Errorf("invalid ME268 synthetic feature panel") }
	sha := ME268PlanSHA(p)
	if sha == "" || len(rows) > ME268MaxRows {
		return bad()
	}
	roster := map[string]ME268Field{}
	for _, f := range p.Fields {
		roster[f.Name] = f
	}
	by := map[string][]ME268Observation{}
	seen := map[string]string{}
	for _, x := range rows {
		if x.AvailableAt > p.Cutoff || (!x.Known && x.AvailableAt == 0 && x.ObservedAt > p.Cutoff) {
			continue
		}
		if !me268Token(x.Field) || !me268Token(x.Version) {
			return bad()
		}
		f, ok := roster[x.Field]
		if !ok || x.Identity != p.Identity || x.PlanSHA != sha || x.Source != f.Source || x.Unit != f.Unit || x.Applicable != f.Applicable {
			return bad()
		}
		if !x.Known {
			if x.ObservedAt != 0 || x.AvailableAt != 0 || x.Value != 0 || x.ReceiptID != "" || x.Version != f.Version {
				return bad()
			}
			// No-receipt sentinel cannot create a hash, conflict or duplicate.
			continue
		}
		if !me268Token(x.ReceiptID) || !x.Applicable || x.ObservedAt <= 0 || x.AvailableAt < x.ObservedAt || math.IsNaN(x.Value) || math.IsInf(x.Value, 0) || math.Abs(x.Value) > 1e12 {
			return bad()
		}
		h := me268Hash("ME268-receipt-v1", x)
		if old, ok := seen[x.ReceiptID]; ok {
			if old != h {
				return bad()
			}
			continue
		}
		seen[x.ReceiptID] = h
		by[x.Field] = append(by[x.Field], x)
	}
	fields := append([]ME268Field(nil), p.Fields...)
	sort.Slice(fields, func(i, j int) bool { return fields[i].Name < fields[j].Name })
	r := ME268Report{Identity: p.Identity, PlanSHA: sha, FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, Expected: len(fields), Status: "UNKNOWN_OR_INCOMPLETE_SYNTHETIC_PANEL"}
	for _, f := range fields {
		item := ME268Item{Field: f, Status: "MISSING"}
		list := by[f.Name]
		sort.Slice(list, func(i, j int) bool { return list[i].ReceiptID < list[j].ReceiptID })
		for _, x := range list {
			item.Receipts = append(item.Receipts, ME268Receipt{x.ReceiptID, me268Hash("ME268-receipt-v1", x), x.Version, x.ObservedAt, x.AvailableAt, x.Known})
		}
		if !f.Applicable {
			item.Status = "NOT_APPLICABLE"
			r.NotApplicable++
		} else {
			r.Applicable++
			if len(list) > 1 || len(list) == 1 && list[0].Version != f.Version {
				item.Status = "CONFLICT"
				r.Conflict++
			} else if len(list) == 0 || !list[0].Known {
				r.Missing++
			} else {
				x := list[0]
				item.ObservedAt = x.ObservedAt
				item.AvailableAt = x.AvailableAt
				if p.Cutoff-x.ObservedAt > f.MaxAge {
					item.Status = "STALE"
					r.Stale++
				} else {
					item.Known = true
					item.Value = x.Value
					item.Status = "VALID"
					r.Valid++
				}
			}
		}
		r.Fields = append(r.Fields, item)
	}
	r.CoverageNumerator = r.Valid
	r.CoverageDenominator = r.Applicable
	r.CoverageKnown = r.Applicable > 0
	if r.CoverageKnown && r.Valid == r.Applicable {
		r.Status = "COMPLETE_SYNTHETIC_FEATURE_PANEL"
	}
	r.Fingerprint = me268Hash("ME268-report-v1", r)
	return r, nil
}
