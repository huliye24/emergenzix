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

const ME274MaxSlots = 4096
const ME274FieldCount = 7

type ME274Identity struct{ Scope, Dataset, Version, Source, Asset, Venue, Contract, Category, TimeUnit string }
type ME274Plan struct {
	Identity                         ME274Identity
	Versions                         [7]string
	FrozenAt, FirstEnd, Step, Cutoff int64
	Count                            int
	StrongPriceBP, StrongOIBP        int64
}
type ME274Observation struct {
	Identity                                         ME274Identity
	PlanSHA, Field, Unit, Version                    string
	End, ObservedAt, AvailableAt, EffectiveAt, Value int64
	Known                                            bool
}
type ME274Cell struct {
	Field, Unit, Version                        string
	Known                                       bool
	ObservedAt, AvailableAt, EffectiveAt, Value int64
	Status                                      string
}
type ME274Row struct {
	End                                                        int64
	Cells                                                      [7]ME274Cell
	BasisKnown                                                 bool
	BasisBP                                                    string
	Quadrant, PriceStrength, OIStrength, FundingBasisAgreement string
}
type ME274Report struct {
	SettledDistinctEffectiveTimes                                                                                                     int // synthetic observed funding event keys, NOT actual event count
	FundingCountStatus                                                                                                                string
	Identity                                                                                                                          ME274Identity
	PlanSHA                                                                                                                           string
	Cutoff                                                                                                                            int64
	Expected, Due, NotDue, ExpectedPairs, KnownPairs, UnknownPairs, NotDuePairs, UnchangedPairs, BasisKnown, FundingBasisDisagreement int
	ExpectedFields, KnownFields, MissingFields                                                                                        [7]int
	Quadrants                                                                                                                         [4]int
	Rows                                                                                                                              []ME274Row
	Status                                                                                                                            string
	ActualVerified, TradingPermitted                                                                                                  bool
}

func me274Token(s string) bool {
	return s != "" && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func me274Fields() [7]string {
	return [7]string{"MARK", "INDEX", "OI", "FUNDING_FORECAST", "FUNDING_SETTLED", "TAKER_SIGNED", "TRADE_VOLUME"}
}
func me274Units() [7]string {
	return [7]string{"PRICE_TICKS", "PRICE_TICKS", "CONTRACTS", "FUNDING_BP", "FUNDING_BP", "BASE_LOTS", "BASE_LOTS"}
}
func ME274PlanSHA(p ME274Plan) string {
	id := p.Identity
	if id.Scope != "SYNTHETIC_ENGINEERING" || id.TimeUnit != "UTC_UNIX_MS" || (id.Category != "PERPETUAL" && id.Category != "DATED_FUTURE") || !me274Token(id.Dataset) || !me274Token(id.Version) || !me274Token(id.Source) || !me274Token(id.Asset) || !me274Token(id.Venue) || !me274Token(id.Contract) || p.Step <= 0 || p.FirstEnd <= p.Step || p.FrozenAt <= 0 || p.FrozenAt >= p.FirstEnd-p.Step || p.Cutoff < p.FrozenAt || p.Count < 1 || p.Count > ME274MaxSlots || int64(p.Count-1) > (math.MaxInt64-p.FirstEnd)/p.Step || p.StrongPriceBP < 1 || p.StrongPriceBP > 1000000 || p.StrongOIBP < 1 || p.StrongOIBP > 1000000 {
		return ""
	}
	for i, v := range p.Versions {
		if id.Category == "DATED_FUTURE" && (i == 3 || i == 4) {
			if v != "" {
				return ""
			}
		} else if !me274Token(v) {
			return ""
		}
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("ME274-plan-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func me274Strength(prev, now, threshold int64) string {
	if prev == 0 {
		return "UNKNOWN_ZERO_BASE"
	}
	d := now - prev
	if d < 0 {
		d = -d
	}
	if d == 0 {
		return "UNCHANGED"
	}
	if d*10000 >= threshold*prev {
		return "STRONG"
	}
	return "WEAK"
}

// ME274Audit validates complete caller-supplied fields without attributing
// direction to OI ownership or interpreting signed taker flow as net capital.
// Every slot is as-of its own close. Funding forecast and actual settlement
// have distinct effective times and sources of evidence; late never backfills.
func ME274Audit(p ME274Plan, rows []ME274Observation) (ME274Report, error) {
	var z ME274Report
	bad := func() (ME274Report, error) { return z, fmt.Errorf("invalid ME274 synthetic derivative context") }
	sha := ME274PlanSHA(p)
	if sha == "" || len(rows) > 2*ME274MaxSlots*ME274FieldCount {
		return bad()
	}
	fields, units := me274Fields(), me274Units()
	idx := map[string]int{}
	for i, f := range fields {
		idx[f] = i
	}
	last := p.FirstEnd + int64(p.Count-1)*p.Step
	type key struct {
		end int64
		i   int
	}
	by := map[key]ME274Observation{}
	settled := map[int64]int64{}
	for _, x := range rows {
		if x.AvailableAt > p.Cutoff || (!x.Known && x.AvailableAt == 0 && x.End > p.Cutoff) {
			continue
		}
		// Positive declared slot time establishes own-close invisibility even if
		// later routing metadata would be malformed. No historical effect.
		if x.End > 0 && x.AvailableAt > x.End {
			continue
		}
		if x.End < p.FirstEnd || x.End > last || (x.End-p.FirstEnd)%p.Step != 0 {
			return bad()
		}
		if x.End > p.Cutoff {
			return bad()
		}
		if !me274Token(x.Field) {
			return bad()
		}
		i, ok := idx[x.Field]
		if !ok || p.Versions[i] == "" || x.Identity != p.Identity || x.PlanSHA != sha || x.Unit != units[i] || x.Version != p.Versions[i] {
			return bad()
		}
		if !x.Known {
			if x.ObservedAt != 0 || x.AvailableAt != 0 || x.EffectiveAt != 0 || x.Value != 0 {
				return bad()
			}
			continue
		}
		if x.ObservedAt <= 0 || x.ObservedAt > x.End || x.AvailableAt < x.ObservedAt {
			return bad()
		}
		if i == 3 || i == 4 {
			if x.Value < -1000000 || x.Value > 1000000 || (i == 3 && x.EffectiveAt <= x.End) || (i == 4 && (x.EffectiveAt <= 0 || x.EffectiveAt > x.ObservedAt)) {
				return bad()
			}
		} else {
			if x.ObservedAt != x.End || x.EffectiveAt != 0 || x.Value > 1e9 || x.Value < -1e9 {
				return bad()
			}
			if (i == 0 || i == 1) && x.Value <= 0 || i == 2 && x.Value < 0 || i == 6 && x.Value < 0 {
				return bad()
			}
		}
		if i == 4 {
			if old, ok := settled[x.EffectiveAt]; ok && old != x.Value {
				return bad()
			}
			settled[x.EffectiveAt] = x.Value
		}
		k := key{x.End, i}
		if _, ok := by[k]; ok {
			return bad()
		}
		by[k] = x
	}
	r := ME274Report{SettledDistinctEffectiveTimes: len(settled), FundingCountStatus: "FIELD_COUNTS_ARE_SYNTHETIC_SNAPSHOT_SUPPORT_NOT_ACTUAL_EVENTS", Identity: p.Identity, PlanSHA: sha, Cutoff: p.Cutoff, Expected: p.Count, ExpectedPairs: p.Count - 1, Status: "SYNTHETIC_CONTEXT_ONLY_NO_POSITION_OWNER_INFERENCE"}
	var prev ME274Row
	for j := 0; j < p.Count; j++ {
		end := p.FirstEnd + int64(j)*p.Step
		q := ME274Row{End: end, Quadrant: "UNKNOWN", PriceStrength: "UNKNOWN", OIStrength: "UNKNOWN", FundingBasisAgreement: "UNKNOWN"}
		for i, f := range fields {
			cell := ME274Cell{Field: f, Unit: units[i], Version: p.Versions[i], Status: "NOT_APPLICABLE"}
			if p.Versions[i] != "" {
				r.ExpectedFields[i]++
				cell.Status = "NOT_DUE"
				if end <= p.Cutoff {
					cell.Status = "MISSING"
					if x, ok := by[key{end, i}]; ok {
						cell.Status = "KNOWN"
						cell.Known = true
						cell.ObservedAt = x.ObservedAt
						cell.AvailableAt = x.AvailableAt
						cell.EffectiveAt = x.EffectiveAt
						cell.Value = x.Value
						r.KnownFields[i]++
					} else {
						r.MissingFields[i]++
					}
				}
			}
			q.Cells[i] = cell
		}
		if end > p.Cutoff {
			r.NotDue++
			if j > 0 {
				r.NotDuePairs++
			}
			r.Rows = append(r.Rows, q)
			continue
		}
		r.Due++
		if q.Cells[5].Known && q.Cells[6].Known && (q.Cells[5].Value > q.Cells[6].Value || q.Cells[5].Value < -q.Cells[6].Value) {
			return bad()
		}
		if q.Cells[0].Known && q.Cells[1].Known {
			d := q.Cells[0].Value - q.Cells[1].Value
			q.BasisKnown = true
			q.BasisBP = big.NewRat(d*10000, q.Cells[1].Value).RatString()
			r.BasisKnown++
			if q.Cells[4].Known {
				fund := q.Cells[4].Value
				q.FundingBasisAgreement = "ZERO_COMPONENT"
				if d != 0 && fund != 0 {
					if (d > 0) == (fund > 0) {
						q.FundingBasisAgreement = "SAME_SIGN"
					} else {
						q.FundingBasisAgreement = "SIGN_DISAGREEMENT_NOT_CAUSAL"
						r.FundingBasisDisagreement++
					}
				}
			}
		}
		if j > 0 {
			if prev.Cells[0].Known && prev.Cells[2].Known && q.Cells[0].Known && q.Cells[2].Known {
				dp := q.Cells[0].Value - prev.Cells[0].Value
				doi := q.Cells[2].Value - prev.Cells[2].Value
				r.KnownPairs++
				q.PriceStrength = me274Strength(prev.Cells[0].Value, q.Cells[0].Value, p.StrongPriceBP)
				q.OIStrength = me274Strength(prev.Cells[2].Value, q.Cells[2].Value, p.StrongOIBP)
				switch {
				case dp > 0 && doi > 0:
					q.Quadrant = "PRICE_UP_OI_UP"
					r.Quadrants[0]++
				case dp > 0 && doi < 0:
					q.Quadrant = "PRICE_UP_OI_DOWN"
					r.Quadrants[1]++
				case dp < 0 && doi < 0:
					q.Quadrant = "PRICE_DOWN_OI_DOWN"
					r.Quadrants[2]++
				case dp < 0 && doi > 0:
					q.Quadrant = "PRICE_DOWN_OI_UP"
					r.Quadrants[3]++
				default:
					q.Quadrant = "ONE_OR_BOTH_UNCHANGED"
					r.UnchangedPairs++
				}
			} else {
				r.UnknownPairs++
			}
		}
		prev = q
		r.Rows = append(r.Rows, q)
	}
	return r, nil
}
