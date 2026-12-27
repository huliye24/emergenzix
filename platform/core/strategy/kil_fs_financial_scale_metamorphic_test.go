package strategy

import "testing"

func TestKILFS05Invariant(t *testing.T) {
	tol := 1e-9

	// 1. Ratio invariant should pass
	spec := KILFS05TransformSpec{Name: "USD to JPY", Factor: 1.10}
	ok, err := KILFS05CheckInvariant(spec, 100, 110, tol)
	if err != nil || !ok {
		t.Fatalf("expected invariant true, got ok=%v err=%v", ok, err)
	}

	// 2. Non‑invariant should fail
	spec = KILFS05TransformSpec{Name: "BadRatio", Factor: 1.10}
	ok, err = KILFS05CheckInvariant(spec, 100, 120, tol)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Fatalf("expected invariant false, got true")
	}

	// 3. Zero "before" value should produce KILFS05ErrZeroBefore
	spec = KILFS05TransformSpec{Name: "ZeroBefore", Factor: 1.10}
	_, err = KILFS05CheckInvariant(spec, 0, 100, tol)
	if err != KILFS05ErrZeroBefore {
		t.Fatalf("expected KILFS05ErrZeroBefore, got %v", err)
	}

	// 4. Undefined factor should produce KILFS05ErrUndefinedFactor
	spec = KILFS05TransformSpec{Name: "UndefinedFactor", Factor: 0}
	_, err = KILFS05CheckInvariant(spec, 100, 110, tol)
	if err != KILFS05ErrUndefinedFactor {
		t.Fatalf("expected KILFS05ErrUndefinedFactor, got %v", err)
	}
}
