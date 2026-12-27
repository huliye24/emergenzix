package historical

// KILDNEDN03NutritionResult holds summary of nutrition deficit analysis.
// The naming convention follows the required KILDNEDN03 prefix.
type KILDNEDN03NutritionResult struct {
	// Deficit represents number of distinct sample values below the threshold.
	Deficit int
	// Saturation represents number of distinct sample values meeting or exceeding the threshold.
	Saturation int
	// Delta is a simple metric: saturation minus deficit.
	Delta int
	// DistinctCount counts unique values in the sample set.
	DistinctCount int
}

// KILDNEDN03CalcNutritionDeficit performs a very light‑weight
// analysis of the provided data set against a single fixed threshold.
// It returns a KILDNEDN03NutritionResult describing the deficit/saturation
// picture and the distinct sample count.
//
// The algorithm is intentionally deterministic and independent of
// external resources, so it is safe to unit‑test.
func KILDNEDN03CalcNutritionDeficit(samples []int, threshold int) KILDNEDN03NutritionResult {
	distinct := make(map[int]struct{})
	for _, v := range samples {
		distinct[v] = struct{}{}
	}

	deficit := 0
	sat := 0
	for v := range distinct {
		if v < threshold {
			deficit++
		} else {
			sat++
		}
	}

	return KILDNEDN03NutritionResult{
		Deficit:       deficit,
		Saturation:    sat,
		Delta:         sat - deficit,
		DistinctCount: len(distinct),
	}
}
