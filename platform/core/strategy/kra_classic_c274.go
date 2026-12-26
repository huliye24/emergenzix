package strategy

// DetectHighVolumeNoPriceChange inspects consecutive price and volume slices to
// determine whether a high‑volume, low‑price‑movement event has occurred.
//
// Parameters:
//   prices          - slice of price observations in chronological order.
//   volumes         - slice of corresponding volume measurements.
//   volThreshold    - minimum cumulative volume required to be considered
//                     a "high‑volume" event.
//   priceTolerance  - allowed price range (max - min) for the event. A value
//                     of 0 means the price must not change at all.
//
// The function returns true when the total volume is greater than or equal
// to volThreshold **and** the price range is within the specified tolerance.
// It performs basic validation of the input slices and rejects negative
// volumes as invalid.
func DetectHighVolumeNoPriceChange(prices []float64, volumes []int64, volThreshold int64, priceTolerance float64) bool {
	// Ensure the slices are non‑empty and match in length.
	if len(prices) == 0 || len(volumes) == 0 {
		return false
	}
	if len(prices) != len(volumes) {
		return false
	}
	// Negative tolerance is invalid.
	if priceTolerance < 0 {
		return false
	}

	// Compute min/max price and cumulative volume.
	var minPrice, maxPrice float64
	var total int64
	for i, p := range prices {
		if i == 0 || p < minPrice {
			minPrice = p
		}
		if i == 0 || p > maxPrice {
			maxPrice = p
		}
		v := volumes[i]
		if v < 0 {
			// Negative volume is invalid; reject the event.
			return false
		}
		total += v
	}

	if total < volThreshold {
		return false
	}
	if maxPrice-minPrice > priceTolerance {
		return false
	}
	return true
}
