package strategy

import "testing"

func TestKRAClassicC268Decide(t *testing.T) {
	k := NewKRAClassicC268()

	// Case 1: momentum increases by 1.0, threshold 0.5 => accelerate
	if !k.Decide(1.0, 2.0, 0.5) {
		t.Fatalf("expected accelerate when increase > threshold")
	}

	// Case 2: momentum increases but less than threshold => no accelerate
	if k.Decide(1.0, 1.3, 0.5) {
		t.Fatalf("did not expect accelerate when increase < threshold")
	}

	// Case 3: momentum does not increase => no accelerate
	if k.Decide(1.5, 1.4, 0.1) {
		t.Fatalf("did not expect accelerate when momentum decreases")
	}

	// Case 4: threshold 0, any increase => accelerate
	if !k.Decide(2.0, 2.5, 0.0) {
		t.Fatalf("expected accelerate when threshold is zero and momentum rises")
	}

	// Case 5: identical momentum => no accelerate
	if k.Decide(3.0, 3.0, 0.1) {
		t.Fatalf("did not expect accelerate when momentum unchanged")
	}
}
