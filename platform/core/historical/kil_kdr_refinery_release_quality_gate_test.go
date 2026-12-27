package historical

import "testing"

func TestKILKDRKD04ValidateReleaseRegressionLabel(t *testing.T) {
	cand := &KILKDRKD04ReleaseCandidate{Data: []string{"a", "b"}, Label: "new"}
	frozen := &KILKDRKD04FrozenVersion{Data: []string{"x", "y"}, Label: "old"}
	receipt := &KILKDRKD04DNEReceipt{Info: "valid"}
	res := KILKDRKD04ValidateRelease(cand, frozen, receipt)
	if res.Status != KILKDRKD04StatusRegression {
		t.Fatalf("expected REGRESSION, got %s", res.Status)
	}
}

func TestKILKDRKD04ValidateReleaseCompatible(t *testing.T) {
	cand := &KILKDRKD04ReleaseCandidate{Data: []string{"a", "b"}, Label: "same"}
	frozen := &KILKDRKD04FrozenVersion{Data: []string{"x", "y"}, Label: "same"}
	receipt := &KILKDRKD04DNEReceipt{Info: "ok"}
	res := KILKDRKD04ValidateRelease(cand, frozen, receipt)
	if res.Status != KILKDRKD04StatusCompatible {
		t.Fatalf("expected COMPATIBLE, got %s", res.Status)
	}
}

func TestKILKDRKD04ValidateReleaseImprove(t *testing.T) {
	cand := &KILKDRKD04ReleaseCandidate{Data: []string{"a", "b", "c"}, Label: "same"}
	frozen := &KILKDRKD04FrozenVersion{Data: []string{"x", "y"}, Label: "same"}
	receipt := &KILKDRKD04DNEReceipt{Info: "ok"}
	res := KILKDRKD04ValidateRelease(cand, frozen, receipt)
	if res.Status != KILKDRKD04StatusImprove {
		t.Fatalf("expected IMPROVE, got %s", res.Status)
	}
}

func TestKILKDRKD04ValidateReleaseNilCandidate(t *testing.T) {
	var cand *KILKDRKD04ReleaseCandidate
	frozen := &KILKDRKD04FrozenVersion{Data: []string{"x"}, Label: "same"}
	receipt := &KILKDRKD04DNEReceipt{Info: "ok"}
	res := KILKDRKD04ValidateRelease(cand, frozen, receipt)
	if res.Status != KILKDRKD04StatusInvalid {
		t.Fatalf("expected INVALID, got %s", res.Status)
	}
}

func TestKILKDRKD04ValidateReleaseNilReceipt(t *testing.T) {
	cand := &KILKDRKD04ReleaseCandidate{Data: []string{"a"}, Label: "same"}
	frozen := &KILKDRKD04FrozenVersion{Data: []string{"x"}, Label: "same"}
	var receipt *KILKDRKD04DNEReceipt
	res := KILKDRKD04ValidateRelease(cand, frozen, receipt)
	if res.Status != KILKDRKD04StatusInvalid {
		t.Fatalf("expected INVALID, got %s", res.Status)
	}
}
