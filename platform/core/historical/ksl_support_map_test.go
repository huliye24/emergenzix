package historical

import (
	"fmt"
	"testing"
)

func TestKSLSupportMapCoverage(t *testing.T) {
	m := NewKSLSupportMap()
	// 70 groups with shared support
	for i := 0; i < 70; i++ {
		g := fmt.Sprintf("shared-%d", i)
		m.AddGroup(g, 1, 1, 1)
	}
	// 20 groups only history
	for i := 0; i < 20; i++ {
		g := fmt.Sprintf("onlyhist-%d", i)
		m.AddGroup(g, 0, 1, 1)
	}
	// 10 groups unknown
	for i := 0; i < 10; i++ {
		g := fmt.Sprintf("unknown-%d", i)
		m.AddGroup(g, 0, 0, 0)
	}

	bd := m.Coverage()
	if bd.Shared != 70 {
		t.Fatalf("expected 70 shared, got %d", bd.Shared)
	}
	if bd.OnlyHist != 20 {
		t.Fatalf("expected 20 only history, got %d", bd.OnlyHist)
	}
	if bd.Unknown != 10 {
		t.Fatalf("expected 10 unknown, got %d", bd.Unknown)
	}
	if int(bd.CoveragePct) != 70 {
		t.Fatalf("expected coverage 70%%, got %.1f%%", bd.CoveragePct)
	}
}

func TestCoverageWithZeroHistoricalOps(t *testing.T) {
	m := NewKSLSupportMap()
	m.AddGroup("empty", 1, 1, 0)
	bd := m.Coverage()
	if bd.NumHistOps != 0 {
		t.Fatalf("expected 0 historical ops, got %d", bd.NumHistOps)
	}
	if bd.CoveragePct != 0 {
		t.Fatalf("expected coverage 0%%, got %.1f%%", bd.CoveragePct)
	}
}
