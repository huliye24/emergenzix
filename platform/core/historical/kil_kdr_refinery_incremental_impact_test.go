package historical

import (
	"reflect"
	"testing"
)

func TestKILKDRKD03Diamond(t *testing.T) {
	g := NewKILKDRKD03Graph()
	// Build graph: D -> (none)
	g.AddNode("D", KILKDRKD03Source, []string{})
	// B depends on D, C depends on D
	g.AddNode("B", KILKDRKD03Rule, []string{"D"})
	g.AddNode("C", KILKDRKD03Rule, []string{"D"})
	// A depends on B and C
	g.AddNode("A", KILKDRKD03Artifact, []string{"B", "C"})

	affected, err := g.ComputeAffected([]string{"D"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{"A", "B", "C", "D"}
	if !reflect.DeepEqual(affected, expected) {
		t.Fatalf("expected %v, got %v", expected, affected)
	}
}

func TestKILKDRKD03RuleOnlyChange(t *testing.T) {
	g := NewKILKDRKD03Graph()
	g.AddNode("S", KILKDRKD03Source, []string{})
	g.AddNode("R", KILKDRKD03Rule, []string{"S"})
	g.AddNode("O", KILKDRKD03Artifact, []string{"R"})
	affected, err := g.ComputeAffected([]string{"R"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{"O", "R"}
	if !reflect.DeepEqual(affected, expected) {
		t.Fatalf("expected %v, got %v", expected, affected)
	}
}

func TestKILKDRKD03RevokedSource(t *testing.T) {
	g := NewKILKDRKD03Graph()
	g.AddNode("S", KILKDRKD03Source, []string{})
	g.AddNode("R", KILKDRKD03Rule, []string{"S"})
	g.AddNode("O", KILKDRKD03Artifact, []string{"R"})
	g.SetValid("S", false) // revoked
	affected, err := g.ComputeAffected(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{"O", "R", "S"}
	if !reflect.DeepEqual(affected, expected) {
		t.Fatalf("expected %v, got %v", expected, affected)
	}
}

func TestKILKDRKD03Cycle(t *testing.T) {
	g := NewKILKDRKD03Graph()
	g.AddNode("A", KILKDRKD03Source, []string{"B"})
	g.AddNode("B", KILKDRKD03Rule, []string{"C"})
	g.AddNode("C", KILKDRKD03Artifact, []string{"A"})
	_, err := g.ComputeAffected([]string{"A"})
	if err == nil {
		t.Fatalf("expected cycle error, got none")
	}
}
