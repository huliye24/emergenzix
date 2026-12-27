package historical

import "testing"

func TestKILKDRKD01SequentialStages(t *testing.T) {
	raw, err := NewKILKDRKD01Contract(nil, KILKDRKD01StageRaw)
	if err != nil {
		t.Fatalf("unexpected error creating raw: %v", err)
	}
	if raw.KILKDRKD01Stage != KILKDRKD01StageRaw {
		t.Errorf("expected KILKDRKD01StageRaw, got %v", raw.KILKDRKD01Stage)
	}

	validated, err := NewKILKDRKD01Contract(raw, KILKDRKD01StageValidated)
	if err != nil {
		t.Fatalf("unexpected error creating validated: %v", err)
	}
	if validated.ParentID != raw.ID {
		t.Errorf("parent ID mismatch")
	}

	cleaned, err := NewKILKDRKD01Contract(validated, KILKDRKD01StageCleaned)
	if err != nil {
		t.Fatalf("cleaned error: %v", err)
	}

	labeled, err := NewKILKDRKD01Contract(cleaned, KILKDRKD01StageLabeled)
	if err != nil {
		t.Fatalf("labeled error: %v", err)
	}

	quality, err := NewKILKDRKD01Contract(labeled, KILKDRKD01StageQuality)
	if err != nil {
		t.Fatalf("quality error: %v", err)
	}

	sealed, err := NewKILKDRKD01Contract(quality, KILKDRKD01StageSealed)
	if err != nil {
		t.Fatalf("sealed error: %v", err)
	}

	if sealed.KILKDRKD01Stage != KILKDRKD01StageSealed {
		t.Errorf("expected sealed stage")
	}
	if sealed.ParentID != quality.ID {
		t.Errorf("sealed parent mismatch")
	}
}

func TestKILKDRKD01InvalidStageTransition(t *testing.T) {
	raw, _ := NewKILKDRKD01Contract(nil, KILKDRKD01StageRaw)
	validated, _ := NewKILKDRKD01Contract(raw, KILKDRKD01StageValidated)

	if _, err := NewKILKDRKD01Contract(validated, KILKDRKD01StageSealed); err == nil {
		t.Fatalf("expected error for invalid transition, got nil")
	}
}

func TestKILKDRKD01DuplicateReceipt(t *testing.T) {
	raw1, _ := NewKILKDRKD01Contract(nil, KILKDRKD01StageRaw)
	raw2, _ := NewKILKDRKD01Contract(nil, KILKDRKD01StageRaw)
	if raw1.ID != raw2.ID {
		t.Errorf("duplicate raw IDs differ")
	}

	val1, _ := NewKILKDRKD01Contract(raw1, KILKDRKD01StageValidated)
	val2, _ := NewKILKDRKD01Contract(raw2, KILKDRKD01StageValidated)
	if val1.ID != val2.ID {
		t.Errorf("duplicate validated IDs differ")
	}
}

func TestKILKDRKD01MissingParent(t *testing.T) {
	if _, err := NewKILKDRKD01Contract(nil, KILKDRKD01StageValidated); err == nil {
		t.Fatalf("expected error for missing parent, got nil")
	}
}

func TestKILKDRKD01Quarantine(t *testing.T) {
	raw, _ := NewKILKDRKD01Contract(nil, KILKDRKD01StageRaw)
	qc := KILKDRKD01Quarantine(raw)
	if !qc.Quarantined {
		t.Errorf("expected quarantined flag")
	}
	if qc.ID != raw.ID {
		t.Errorf("quarantined ID changed")
	}
}

func TestKILKDRKD01LateCorrection(t *testing.T) {
	raw, _ := NewKILKDRKD01Contract(nil, KILKDRKD01StageRaw)
	if _, err := NewKILKDRKD01Contract(raw, KILKDRKD01StageLabeled); err == nil {
		t.Fatalf("expected error for late correction, got nil")
	}
}
