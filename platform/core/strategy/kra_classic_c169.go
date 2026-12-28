package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

const C169MaxWindows = 366
const C169DayMS int64 = 86400000

type C169Identity struct{ Scope, Dataset, Version, Source, Venue, TimeUnit string }
type C169Window struct {
	ID                   string
	FrozenAt, Start, End int64
	Symbols              []string
}
type C169Plan struct {
	Identity C169Identity
	Windows  []C169Window
	PlanSHA  string
	Cutoff   int64
}
type C169Observation struct {
	Identity                             C169Identity
	PlanSHA, WindowID, Symbol, ReceiptID string
	ObservedAt, AvailableAt              int64
	Known                                bool
}
type C169Row struct {
	WindowID, Symbol, Status, ReceiptID string
	Start, End                          int64
	Known                               bool
}
type C169Report struct {
	Identity                                                                      C169Identity
	PlanSHA, Status                                                               string
	Cutoff                                                                        int64
	Windows, UnfrozenWindows, EmptyWindows, Expected, Due, Known, Missing, NotDue int
	Rows                                                                          []C169Row
	TradingPermitted                                                              bool
}

func c169Token(s string) bool { return s != "" && len(s) <= 128 && strings.TrimSpace(s) == s }
func c169SyntheticSymbol(s string) bool {
	return c169Token(s) && strings.HasPrefix(s, "SYNTH-") && len(s) > 6
}

// C169Digest binds the ordered predeclared roster and caller freeze clocks,
// not real preregistration authentication. Cutoff is deliberately excluded
// because the same frozen observation roster is evaluated at any as-of time.
func C169Digest(p C169Plan) string {
	id := p.Identity
	if id.Scope != "SYNTHETIC_METADATA_ONLY" || id.TimeUnit != "UTC_UNIX_MS" || !c169Token(id.Dataset) || !c169Token(id.Version) || !c169Token(id.Source) || !c169Token(id.Venue) || len(p.Windows) < 1 || len(p.Windows) > C169MaxWindows {
		return ""
	}
	seen := map[string]bool{}
	var prev int64
	for _, w := range p.Windows {
		if !c169Token(w.ID) || seen[w.ID] || w.FrozenAt <= 0 || w.FrozenAt >= w.Start || w.Start < prev || w.End <= w.Start || w.End-w.Start > C169DayMS || w.Start/C169DayMS != (w.End-1)/C169DayMS || len(w.Symbols) > 3 {
			return ""
		}
		seen[w.ID] = true
		prev = w.End
		ss := map[string]bool{}
		for _, s := range w.Symbols {
			if !c169SyntheticSymbol(s) || ss[s] {
				return ""
			}
			ss[s] = true
		}
	}
	b, e := json.Marshal(struct {
		Identity C169Identity
		Windows  []C169Window
	}{id, p.Windows})
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("C169-frozen-observation-roster-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// C169Audit checks only synthetic observation metadata, not market discovery,
// cross-asset access, rank selection, outcomes, trade instructions or returns.
// Each UTC window has at most three frozen synthetic symbols. Late data never
// backfills the window. Missing/empty roster never gets a replacement.
func C169Audit(p C169Plan, rows []C169Observation) (C169Report, error) {
	var z C169Report
	bad := func() (C169Report, error) { return z, fmt.Errorf("invalid C169 frozen synthetic metadata") }
	d := C169Digest(p)
	if d == "" || p.PlanSHA != d || p.Cutoff < 0 || len(rows) > C169MaxWindows*6 {
		return bad()
	}
	windows := map[string]C169Window{}
	roster := map[[2]string]bool{}
	for _, w := range p.Windows {
		windows[w.ID] = w
		if w.FrozenAt > p.Cutoff {
			continue
		}
		for _, s := range w.Symbols {
			roster[[2]string{w.ID, s}] = true
		}
	}
	by := map[[2]string]C169Observation{}
	seen := map[string]bool{}
	for _, x := range rows {
		if x.AvailableAt > p.Cutoff {
			continue
		}
		w, ok := windows[x.WindowID]
		if !ok {
			return bad()
		}
		if w.FrozenAt > p.Cutoff || w.End > p.Cutoff {
			continue
		}
		if x.AvailableAt > w.End {
			continue
		}
		k := [2]string{x.WindowID, x.Symbol}
		if !roster[k] || x.Identity != p.Identity || x.PlanSHA != d {
			return bad()
		}
		if _, ok := by[k]; ok {
			return bad()
		}
		if !x.Known {
			if x.ObservedAt != 0 || x.AvailableAt != 0 || x.ReceiptID != "" {
				return bad()
			}
		} else {
			if !c169Token(x.ReceiptID) || seen[x.ReceiptID] || x.ObservedAt < w.Start || x.ObservedAt >= w.End || x.AvailableAt < x.ObservedAt {
				return bad()
			}
			seen[x.ReceiptID] = true
		}
		by[k] = x
	}
	r := C169Report{Identity: p.Identity, PlanSHA: d, Cutoff: p.Cutoff, Status: "SYNTHETIC_FROZEN_ROSTER_ONLY"}
	for _, w := range p.Windows {
		// Only the global declaration commitment and unfrozen-window count are
		// visible before the caller's declared freeze; no future symbols/counts.
		if w.FrozenAt > p.Cutoff {
			r.UnfrozenWindows++
			continue
		}
		r.Windows++
		if len(w.Symbols) == 0 {
			r.EmptyWindows++
		}
		for _, s := range w.Symbols {
			r.Expected++
			q := C169Row{WindowID: w.ID, Symbol: s, Start: w.Start, End: w.End, Status: "NOT_DUE"}
			if w.End > p.Cutoff {
				r.NotDue++
			} else {
				r.Due++
				q.Status = "UNKNOWN_MISSING_OR_LATE"
				if x, ok := by[[2]string{w.ID, s}]; ok && x.Known {
					q.Known = true
					q.Status = "KNOWN_SYNTHETIC_OBSERVATION_METADATA"
					q.ReceiptID = x.ReceiptID
					r.Known++
				} else {
					r.Missing++
				}
			}
			r.Rows = append(r.Rows, q)
		}
	}
	return r, nil
}
