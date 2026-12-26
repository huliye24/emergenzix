package strategy

import "testing"

func TestChainMemory(t *testing.T) {
	mem := NewChainMemory()
	mem.Add("2023-01-01", 100.0, 5.5, 5.7)
	mem.Add("2023-01-01", 105.0, 4.5, 4.7)
	mem.Add("2023-01-02", 100.0, 5.6, 5.8)

	if p, ok := mem.Price("2023-01-01", 100.0); !ok || p.Bid != 5.5 || p.Ask != 5.7 {
		t.Errorf("expected 5.5/5.7 for 2023-01-01 100.0, got %v/%v, found=%v", p.Bid, p.Ask, ok)
	}

	if _, ok := mem.Price("2023-01-01", 110.0); ok {
		t.Error("unexpected price found for 2023-01-01 110.0")
	}

	if p, ok := mem.Price("2023-01-02", 100.0); !ok || p.Bid != 5.6 {
		t.Errorf("expected bid 5.6 for 2023-01-02 100.0, got %v, found=%v", p.Bid, ok)
	}
}
