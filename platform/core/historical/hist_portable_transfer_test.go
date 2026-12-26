package historical

import "testing"

func histChunks() map[string]HistChunk {
	out := map[string]HistChunk{}
	for _, c := range histBundleFixture().Chunks {
		out[c.Hash] = c
	}
	return out
}
func TestHistTransfer(t *testing.T) {
	b := histBundleFixture()
	s := histChunks()
	if v, e := HistTransferPlan(b, s); e != nil || len(v) != 0 {
		t.Fatal()
	}
	delete(s, b.Code)
	if v, e := HistTransferPlan(b, s); e != nil || len(v) != 1 {
		t.Fatal()
	}
	b.Chunks[1].Sealed = false
	if _, e := HistTransferPlan(b, s); e == nil {
		t.Fatal()
	}
}
