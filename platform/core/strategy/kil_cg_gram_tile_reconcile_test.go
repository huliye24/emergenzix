package strategy

import "testing"

func TestKILCG08ReconcileSuccess(t *testing.T) {
	tiles := []KILCG08Tile{
		{Plan: 1, Row: 0, Col: 0, Value: 1.0},
		{Plan: 1, Row: 1, Col: 1, Value: 1.0},
		{Plan: 1, Row: 0, Col: 1, Value: 0.5},
		// duplicate idempotent
		{Plan: 1, Row: 1, Col: 0, Value: 0.5},
	}
	mat, err := KILCG08ReconcileTiles(tiles)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mat.Size != 2 {
		t.Fatalf("expected size 2, got %d", mat.Size)
	}
	if mat.Data[0][1] != 0.5 || mat.Data[1][0] != 0.5 {
		t.Fatalf("symmetry not preserved: %v", mat.Data)
	}
}

func TestKILCG08DuplicateConflict(t *testing.T) {
	tiles := []KILCG08Tile{
		{Plan: 1, Row: 0, Col: 0, Value: 1.0},
		{Plan: 1, Row: 0, Col: 1, Value: 0.5},
		{Plan: 1, Row: 1, Col: 0, Value: 0.7}, // conflict
	}
	if _, err := KILCG08ReconcileTiles(tiles); err == nil {
		t.Fatalf("expected error for duplicate conflict")
	}
}

func TestKILCG08MissingTile(t *testing.T) {
	tiles := []KILCG08Tile{
		{Plan: 1, Row: 0, Col: 0, Value: 1.0},
		{Plan: 1, Row: 1, Col: 1, Value: 1.0},
		{Plan: 1, Row: 0, Col: 1, Value: 0.5},
		// missing (1,0)
	}
	if _, err := KILCG08ReconcileTiles(tiles); err == nil {
		t.Fatalf("expected error for missing tile")
	}
}

func TestKILCG08SymmetryMismatch(t *testing.T) {
	tiles := []KILCG08Tile{
		{Plan: 1, Row: 0, Col: 0, Value: 1.0},
		{Plan: 1, Row: 1, Col: 1, Value: 1.0},
		{Plan: 1, Row: 0, Col: 1, Value: 0.5},
		{Plan: 1, Row: 1, Col: 0, Value: 0.8}, // mismatch
	}
	if _, err := KILCG08ReconcileTiles(tiles); err == nil {
		t.Fatalf("expected error for symmetry mismatch")
	}
}

func TestKILCG08DiagonalInvalid(t *testing.T) {
	tiles := []KILCG08Tile{
		{Plan: 1, Row: 0, Col: 0, Value: 0.9},
		{Plan: 1, Row: 1, Col: 1, Value: 1.0},
		{Plan: 1, Row: 0, Col: 1, Value: 0.5},
		{Plan: 1, Row: 1, Col: 0, Value: 0.5},
	}
	if _, err := KILCG08ReconcileTiles(tiles); err == nil {
		t.Fatalf("expected error for diagonal invalid")
	}
}

func TestKILCG08DeterministicDigest(t *testing.T) {
	tiles1 := []KILCG08Tile{
		{Plan: 1, Row: 0, Col: 0, Value: 1.0},
		{Plan: 1, Row: 1, Col: 1, Value: 1.0},
		{Plan: 1, Row: 0, Col: 1, Value: 0.5},
		{Plan: 1, Row: 1, Col: 0, Value: 0.5},
	}
	tiles2 := []KILCG08Tile{
		{Plan: 1, Row: 0, Col: 1, Value: 0.5},
		{Plan: 1, Row: 1, Col: 0, Value: 0.5},
		{Plan: 1, Row: 0, Col: 0, Value: 1.0},
		{Plan: 1, Row: 1, Col: 1, Value: 1.0},
	}
	m1, err := KILCG08ReconcileTiles(tiles1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	m2, err := KILCG08ReconcileTiles(tiles2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m1.Digest != m2.Digest {
		t.Fatalf("digests differ: %s vs %s", m1.Digest, m2.Digest)
	}
}
