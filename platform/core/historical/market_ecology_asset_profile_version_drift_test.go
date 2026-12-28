package historical

import "testing"

func TestME13CompareProfiles_NoChange(t *testing.T) {
	ref := map[string]float64{"dim1": 10, "dim2": 20}
	cur := map[string]float64{"dim1": 10, "dim2": 20}
	scale := map[string]float64{"dim1": 2, "dim2": 5}
	threshold := 0.1
	minSample := 1
	sampleCount := 10

	res, err := ME13CompareProfiles(ref, cur, scale, threshold, minSample, sampleCount)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, r := range res {
		if r.Significant {
			t.Errorf("expected non-significant change, got %v", r)
		}
	}
}

func TestME13CompareProfiles_SingleChange(t *testing.T) {
	ref := map[string]float64{"dim1": 10}
	cur := map[string]float64{"dim1": 20}
	scale := map[string]float64{"dim1": 5}
	threshold := 0.1
	minSample := 1
	sampleCount := 10

	res, err := ME13CompareProfiles(ref, cur, scale, threshold, minSample, sampleCount)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r := res["dim1"]
	if !r.Significant {
		t.Errorf("expected significant change, got %+v", r)
	}
	if r.Direction != 1 {
		t.Errorf("expected increase, got dir %d", r.Direction)
	}
}

func TestME13CompareProfiles_MultiChanges(t *testing.T) {
	ref := map[string]float64{"dim1": 10, "dim2": 5, "dim3": 8}
	cur := map[string]float64{"dim1": 12, "dim2": 3, "dim3": 8}
	scale := map[string]float64{"dim1": 2, "dim2": 1, "dim3": 4}
	threshold := 0.2
	minSample := 1
	sampleCount := 10

	res, err := ME13CompareProfiles(ref, cur, scale, threshold, minSample, sampleCount)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res["dim1"].Significant || res["dim1"].Direction != 1 {
		t.Errorf("dim1 expected positive change")
	}
	if !res["dim2"].Significant || res["dim2"].Direction != -1 {
		t.Errorf("dim2 expected negative change")
	}
	if res["dim3"].Significant || res["dim3"].Direction != 0 {
		t.Errorf("dim3 expected no change")
	}
}

func TestME13CompareProfiles_ZeroScale(t *testing.T) {
	ref := map[string]float64{"dim1": 5}
	cur := map[string]float64{"dim1": 10}
	scale := map[string]float64{"dim1": 0}
	threshold := 0.1
	minSample := 1
	sampleCount := 10

	res, _ := ME13CompareProfiles(ref, cur, scale, threshold, minSample, sampleCount)
	r := res["dim1"]
	if r.Comparable {
		t.Errorf("expected incomparable due to zero scale")
	}
	if !r.Unknown {
		t.Errorf("expected Unknown flag for zero scale")
	}
}

func TestME13CompareProfiles_MissingDimension(t *testing.T) {
	ref := map[string]float64{"dim1": 5, "dim2": 3}
	cur := map[string]float64{"dim1": 5}
	scale := map[string]float64{"dim1": 1, "dim2": 1}
	threshold := 0.1
	minSample := 1
	sampleCount := 10

	res, _ := ME13CompareProfiles(ref, cur, scale, threshold, minSample, sampleCount)
	r := res["dim2"]
	if !r.Missing {
		t.Errorf("expected missing flag for dim2")
	}
}

func TestME13CompareProfiles_InsufficientSample(t *testing.T) {
	ref := map[string]float64{"dim1": 5}
	cur := map[string]float64{"dim1": 5}
	scale := map[string]float64{"dim1": 1}
	threshold := 0.1
	minSample := 5
	sampleCount := 3

	_, err := ME13CompareProfiles(ref, cur, scale, threshold, minSample, sampleCount)
	if err == nil {
		t.Fatalf("expected error for insufficient sample")
	}
}
