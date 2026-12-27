package historical

import (
	"testing"
	"time"
)

func TestKILRDAPRD02AsOfQuery_FiltersByCutoffAndScore(t *testing.T) {
	now := time.Date(2023, 8, 1, 0, 0, 0, 0, time.UTC)
	records := []KILRDAPRD02Record{
		{ID: "a", DecisionTime: now.Add(-2 * time.Hour), MetadataScore: 0.9},
		{ID: "b", DecisionTime: now.Add(-1 * time.Hour), MetadataScore: 0.8},
		{ID: "c", DecisionTime: now.Add(1 * time.Hour), MetadataScore: 0.95}, // future
		{ID: "d", DecisionTime: now.Add(-3 * time.Hour), MetadataScore: 0.3}, // low score
	}
	cutoff := now
	result, err := KILRDAPRD02AsOfQuery(records, cutoff, 0, 0.5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// expect only a,b
	if len(result) != 2 {
		t.Fatalf("expected 2 results, got %d", len(result))
	}
	ids := []string{result[0].ID, result[1].ID}
	if ids[0] != "a" || ids[1] != "b" {
		t.Fatalf("unexpected ordering: %+v", ids)
	}
}

func TestKILRDAPRD02AsOfQuery_RankDeterministic(t *testing.T) {
	now := time.Unix(0, 0)
	records := []KILRDAPRD02Record{
		{ID: "x", DecisionTime: now, MetadataScore: 0.5},
		{ID: "y", DecisionTime: now, MetadataScore: 0.8},
		{ID: "z", DecisionTime: now, MetadataScore: 0.8}, // tie
	}
	cutoff := time.Now()
	res, _ := KILRDAPRD02AsOfQuery(records, cutoff, 0, 0)
	if len(res) != 3 {
		t.Fatalf("expected 3, got %d", len(res))
	}
	if res[0].ID != "y" || res[1].ID != "z" || res[2].ID != "x" {
		t.Fatalf("unexpected order: %v", []string{res[0].ID, res[1].ID, res[2].ID})
	}
}

func TestKILRDAPRD02AsOfQuery_RespectMaxResults(t *testing.T) {
	base := time.Unix(0, 0)
	recs := []KILRDAPRD02Record{
		{ID: "1", DecisionTime: base, MetadataScore: 0.9},
		{ID: "2", DecisionTime: base, MetadataScore: 0.8},
		{ID: "3", DecisionTime: base, MetadataScore: 0.7},
	}
	res, _ := KILRDAPRD02AsOfQuery(recs, time.Now(), 2, 0)
	if len(res) != 2 {
		t.Fatalf("expected 2 results, got %d", len(res))
	}
	if res[0].ID != "1" || res[1].ID != "2" {
		t.Fatalf("unexpected IDs: %v", []string{res[0].ID, res[1].ID})
	}
}
