package historical

import (
	"math"
	"sort"
	"strings"
)

// KIL-DAP DA23: deterministic, bounded data-collection priority planning.
// This is an offline research primitive over caller-supplied synthetic cells.
// It never fetches data, changes permissions, purchases access, or ranks by
// retrospective profit.

const (
	KILDA23StatusOK              = "OK"
	KILDA23StatusPartial         = "PARTIAL"
	KILDA23StatusHold            = "HOLD"
	KILDA23StatusUnknown         = "UNKNOWN"
	KILDA23StatusInvalid         = "INVALID"
	KILDA23StatusBudgetExhausted = "BUDGET_EXHAUSTED"
)

const (
	KILDA23GapHistorical       = "recoverable_historical"
	KILDA23GapNeverCaptured    = "event_stream_never_captured"
	KILDA23PermissionPermitted = "permitted"
	KILDA23PermissionUnknown   = "unknown"
	KILDA23PermissionDenied    = "denied"
)

// KILDA23Cell is one frozen expected coverage cell. Expected/Valid/Unknown are
// caller-supplied counts (not invented availability); Scarcity is a
// preregistered value; Cost is the per-acquisition resource cost in an
// arbitrary declared unit. CostKnown must be true for a candidate.
type KILDA23Cell struct {
	CellID      string
	Source      string
	Asset       string
	Field       string
	TimeWindow  string
	MarketState string
	Expected    int
	Valid       int
	Unknown     int
	Scarcity    float64
	Cost        float64
	CostKnown   bool
	Permission  string
	GapKind     string
}

type KILDA23PlanConfig struct {
	Budget              float64
	MaxCandidates       int
	ScarcityWeight      float64
	UndercoverageWeight float64
	UnderservedBonus    float64
}

type KILDA23Candidate struct {
	CellID      string
	Source      string
	Asset       string
	Field       string
	TimeWindow  string
	MarketState string
	Priority    float64
	Cost        float64
	Expected    int
	Valid       int
	Unknown     int
	Gap         int
	Coverage    float64
	Underserved bool
	GapKind     string
	Reason      string
}

type KILDA23Hold struct {
	CellID string
	Reason string
}

type KILDA23Plan struct {
	Status          string
	Candidates      []KILDA23Candidate
	Holds           []KILDA23Hold
	Budget          float64
	BudgetUsed      float64
	BudgetRemaining float64
	Notes           []string
}

func kilda23Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func kilda23Permission(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case KILDA23PermissionPermitted:
		return KILDA23PermissionPermitted
	case KILDA23PermissionDenied, "forbidden", "disallowed":
		return KILDA23PermissionDenied
	default:
		return KILDA23PermissionUnknown
	}
}

func kilda23CanonicalID(c KILDA23Cell) string {
	return strings.ToUpper(strings.TrimSpace(c.Source)) + "|" +
		strings.ToUpper(strings.TrimSpace(c.Asset)) + "|" +
		strings.TrimSpace(c.Field) + "|" +
		strings.TrimSpace(c.TimeWindow) + "|" +
		strings.TrimSpace(c.MarketState)
}

// KILDA23PlanCollection returns a deterministic capped priority list. Unknown
// permissions, unknown cost, unknown gap kind, and event streams that were
// never captured are reported as HOLD rather than invented as opportunities.
func KILDA23PlanCollection(cells []KILDA23Cell, cfg KILDA23PlanConfig) KILDA23Plan {
	report := KILDA23Plan{Status: KILDA23StatusUnknown, Budget: cfg.Budget}
	if !kilda23Finite(cfg.Budget) || cfg.Budget < 0 || cfg.MaxCandidates < 0 ||
		!kilda23Finite(cfg.ScarcityWeight) || !kilda23Finite(cfg.UndercoverageWeight) ||
		!kilda23Finite(cfg.UnderservedBonus) {
		report.Status = KILDA23StatusInvalid
		report.Notes = append(report.Notes, "invalid_config")
		return report
	}
	if len(cells) == 0 {
		report.BudgetRemaining = cfg.Budget
		return report
	}
	sw, uw, ub := cfg.ScarcityWeight, cfg.UndercoverageWeight, cfg.UnderservedBonus
	if sw == 0 && uw == 0 && ub == 0 {
		sw, uw, ub = 0.60, 0.30, 0.10
	}
	if sw < 0 || uw < 0 || ub < 0 {
		report.Status = KILDA23StatusInvalid
		report.Notes = append(report.Notes, "negative_weight")
		return report
	}
	seen := make(map[string]struct{}, len(cells))
	candidates := make([]KILDA23Candidate, 0, len(cells))
	holds := make([]KILDA23Hold, 0)
	for _, cell := range cells {
		id := strings.TrimSpace(cell.CellID)
		if id == "" {
			id = kilda23CanonicalID(cell)
		}
		if id == "" {
			report.Status = KILDA23StatusInvalid
			report.Notes = append(report.Notes, "missing_cell_identity")
			return KILDA23Plan{Status: KILDA23StatusInvalid, Budget: cfg.Budget,
				BudgetRemaining: cfg.Budget, Notes: report.Notes}
		}
		if _, dup := seen[id]; dup {
			report.Status = KILDA23StatusInvalid
			report.Notes = append(report.Notes, "duplicate_cell:"+id)
			return KILDA23Plan{Status: KILDA23StatusInvalid, Budget: cfg.Budget,
				BudgetRemaining: cfg.Budget, Notes: report.Notes}
		}
		seen[id] = struct{}{}
		if cell.Expected < 0 || cell.Valid < 0 || cell.Unknown < 0 ||
			!kilda23Finite(cell.Scarcity) || !kilda23Finite(cell.Cost) || cell.Scarcity < 0 || cell.Cost < 0 {
			report.Status = KILDA23StatusInvalid
			report.Notes = append(report.Notes, "invalid_cell:"+id)
			return KILDA23Plan{Status: KILDA23StatusInvalid, Budget: cfg.Budget,
				BudgetRemaining: cfg.Budget, Notes: report.Notes}
		}
		if cell.Expected == 0 || cell.Valid >= cell.Expected {
			continue
		}
		hold := func(reason string) {
			holds = append(holds, KILDA23Hold{CellID: id, Reason: reason})
			report.Notes = append(report.Notes, reason+":"+id)
		}
		if kilda23Permission(cell.Permission) != KILDA23PermissionPermitted {
			hold("permission_not_permitted")
			continue
		}
		if cell.GapKind != KILDA23GapHistorical {
			if cell.GapKind == KILDA23GapNeverCaptured {
				hold("event_stream_never_captured")
			} else {
				hold("gap_kind_unknown")
			}
			continue
		}
		if !cell.CostKnown {
			hold("cost_unknown")
			continue
		}
		gap := cell.Expected - cell.Valid
		coverage := float64(cell.Valid) / float64(cell.Expected)
		under := 1.0 - coverage
		underserved := cell.Valid == 0
		bonus := 0.0
		if underserved {
			bonus = ub
		}
		priority := (sw*cell.Scarcity + uw*under + bonus) / (1.0 + cell.Cost)
		candidates = append(candidates, KILDA23Candidate{
			CellID: id, Source: strings.ToUpper(strings.TrimSpace(cell.Source)),
			Asset: strings.ToUpper(strings.TrimSpace(cell.Asset)), Field: cell.Field,
			TimeWindow: cell.TimeWindow, MarketState: cell.MarketState,
			Priority: priority, Cost: cell.Cost, Expected: cell.Expected,
			Valid: cell.Valid, Unknown: cell.Unknown, Gap: gap, Coverage: coverage,
			Underserved: underserved, GapKind: cell.GapKind,
			Reason: "recoverable_historical_gap",
		})
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Priority != candidates[j].Priority {
			return candidates[i].Priority > candidates[j].Priority
		}
		return candidates[i].CellID < candidates[j].CellID
	})
	remaining := cfg.Budget
	limit := len(candidates)
	if cfg.MaxCandidates > 0 && limit > cfg.MaxCandidates {
		limit = cfg.MaxCandidates
	}
	selected := make([]KILDA23Candidate, 0, limit)
	for _, c := range candidates {
		if len(selected) >= limit {
			break
		}
		if c.Cost > remaining+1e-12 {
			continue
		}
		remaining -= c.Cost
		selected = append(selected, c)
	}
	report.Candidates = selected
	report.Holds = holds
	report.BudgetUsed = cfg.Budget - remaining
	report.BudgetRemaining = remaining
	sort.Slice(report.Holds, func(i, j int) bool {
		if report.Holds[i].CellID != report.Holds[j].CellID {
			return report.Holds[i].CellID < report.Holds[j].CellID
		}
		return report.Holds[i].Reason < report.Holds[j].Reason
	})
	sort.Strings(report.Notes)
	switch {
	case len(selected) > 0 && len(holds) > 0:
		report.Status = KILDA23StatusPartial
	case len(selected) > 0:
		report.Status = KILDA23StatusOK
	case len(holds) > 0:
		report.Status = KILDA23StatusHold
	case len(candidates) > 0 && remaining < candidates[0].Cost:
		report.Status = KILDA23StatusBudgetExhausted
		report.Notes = append(report.Notes, "budget_exhausted")
	default:
		report.Status = KILDA23StatusUnknown
	}
	return report
}
