package strategy

import "testing"

func TestKRAC089ProtectivePriceFreeze(t *testing.T) {
	p := KRAC089ProtectivePrice{}
	p.Update(10.5)
	if got, want := p.Get(), 10.5; got != want {
		t.Fatalf("expected level %v, got %v", want, got)
	}
	p.Freeze()
	p.Update(20.0)
	if got, want := p.Get(), 10.5; got != want {
		t.Fatalf("after freeze, level should stay %v, got %v", want, got)
	}
	p.Unfreeze()
	p.Update(20.0)
	if got, want := p.Get(), 20.0; got != want {
		t.Fatalf("after unfreeze, level should update to %v, got %v", want, got)
	}
}
