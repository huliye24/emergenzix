package historical

import "testing"

func kilda23Cell(id, source, asset string, expected, valid int, scarcity, cost float64) KILDA23Cell {
	return KILDA23Cell{
		CellID: id, Source: source, Asset: asset, Field: "price", TimeWindow: "2021-01",
		MarketState: "trend", Expected: expected, Valid: valid, Unknown: 0,
		Scarcity: scarcity, Cost: cost, CostKnown: true,
		Permission: KILDA23PermissionPermitted, GapKind: KILDA23GapHistorical,
	}
}

func TestKILDA23RareEvidenceBeatsCommon(t *testing.T) {
	cells := []KILDA23Cell{
		kilda23Cell("common", "s1", "BTC", 1000, 100, 0.1, 1),
		kilda23Cell("rare", "s2", "RARE", 2, 0, 0.9, 1),
	}
	report := KILDA23PlanCollection(cells, KILDA23PlanConfig{Budget: 10, MaxCandidates: 2})
	if report.Status != KILDA23StatusOK {
		t.Fatalf("expected OK, got %s", report.Status)
	}
	if len(report.Candidates) != 2 || report.Candidates[0].CellID != "rare" {
		t.Fatalf("rare evidence must rank first: %+v", report.Candidates)
	}
	if report.Candidates[1].Underserved {
		t.Fatalf("valid=100 of 1000 should not be marked never-covered: %+v", report.Candidates[1])
	}
}

func TestKILDA23HoldsAndGapSeparation(t *testing.T) {
	unknownPermission := kilda23Cell("perm", "s1", "BTC", 10, 0, 0.8, 1)
	unknownPermission.Permission = "unknown"
	neverCaptured := kilda23Cell("event", "s1", "BTC", 10, 0, 0.8, 1)
	neverCaptured.GapKind = KILDA23GapNeverCaptured
	noCost := kilda23Cell("cost", "s1", "BTC", 10, 0, 0.8, 1)
	noCost.CostKnown = false
	report := KILDA23PlanCollection([]KILDA23Cell{unknownPermission, neverCaptured, noCost}, KILDA23PlanConfig{Budget: 100, MaxCandidates: 5})
	if report.Status != KILDA23StatusHold {
		t.Fatalf("expected HOLD, got %s", report.Status)
	}
	if len(report.Candidates) != 0 || len(report.Holds) != 3 {
		t.Fatalf("unexpected plan: %+v", report)
	}
	reasons := map[string]bool{}
	for _, h := range report.Holds {
		reasons[h.Reason] = true
	}
	for _, want := range []string{"permission_not_permitted", "event_stream_never_captured", "cost_unknown"} {
		if !reasons[want] {
			t.Fatalf("missing hold reason %s: %+v", want, report.Holds)
		}
	}
}

func TestKILDA23BudgetAndInvalidConfig(t *testing.T) {
	cells := []KILDA23Cell{kilda23Cell("a", "s1", "BTC", 10, 0, 0.8, 5), kilda23Cell("b", "s1", "BTC", 10, 0, 0.5, 5)}
	report := KILDA23PlanCollection(cells, KILDA23PlanConfig{Budget: 0, MaxCandidates: 2})
	if report.Status != KILDA23StatusBudgetExhausted || len(report.Candidates) != 0 {
		t.Fatalf("zero budget should be exhausted: %+v", report)
	}
	report = KILDA23PlanCollection(cells, KILDA23PlanConfig{Budget: 5, MaxCandidates: 1})
	if report.Status != KILDA23StatusOK || len(report.Candidates) != 1 {
		t.Fatalf("cap should select one: %+v", report)
	}
	invalid := KILDA23PlanCollection(cells, KILDA23PlanConfig{Budget: -1})
	if invalid.Status != KILDA23StatusInvalid || len(invalid.Candidates) != 0 {
		t.Fatalf("negative budget must be invalid with no partial result: %+v", invalid)
	}
	duplicate := KILDA23PlanCollection([]KILDA23Cell{cells[0], cells[0]}, KILDA23PlanConfig{Budget: 10})
	if duplicate.Status != KILDA23StatusInvalid || len(duplicate.Candidates) != 0 {
		t.Fatalf("duplicate cell must be invalid: %+v", duplicate)
	}
}
