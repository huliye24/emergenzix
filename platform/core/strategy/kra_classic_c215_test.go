package strategy

import "testing"

func TestKRAClassicC215(t *testing.T) {
	k := NewKRAClassicC215(0.01, 1.0)

	// add 20 small wins of 0.10 each; after 20 trades net = 20*(0.10-0.01)=1.80
	for i := 0; i < 20; i++ {
		k.Record(0.10)
	}
	if k.Net() <= 0 {
		t.Fatalf("net profit should be positive, got %f", k.Net())
	}
	if !k.IsCovered() {
		t.Fatalf("expected cumulative profit to cover threshold")
	}

	// state after threshold larger
	l := NewKRAClassicC215(0.01, 5.0)
	for i := 0; i < 10; i++ {
		l.Record(0.10)
	}
	if l.IsCovered() {
		t.Fatalf("expected cumulative profit not to cover large threshold")
	}
}
