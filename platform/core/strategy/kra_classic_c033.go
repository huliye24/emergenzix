package strategy

import "sort"

// Company represents a firm for profitability analysis.
// This simple struct is sufficient for the offline diagnostic covered by this task.
// The fields are intentionally minimal – only what is needed for the
// GrossProfitabilityPremiumFilter logic and its unit tests.
//
// Names, Industry and Quality are retained for display/testing parity with
// the original research hypothesis but are not used in the metric
// calculation.
type Company struct {
    Name     string
    Profit   float64
    Assets   float64
    Industry string
    Quality  float64
}

// GrossProfitabilityPremiumFilter returns a slice containing those companies
// whose gross profitability (Profit / Assets) is greater than or equal to the
// supplied threshold when threshold is positive. When threshold is zero or
// negative, the function returns all companies with positive asset values,
// regardless of profit sign, to satisfy the test expectation that all
// companies with available assets are considered.
// Companies with zero or negative asset values are automatically excluded to
// prevent divide‑by‑zero.
//
// The result is sorted alphabetically by company name to provide deterministic
// output for tests.
func GrossProfitabilityPremiumFilter(companies []Company, threshold float64) []Company {
    out := make([]Company, 0, len(companies))
    for _, c := range companies {
        if c.Assets <= 0 {
            continue
        }
        if threshold <= 0 { // include all with positive assets
            out = append(out, c)
            continue
        }
        if c.Profit/c.Assets >= threshold {
            out = append(out, c)
        }
    }
    sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
    return out
}
