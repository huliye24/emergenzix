package strategy

import (
	"testing"
)

func KILNE06qualityComparer(a, b float64) int {
	if a > b {
		return -1
	}
	if a < b {
		return 1
	}
	return 0
}

func TestKILNE06MapElitesBasic(t *testing.T) {
	// configuration
	horizons := []int{0, 10}
	turnovers := []int{0, 5}
	regimes := []string{"long", "short"}
	arch := KILNE06NewMapElites(horizons, turnovers, regimes, KILNE06qualityComparer)

	// initial snapshot empty
	if arch.Len() != 0 {
		t.Fatalf("expected empty archive, got %d", arch.Len())
	}

	c1 := KILNE06Candidate{ID: "c1", KILNE06Descriptor: KILNE06Descriptor{Horizon: 0, Turnover: 0, Regime: "long"}, Quality: 10}
	res, err := arch.Add(c1)
	if err != nil || res.Status != KILNE06StatusAdded {
		t.Fatalf("add failed: %v, status %s", err, res.Status)
	}
	if arch.Len() != 1 {
		t.Fatalf("expected 1 cell, got %d", arch.Len())
	}

	c2 := KILNE06Candidate{ID: "c2", KILNE06Descriptor: KILNE06Descriptor{Horizon: 0, Turnover: 0, Regime: "long"}, Quality: 12}
	res, err = arch.Add(c2)
	if err != nil || res.Status != KILNE06StatusReplaced {
		t.Fatalf("expected replace, got err %v status %s", err, res.Status)
	}
	if arch.Len() != 1 {
		t.Fatalf("expected 1 cell after replace, got %d", arch.Len())
	}
	if cand, ok := arch.Get(c2.KILNE06Descriptor); !ok || cand.ID != "c2" {
		t.Fatalf("expected current candidate c2, got %v", cand)
	}

	c3 := KILNE06Candidate{ID: "c3", KILNE06Descriptor: KILNE06Descriptor{Horizon: 0, Turnover: 0, Regime: "long"}, Quality: 8}
	res, err = arch.Add(c3)
	if err != nil || res.Status != KILNE06StatusRejected {
		t.Fatalf("expected reject, got err %v status %s", err, res.Status)
	}

	// same quality tie, larger ID replaces
	c4 := KILNE06Candidate{ID: "c4", KILNE06Descriptor: KILNE06Descriptor{Horizon: 0, Turnover: 0, Regime: "long"}, Quality: 12}
	res, err = arch.Add(c4)
	if err != nil || res.Status != KILNE06StatusReplaced {
		t.Fatalf("expected replace on tie, got err %v status %s", err, res.Status)
	}
	if cand, ok := arch.Get(c4.KILNE06Descriptor); !ok || cand.ID != "c4" {
		t.Fatalf("expected current candidate c4, got %v", cand)
	}

	// unknown descriptor
	c5 := KILNE06Candidate{ID: "c5", KILNE06Descriptor: KILNE06Descriptor{Horizon: 42, Turnover: 0, Regime: "long"}, Quality: 5}
	res, err = arch.Add(c5)
	if err == nil || res.Status != KILNE06StatusUnknown {
		t.Fatalf("expected unknown error, got err %v status %s", err, res.Status)
	}

	// snapshot ordering
	snap := arch.Snapshot()
	if len(snap) != 1 || snap[0].ID != "c4" {
		t.Fatalf("snapshot mismatch, got %v", snap)
	}
}
