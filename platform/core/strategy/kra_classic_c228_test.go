package strategy

import "testing"

func TestKRAClassicC228Stubs(t *testing.T) {
	k := &KRAClassicC228{}
	if k == nil {
		t.Fatalf("new KRAClassicC228 instance is nil")
	}
	if err := k.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
}
