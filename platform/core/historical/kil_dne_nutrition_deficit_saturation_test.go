package historical

import "testing"

func TestKILDNEDN03CalcNutritionDeficit_Distinct(t *testing.T) {
	samples := []int{1, 2, 3, 5, 6}
	threshold := 4
	res := KILDNEDN03CalcNutritionDeficit(samples, threshold)

	if res.DistinctCount != 5 {
		t.Fatalf("expected distinct count 5, got %d", res.DistinctCount)
	}
	if res.Deficit != 3 {
		t.Fatalf("expected deficit 3, got %d", res.Deficit)
	}
	if res.Saturation != 2 {
		t.Fatalf("expected saturation 2, got %d", res.Saturation)
	}
	if res.Delta != -1 {
		t.Fatalf("expected delta -1, got %d", res.Delta)
	}
}

func TestKILDNEDN03CalcNutritionDeficit_Duplicate(t *testing.T) {
	samples := []int{1, 1, 2, 5, 5}
	threshold := 3
	res := KILDNEDN03CalcNutritionDeficit(samples, threshold)

	if res.DistinctCount != 3 {
		t.Fatalf("expected distinct count 3, got %d", res.DistinctCount)
	}
	if res.Deficit != 2 {
		t.Fatalf("expected deficit 2, got %d", res.Deficit)
	}
	if res.Saturation != 1 {
		t.Fatalf("expected saturation 1, got %d", res.Saturation)
	}
	if res.Delta != -1 {
		t.Fatalf("expected delta -1, got %d", res.Delta)
	}
}

func TestKILDNEDN03CalcNutritionDeficit_Empty(t *testing.T) {
	var samples []int
	threshold := 10
	res := KILDNEDN03CalcNutritionDeficit(samples, threshold)

	if res.DistinctCount != 0 || res.Deficit != 0 || res.Saturation != 0 || res.Delta != 0 {
		t.Fatalf("expected all zeroes for empty input, got %+v", res)
	}
}
