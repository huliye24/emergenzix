package strategy

import "testing"

func TestKRAC141Execute(t *testing.T) {
	s := KRAC141NewKRAC141("T900.454")
	res := s.Execute("BTC")
	expected := "KRAC141 T900.454 executed on BTC"
	if res != expected {
		t.Fatalf("expected %q, got %q", expected, res)
	}
}
