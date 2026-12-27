package historical

import "testing"

func TestKILDA07_AuditDuplicateCrossSplit(t *testing.T) {
	items := []KILDA07_CorpusItem{
		{ID: "A", Split: "train", Content: "data1", Lineage: []string{"root"}},
		{ID: "B", Split: "dev", Content: "data1", Lineage: []string{"root"}}, // duplicate content across splits
		{ID: "C", Split: "train", Content: "data2", Lineage: []string{"root"}},
	}
	res := KILDA07_AuditCorpus(items)
	if expected, got := "DUPLICATE", res["A"]; expected != got {
		t.Errorf("item A expected %s got %s", expected, got)
	}
	if expected, got := "DUPLICATE", res["B"]; expected != got {
		t.Errorf("item B expected %s got %s", expected, got)
	}
	if expected, got := "OK", res["C"]; expected != got {
		t.Errorf("item C expected %s got %s", expected, got)
	}
}

func TestKILDA07_AuditUnknownLineage(t *testing.T) {
	items := []KILDA07_CorpusItem{
		{ID: "X", Split: "train", Content: "data3", Lineage: nil}, // unknown lineage
	}
	res := KILDA07_AuditCorpus(items)
	if expected, got := "UNKNOWN", res["X"]; expected != got {
		t.Errorf("item X expected %s got %s", expected, got)
	}
}

func TestKILDA07_AuditValidCase(t *testing.T) {
	items := []KILDA07_CorpusItem{
		{ID: "Y", Split: "holdout", Content: "unique", Lineage: []string{"root"}},
	}
	res := KILDA07_AuditCorpus(items)
	if expected, got := "OK", res["Y"]; expected != got {
		t.Errorf("item Y expected %s got %s", expected, got)
	}
}
