package historical

import (
	"fmt"
	"testing"
)

func histBundleFixture() HistBundle {
	h := fmt.Sprintf("%064x", 1)
	b := HistBundle{"v1", "amd64", h, h, h, h, 1, nil}
	for i, k := range []string{"binary", "data", "config", "state", "pending", "evidence"} {
		b.Chunks = append(b.Chunks, HistChunk{k, fmt.Sprintf("%064x", i+1), 1, true})
	}
	return b
}
func TestHistBundleInventory(t *testing.T) {
	b := histBundleFixture()
	if b.Validate() != nil {
		t.Fatal()
	}
	b.Chunks[1].Kind = "secret"
	if b.Validate() == nil {
		t.Fatal()
	}
	b.Chunks = nil
	if b.Validate() == nil {
		t.Fatal()
	}
}
