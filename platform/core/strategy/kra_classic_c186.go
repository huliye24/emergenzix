package strategy

import (
	"errors"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"strings"
)

const maxIntervalMilliseconds = 15 * 60 * 1000
const c186MaxScenarios = 1024
const c186MaxShortBars = 60
const c186MaxPrice int64 = 1000000000000
const C186Unknown = "UNKNOWN"
const C186Filled = "SYNTHETIC_FILL"
const C186NoFill = "NO_FILL"
const C186NoSignal = "NO_SIGNAL"

// CheckConfirmation is a legacy timing-proximity helper only; domain.Bar
// has no actual availability contract. It cannot authorize confirmation.
func CheckConfirmation(bars []domain.Bar, idx int) bool {
	if idx < 0 || idx >= len(bars)-1 {
		return false
	}
	a, b := bars[idx].CloseTime, bars[idx+1].CloseTime
	return a >= 0 && b > a && b-a <= maxIntervalMilliseconds
}

type C186Identity struct{ Scope, DatasetVersion, Instrument, Venue, Source, PriceUnit, RuleVersion, ExecutionModel string }
type C186Scenario struct {
	ID                                                      string
	ParentOpen, ParentClose, ConfirmDeadline, EntryDeadline int64
	Side                                                    int
}
type C186Plan struct {
	Identity                    C186Identity
	FrozenAt, Cutoff, ShortStep int64
	ShortCount                  int
	Scenarios                   []C186Scenario
}
type C186Bar struct {
	Identity                                             C186Identity
	ScenarioID                                           string
	OpenAt, CloseAt, AvailableAt, Open, High, Low, Close int64
	Known                                                bool
}
type C186Receipt struct {
	Identity                                                    C186Identity
	ScenarioID, Variant, Status                                 string
	SignalAt, SignalKnownAt, At, AvailableAt, Price, FeePerUnit int64
}
type C186Row struct {
	ScenarioID        string
	Parent            C186Bar
	Short             []C186Bar
	Direct, Confirmed C186Receipt
}
type C186Signal struct {
	Status                           string
	EventAt, KnownAt, ReferencePrice int64
}
type C186Entry struct {
	Status                                                                            string
	At, KnownAt, DelayFromSignalMS, DelayFromParentMS, AdverseSlippageTicks, FeeTicks int64
	Known                                                                             bool
}
type C186ScenarioResult struct {
	ID                                                                                        string
	Parent, Confirmation                                                                      C186Signal
	ExpectedShort, InspectedShort, SkippedPreSignal, MissingShort, LateShort, UnexaminedShort int
	ConfirmationDelayKnown                                                                    bool
	CloseDelayMS, AvailabilityDelayMS                                                         int64
	Direct, Confirmed                                                                         C186Entry
	MatchedFills, MatchedOutcomes                                                             bool
	SlippageDeltaTicks                                                                        int64
}
type C186Report struct {
	Identity                                                                                          C186Identity
	Scope, EconomicStatus                                                                             string
	FrozenAt, Cutoff, ShortStep                                                                       int64
	ShortCount, Expected, Observed, Missing, MatchedFills, MatchedOutcomes, UnmatchedOutcomes         int
	DirectNoFill, ConfirmedNoFill, DirectUnknown, ConfirmedUnknown, DirectNoSignal, ConfirmedNoSignal int
	MatchedSlippageDeltaTicks                                                                         int64
	Results                                                                                           []C186ScenarioResult
}

func c186ID(s string) bool      { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c186Positive(v int64) bool { return v > 0 && v <= c186MaxPrice }
func c186PayloadValid(v C186Bar) bool {
	return c186Positive(v.Open) && c186Positive(v.High) && c186Positive(v.Low) && c186Positive(v.Close) && v.High >= v.Low && v.High >= v.Open && v.High >= v.Close && v.Low <= v.Open && v.Low <= v.Close
}
func c186Direction(b C186Bar, side int) bool { return int64(side)*(b.Close-b.Open) > 0 }

// C186LowerFrameStudy is a frozen synthetic timing and entry-slippage
// diagnostic, not a source strategy reproduction. Parent 15m direction
// requires full bar actual availability. Shorter confirmation uses the
// first qualifying full post-signal bar on an unbroken eligible prefix;
// a missing/late earlier bar is UNKNOWN, not silently skipped. Receipt
// fills occur strictly after the respective signal is actually known.
// No assumed execution or exit PnL; economic outputs remain UNKNOWN.
func C186LowerFrameStudy(p C186Plan, rows []C186Row) (C186Report, error) {
	fail := func() (C186Report, error) { return C186Report{}, errors.New("invalid frozen C186 lower-frame study") }
	id := p.Identity
	for _, s := range []string{id.DatasetVersion, id.Instrument, id.Venue, id.Source, id.PriceUnit, id.RuleVersion, id.ExecutionModel} {
		if !c186ID(s) {
			return fail()
		}
	}
	if id.Scope != "SYNTHETIC_OFFLINE" || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.ShortStep <= 0 || p.ShortStep >= maxIntervalMilliseconds || maxIntervalMilliseconds%p.ShortStep != 0 || p.ShortCount <= 0 || p.ShortCount > c186MaxShortBars || int64(p.ShortCount)*p.ShortStep > maxIntervalMilliseconds || len(p.Scenarios) == 0 || len(p.Scenarios) > c186MaxScenarios || len(rows) > len(p.Scenarios) {
		return fail()
	}
	expected := map[string]C186Scenario{}
	for _, s := range p.Scenarios {
		if !c186ID(s.ID) || (s.Side != 1 && s.Side != -1) || s.ParentOpen < p.FrozenAt || s.ParentClose <= s.ParentOpen || s.ParentClose-s.ParentOpen != maxIntervalMilliseconds || s.ParentOpen%maxIntervalMilliseconds != 0 || s.ConfirmDeadline <= s.ParentClose || s.ConfirmDeadline-s.ParentClose != int64(p.ShortCount)*p.ShortStep || s.EntryDeadline <= s.ConfirmDeadline || s.EntryDeadline-s.ConfirmDeadline > maxIntervalMilliseconds {
			return fail()
		}
		if _, ok := expected[s.ID]; ok {
			return fail()
		}
		expected[s.ID] = s
	}
	by := map[string]C186Row{}
	// Check routing/actual availability separately, and never validate unseen
	// future OHLC payload. Unknown observations must carry no hidden value.
	checkBar := func(b C186Bar, s C186Scenario, start, end int64) bool {
		if b.Identity != id || b.ScenarioID != s.ID || b.OpenAt != start || b.CloseAt != end {
			return false
		}
		if !b.Known {
			return b.AvailableAt == 0 && b.Open == 0 && b.High == 0 && b.Low == 0 && b.Close == 0
		}
		if b.AvailableAt < b.CloseAt {
			return false
		}
		if b.AvailableAt > p.Cutoff || b.AvailableAt > s.ConfirmDeadline {
			return true
		}
		return c186PayloadValid(b)
	}
	for _, r := range rows {
		s, ok := expected[r.ScenarioID]
		if !ok || len(r.Short) > p.ShortCount {
			return fail()
		}
		if _, ok := by[s.ID]; ok {
			return fail()
		}
		if !checkBar(r.Parent, s, s.ParentOpen, s.ParentClose) {
			return fail()
		}
		prev := s.ParentClose
		for _, b := range r.Short {
			if b.OpenAt < s.ParentClose || b.CloseAt <= b.OpenAt || b.CloseAt > s.ConfirmDeadline || b.CloseAt-b.OpenAt != p.ShortStep || (b.OpenAt-s.ParentClose)%p.ShortStep != 0 || b.CloseAt <= prev || !checkBar(b, s, b.OpenAt, b.CloseAt) {
				return fail()
			}
			prev = b.CloseAt
		}
		for i, v := range []C186Receipt{r.Direct, r.Confirmed} {
			if v == (C186Receipt{Status: C186Unknown}) {
				continue
			}
			name := []string{"DIRECT", "CONFIRMED"}[i]
			if v.Identity != id || v.ScenarioID != s.ID || v.Variant != name || v.AvailableAt <= 0 {
				return fail()
			}
			// Late receipt detail is not a historical result.
			if v.AvailableAt > p.Cutoff {
				continue
			}
			if v.Status != C186Filled && v.Status != C186NoFill {
				return fail()
			}
			if v.Status == C186Filled {
				if v.At <= 0 || v.AvailableAt < v.At || !c186Positive(v.Price) || v.FeePerUnit < 0 || v.FeePerUnit > c186MaxPrice {
					return fail()
				}
			} else if v.At != 0 || v.Price != 0 || v.FeePerUnit != 0 || v.AvailableAt < s.EntryDeadline {
				return fail()
			}
		}
		by[s.ID] = r
	}
	out := C186Report{Identity: id, Scope: "SYNTHETIC_CLOSED_15M_SHORT_CONFIRMATION_DELAY_SLIPPAGE_NOT_STRATEGY", EconomicStatus: "UNKNOWN_NO_EXIT_OR_REALIZED_RETURN_EVIDENCE", FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, ShortStep: p.ShortStep, ShortCount: p.ShortCount, Expected: len(p.Scenarios), Observed: len(by), Missing: len(p.Scenarios) - len(by)}
	for _, s := range p.Scenarios {
		r, exists := by[s.ID]
		v := C186ScenarioResult{ID: s.ID, Parent: C186Signal{Status: C186Unknown}, Confirmation: C186Signal{Status: C186Unknown}, ExpectedShort: p.ShortCount, UnexaminedShort: p.ShortCount, Direct: C186Entry{Status: C186Unknown}, Confirmed: C186Entry{Status: C186Unknown}}
		if exists {
			pb := r.Parent
			if pb.Known && pb.AvailableAt <= p.Cutoff && pb.AvailableAt <= s.ConfirmDeadline {
				if c186Direction(pb, s.Side) {
					v.Parent = C186Signal{"SIGNAL", pb.CloseAt, pb.AvailableAt, pb.Close}
					byShort := map[int64]C186Bar{}
					for _, b := range r.Short {
						byShort[b.OpenAt] = b
					}
					for i := 0; i < p.ShortCount; i++ {
						at := s.ParentClose + int64(i)*p.ShortStep
						v.InspectedShort++
						v.UnexaminedShort--
						if at < pb.AvailableAt {
							v.SkippedPreSignal++
							continue
						}
						b, ok := byShort[at]
						if !ok || !b.Known {
							v.MissingShort++
							break
						}
						if b.AvailableAt > p.Cutoff || b.AvailableAt > s.ConfirmDeadline {
							v.LateShort++
							break
						}
						if c186Direction(b, s.Side) {
							// Entire chronological eligible prefix must have been knowable:
							// a later event can reach us earlier than the prior consumed bar.
							known := b.AvailableAt
							for j := 0; j < i; j++ {
								a := s.ParentClose + int64(j)*p.ShortStep
								if a >= pb.AvailableAt && byShort[a].AvailableAt > known {
									known = byShort[a].AvailableAt
								}
							}
							v.Confirmation = C186Signal{"SIGNAL", b.CloseAt, known, b.Close}
							v.ConfirmationDelayKnown = true
							v.CloseDelayMS = b.CloseAt - pb.CloseAt
							v.AvailabilityDelayMS = known - pb.AvailableAt
							break
						}
					}
					if v.Confirmation.Status == C186Unknown && v.UnexaminedShort == 0 && v.MissingShort == 0 && v.LateShort == 0 && p.Cutoff >= s.ConfirmDeadline {
						v.Confirmation.Status = C186NoSignal
					}
				} else {
					v.Parent.Status = C186NoSignal
					v.Confirmation.Status = C186NoSignal
				}
			}
			interpret := func(sig C186Signal, f C186Receipt) (C186Entry, bool) {
				q := C186Entry{Status: C186Unknown}
				if f == (C186Receipt{Status: C186Unknown}) || f.AvailableAt > p.Cutoff {
					if sig.Status == C186NoSignal {
						q.Status = C186NoSignal
						q.Known = true
					}
					return q, true
				}
				if sig.Status != "SIGNAL" || f.SignalAt != sig.EventAt || f.SignalKnownAt != sig.KnownAt {
					return q, false
				}
				if f.Status == C186NoFill {
					q.Status = C186NoFill
					q.Known = true
					return q, true
				}
				if f.At <= sig.KnownAt || f.At > s.EntryDeadline {
					return q, false
				}
				q = C186Entry{Status: C186Filled, At: f.At, KnownAt: f.AvailableAt, DelayFromSignalMS: f.At - sig.KnownAt, DelayFromParentMS: f.At - v.Parent.KnownAt, AdverseSlippageTicks: int64(s.Side) * (f.Price - sig.ReferencePrice), FeeTicks: f.FeePerUnit, Known: true}
				return q, true
			}
			var ok bool
			if v.Direct, ok = interpret(v.Parent, r.Direct); !ok {
				return fail()
			}
			if v.Confirmed, ok = interpret(v.Confirmation, r.Confirmed); !ok {
				return fail()
			}
		}
		v.MatchedOutcomes = v.Direct.Known && v.Confirmed.Known
		if v.MatchedOutcomes {
			out.MatchedOutcomes++
		} else {
			out.UnmatchedOutcomes++
		}
		v.MatchedFills = v.Direct.Status == C186Filled && v.Confirmed.Status == C186Filled
		if v.MatchedFills {
			out.MatchedFills++
			v.SlippageDeltaTicks = v.Confirmed.AdverseSlippageTicks - v.Direct.AdverseSlippageTicks
			out.MatchedSlippageDeltaTicks += v.SlippageDeltaTicks
		}
		switch v.Direct.Status {
		case C186Unknown:
			out.DirectUnknown++
		case C186NoFill:
			out.DirectNoFill++
		case C186NoSignal:
			out.DirectNoSignal++
		}
		switch v.Confirmed.Status {
		case C186Unknown:
			out.ConfirmedUnknown++
		case C186NoFill:
			out.ConfirmedNoFill++
		case C186NoSignal:
			out.ConfirmedNoSignal++
		}
		out.Results = append(out.Results, v)
	}
	return out, nil
}
