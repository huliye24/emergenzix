package historical

import "testing"

func TestME22AnalyzeBasic(t *testing.T) {
	quotes := []ME22Quote{{Spread: 2, Depth: 3}, {Spread: 5, Depth: 2}, {Spread: 1, Depth: 4}, {Spread: 0.5, Depth: 0.5}}
	wideThreshold := 1.0
	thinThreshold := 3.0
	res, err := ME22Analyze(quotes, wideThreshold, thinThreshold)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.WideSpread != 3 {
		t.Errorf("wide spread count got %d, want 3", res.WideSpread)
	}
	if res.ThinDepth != 3 {
		t.Errorf("thin depth count got %d, want 3", res.ThinDepth)
	}
	if res.JointFragile != 2 {
		t.Errorf("joint count got %d, want 2", res.JointFragile)
	}
	if res.DataMissing != 0 {
		t.Errorf("data missing got %d, want 0", res.DataMissing)
	}
	if res.ConsecutiveFragilityEvents != 1 {
		t.Errorf("consecutive events got %d, want 1", res.ConsecutiveFragilityEvents)
	}
	if res.MaxConsecutiveFragilityLength != 2 {
		t.Errorf("max run length got %d, want 2", res.MaxConsecutiveFragilityLength)
	}
	if len(res.RunLengths) != 1 || res.RunLengths[0] != 2 {
		t.Errorf("run lengths got %v, want [2]", res.RunLengths)
	}
	expectedRatio := 2.0 / 4.0
	if res.JointRatio != expectedRatio {
		t.Errorf("joint ratio got %f, want %f", res.JointRatio, expectedRatio)
	}
}

func TestME22AnalyzeBoundaryAndMissing(t *testing.T) {
	quotes := []ME22Quote{
		{Spread: 1.0, Depth: 3.0}, // boundary equal
		{Spread: 0.9, Depth: 3.0}, // just below wide, thin
		{Spread: -1, Depth: 2},    // missing spread
		{Spread: 2, Depth: -1},    // missing depth
	}
	wideThreshold := 1.0
	thinThreshold := 3.0
	res, err := ME22Analyze(quotes, wideThreshold, thinThreshold)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.WideSpread != 2 {
		t.Errorf("wide spread count got %d, want 2", res.WideSpread)
	}
	if res.ThinDepth != 3 {
		t.Errorf("thin depth count got %d, want 3", res.ThinDepth)
	}
	if res.JointFragile != 1 {
		t.Errorf("joint count got %d, want 1", res.JointFragile)
	}
	if res.DataMissing != 2 {
		t.Errorf("data missing got %d, want 2", res.DataMissing)
	}
	if res.ConsecutiveFragilityEvents != 1 {
		t.Errorf("consecutive events got %d, want 1", res.ConsecutiveFragilityEvents)
	}
	if res.MaxConsecutiveFragilityLength != 1 {
		t.Errorf("max run length got %d, want 1", res.MaxConsecutiveFragilityLength)
	}
	if len(res.RunLengths) != 1 || res.RunLengths[0] != 1 {
		t.Errorf("run lengths got %v, want [1]", res.RunLengths)
	}
}

func TestME22AnalyzeThinOnly(t *testing.T) {
	quotes := []ME22Quote{{Spread: 0.5, Depth: 3.0}, {Spread: 0.7, Depth: 2.5}}
	wideThreshold := 1.0
	thinThreshold := 3.0
	res, _ := ME22Analyze(quotes, wideThreshold, thinThreshold)
	if res.ThinDepth != 2 {
		t.Errorf("thin depth got %d, want 2", res.ThinDepth)
	}
	if res.WideSpread != 0 {
		t.Errorf("wide spread got %d, want 0", res.WideSpread)
	}
	if res.JointFragile != 0 {
		t.Errorf("joint got %d, want 0", res.JointFragile)
	}
}

func TestME22AnalyzeWideOnly(t *testing.T) {
	quotes := []ME22Quote{{Spread: 2.0, Depth: 4.0}, {Spread: 3.0, Depth: 5.0}}
	wideThreshold := 1.0
	thinThreshold := 3.0
	res, _ := ME22Analyze(quotes, wideThreshold, thinThreshold)
	if res.WideSpread != 2 {
		t.Errorf("wide spread got %d, want 2", res.WideSpread)
	}
	if res.ThinDepth != 0 {
		t.Errorf("thin depth got %d, want 0", res.ThinDepth)
	}
	if res.JointFragile != 0 {
		t.Errorf("joint got %d, want 0", res.JointFragile)
	}
}

func TestME22AnalyzeEmpty(t *testing.T) {
	res, _ := ME22Analyze(nil, 1.0, 1.0)
	if res.WideSpread != 0 {
		t.Errorf("wide spread should be 0 for empty input")
	}
}
