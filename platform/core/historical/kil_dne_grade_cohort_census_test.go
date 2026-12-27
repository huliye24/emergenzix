package historical

import "testing"

func TestKILDNEDN12CensusBasic(t *testing.T) {
	rows := []KILDNEDN12Row{
		{Quality: "S", Scope: "unit", Task: "train", SourceFamily: "fam", Regime: "reg", Split: "train", Date: "2024-01-01"},
		{Quality: "A", Scope: "unit", Task: "test", SourceFamily: "fam", Regime: "reg", Split: "valid", Date: "2024-01-01"},
		{Quality: "B", Scope: "unit", Task: "research", SourceFamily: "fam", Regime: "reg", Split: "train", Date: "2024-01-02"},
	}
	res := KILDNEDN12Census(rows)
	if res.Total != 3 {
		t.Fatalf("expected total 3, got %d", res.Total)
	}
	if res.Counts[KILDNEDN12GradeS] != 1 || res.Counts[KILDNEDN12GradeA] != 1 || res.Counts[KILDNEDN12GradeB] != 1 {
		t.Fatalf("counts mismatch %v", res.Counts)
	}
	if res.Duplicates != 0 {
		t.Fatalf("expected 0 duplicates, got %d", res.Duplicates)
	}
}

func TestKILDNEDN12CensusDuplicates(t *testing.T) {
	row := KILDNEDN12Row{Quality: "C", Scope: "unit", Task: "process", SourceFamily: "fam", Regime: "reg", Split: "train", Date: "2024-01-03"}
	rows := []KILDNEDN12Row{row, row}
	res := KILDNEDN12Census(rows)
	if res.Total != 1 {
		t.Fatalf("expected total 1, got %d", res.Total)
	}
	if res.Counts[KILDNEDN12GradeC] != 1 {
		t.Fatalf("expected C count 1, got %d", res.Counts[KILDNEDN12GradeC])
	}
	if res.Duplicates != 1 {
		t.Fatalf("expected 1 duplicate, got %d", res.Duplicates)
	}
}

func TestKILDNEDN12CensusUnknown(t *testing.T) {
	rows := []KILDNEDN12Row{{Quality: "X", Scope: "unit", Task: "unknown", SourceFamily: "fam", Regime: "reg", Split: "test", Date: "2024-01-04"}}
	res := KILDNEDN12Census(rows)
	if res.Counts[KILDNEDN12GradeUnknown] != 1 {
		t.Fatalf("expected UNKNOWN count 1, got %d", res.Counts[KILDNEDN12GradeUnknown])
	}
}

func TestKILDNEDN12CensusMixed(t *testing.T) {
	rows := []KILDNEDN12Row{
		{Quality: "S", Scope: "u", Task: "train", SourceFamily: "fam", Regime: "reg", Split: "train", Date: "2024-01-01"},
		{Quality: "S", Scope: "u", Task: "train", SourceFamily: "fam", Regime: "reg", Split: "train", Date: "2024-01-01"},
		{Quality: "D", Scope: "u", Task: "bad", SourceFamily: "fam", Regime: "reg", Split: "train", Date: "2024-01-02"},
		{Quality: "x", Scope: "u", Task: "bad", SourceFamily: "fam", Regime: "reg", Split: "train", Date: "2024-01-03"},
	}
	res := KILDNEDN12Census(rows)
	if res.Total != 3 {
		t.Fatalf("expected total 3, got %d", res.Total)
	}
	if res.Duplicates != 1 {
		t.Fatalf("expected 1 duplicate, got %d", res.Duplicates)
	}
	if res.Counts[KILDNEDN12GradeS] != 1 || res.Counts[KILDNEDN12GradeD] != 1 || res.Counts[KILDNEDN12GradeUnknown] != 1 {
		t.Fatalf("unexpected counts %v", res.Counts)
	}
}

func TestKILDNEDN12CensusEmpty(t *testing.T) {
	res := KILDNEDN12Census(nil)
	if res.Total != 0 || res.Duplicates != 0 {
		t.Fatalf("expected zero, got total %d, dup %d", res.Total, res.Duplicates)
	}
	for _, v := range res.Counts {
		if v != 0 {
			t.Fatalf("expected count 0, got %d", v)
		}
	}
}
