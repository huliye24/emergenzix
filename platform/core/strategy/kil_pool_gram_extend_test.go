package strategy

import "testing"

func TestKILAP02GramMatrixExtendBasics(t *testing.T) {
	// initial 2x2 matrix
	oldC := [][]float64{{1, 0.5}, {0.5, 1}}
	oldR := []float64{1, 1}
	oldQ := 2.0
	g, err := KILAP02NewGramMatrix(oldC, oldR, oldQ)
	if err != nil {
		t.Fatalf("failed to create GramMatrix: %v", err)
	}

	col := []float64{0.2, 0.3}
	diag := 1.0
	newRVal := 1.5
	newQVal := 3.0
	newG, err := g.AppendFactor(col, diag, newRVal, newQVal)
	if err != nil {
		t.Fatalf("failed to append factor: %v", err)
	}

	// Dimensions
	if sz := len(newG.C); sz != 3 {
		t.Fatalf("expected 3 columns, got %d", sz)
	}
	for i, row := range newG.C {
		if len(row) != 3 {
			t.Fatalf("row %d expected 3 elements, got %d", i, len(row))
		}
	}

	// Symmetry check
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if newG.C[i][j] != newG.C[j][i] {
				t.Fatalf("matrix not symmetric at [%d][%d] vs [%d][%d]", i, j, j, i)
			}
		}
	}

	// Diagonal entries
	if newG.C[2][2] != diag {
		t.Fatalf("expected diagonal %f, got %f", diag, newG.C[2][2])
	}

	// Off‑diagonal check
	if newG.C[0][2] != 0.2 || newG.C[1][2] != 0.3 {
		t.Fatalf("off-diagonals not set correctly: got %v, expected %v", newG.C[0][2:3], []float64{0.2, 0.3})
	}

	// R vector
	if len(newG.R) != 3 || newG.R[2] != newRVal {
		t.Fatalf("expected R length 3 with last element %f, got %v", newRVal, newG.R)
	}

	// Q value
	if newG.Q != newQVal {
		t.Fatalf("expected Q %f, got %f", newQVal, newG.Q)
	}

	// Verify old matrix remains unchanged
	if len(g.C) != 2 {
		t.Fatalf("original matrix modified after append, length %d", len(g.C))
	}
}

func TestKILAP02GramMatrixAppendError(t *testing.T) {
	c := [][]float64{{1}}
	r := []float64{1}
	g, _ := KILAP02NewGramMatrix(c, r, 1)
	_, err := g.AppendFactor([]float64{1, 2}, 1, 1, 1)
	if err == nil {
		t.Fatalf("expected error due to mismatched column length")
	}
}
