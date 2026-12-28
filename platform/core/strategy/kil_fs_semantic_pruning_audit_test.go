package strategy

import "testing"

func TestKILFS10AuditValidGuardianDivide(t *testing.T) {
	cand := []KILFS10Candidate{{ID: "a1", Price: 10, Volume: 5, FutureFeature: false}}
	res := KILFS10Audit(cand)
	if res.ValidCount != 1 {
		t.Fatalf("expected 1 valid, got %d", res.ValidCount)
	}
	if len(res.InvalidCounts) != 0 {
		t.Fatalf("expected no invalid, got %v", res.InvalidCounts)
	}
	if res.UnknownCount != 0 {
		t.Fatalf("expected 0 unknown, got %d", res.UnknownCount)
	}
}

func TestKILFS10AuditInvalidPriceVolume(t *testing.T) {
	cand := []KILFS10Candidate{{ID: "b1", Price: -5, Volume: 0, FutureFeature: false}}
	res := KILFS10Audit(cand)
	if res.InvalidCounts[KILFS10ReasonInvalidPrice] != 1 {
		t.Fatalf("expected 1 invalid price, got %v", res.InvalidCounts)
	}
	if res.ValidCount != 0 || res.UnknownCount != 0 {
		t.Fatalf("unexpected counts: valid=%d, unknown=%d", res.ValidCount, res.UnknownCount)
	}
}

func TestKILFS10AuditRepeatedFundingQuote(t *testing.T) {
	cand := []KILFS10Candidate{{ID: "c1", Price: 10, Volume: 5, FutureFeature: false},
		{ID: "c1", Price: 15, Volume: 3, FutureFeature: false}}
	res := KILFS10Audit(cand)
	if res.ValidCount != 1 {
		t.Fatalf("expected 1 valid, got %d", res.ValidCount)
	}
	if res.InvalidCounts[KILFS10ReasonDuplicate] != 1 {
		t.Fatalf("expected 1 duplicate, got %v", res.InvalidCounts)
	}
}

func TestKILFS10AuditFutureFeature(t *testing.T) {
	cand := []KILFS10Candidate{{ID: "d1", Price: 10, Volume: 5, FutureFeature: true}}
	res := KILFS10Audit(cand)
	if res.InvalidCounts[KILFS10ReasonFuture] != 1 {
		t.Fatalf("expected 1 future feature, got %v", res.InvalidCounts)
	}
	if res.ValidCount != 0 {
		t.Fatalf("expected 0 valid, got %d", res.ValidCount)
	}
}

func TestKILFS10AuditDuplicateProposal(t *testing.T) {
	cand := []KILFS10Candidate{{ID: "e1", Price: 10, Volume: 5, FutureFeature: false},
		{ID: "e1", Price: 12, Volume: 4, FutureFeature: false}}
	res := KILFS10Audit(cand)
	if res.ValidCount != 1 || res.InvalidCounts[KILFS10ReasonDuplicate] != 1 {
		t.Fatalf("expected 1 valid, 1 duplicate, got %d valid, %v", res.ValidCount, res.InvalidCounts)
	}
}

func TestKILFS10AuditUnknownViaOracle(t *testing.T) {
	oracle := func(c KILFS10Candidate) string {
		if c.ID == "unknown" {
			return ""
		}
		// fallback to internal logic via KILFS10Audit
		if c.Price < 0 {
			return KILFS10ReasonInvalidPrice
		}
		return KILFS10ReasonValid
	}
	cand := []KILFS10Candidate{{ID: "unknown", Price: 10, Volume: 5, FutureFeature: false}}
	res := KILFS10AuditWithOracle(cand, oracle)
	if res.UnknownCount != 1 {
		t.Fatalf("expected 1 unknown, got %d", res.UnknownCount)
	}
}

func TestKILFS10AuditDeterministicAccounting(t *testing.T) {
	cand := []KILFS10Candidate{{ID: "f1", Price: 10, Volume: 5, FutureFeature: false},
		{ID: "g1", Price: -1, Volume: 5, FutureFeature: false},
		{ID: "h1", Price: 10, Volume: 0, FutureFeature: false},
		{ID: "i1", Price: 10, Volume: 5, FutureFeature: true}}
	res := KILFS10Audit(cand)
	total := res.ValidCount + res.UnknownCount
	for _, c := range res.InvalidCounts {
		total += c
	}
	if total != len(cand) {
		t.Fatalf("counts mismatch: summed %d != %d", total, len(cand))
	}
}
