package strategy

import "math"

// KILRP01Receipt represents a validated source snapshot used to build a KIL report.
// Only fields needed for the report generation are included.
type KILRP01Receipt struct {
	ID            string // Canonical source receipt ID
	UseCase       string // training, development, oos, paper
	Dataset       string
	Generation    string
	MetricName    string
	MetricUnit    string
	MetricValue   *float64 // optional, may be nil
	IC            *float64 // Information Coefficient, may be nil
	Weight        *float64 // factor weight, may be nil
	CostProtocol  string
	Benchmark     string
	ComputeBudget string
	// Search‑efficiency counters
	Attempts           int
	Valid              int
	Failed             int
	Unknown            int
	DeclaredWorkBudget int
	RuntimeUnits       int
}

// KILRP01FactorRow represents a single factor in the report.
// Fields that are unknown are omitted in JSON due to omitempty.
type KILRP01FactorRow struct {
	ID     string   `json:"id"`
	IC     *float64 `json:"ic,omitempty"`
	Weight *float64 `json:"weight,omitempty"`
}

// KILRP01CombinationSummary contains aggregated metrics over the factor set.
// Unknown fields are omitted.
type KILRP01CombinationSummary struct {
	IndividualICs []*float64 `json:"individual_ics,omitempty"`
	CombinedIC    *float64   `json:"combined_ic,omitempty"`
	AbsoluteGain  *float64   `json:"absolute_gain,omitempty"`
	RelativeGain  *float64   `json:"relative_gain,omitempty"`
}

// KILRP01SearchEfficiency aggregates runtime and workload statistics.
// All values must be present.
type KILRP01SearchEfficiency struct {
	Attempts           int `json:"attempts"`
	Valid              int `json:"valid"`
	Failed             int `json:"failed"`
	Unknown            int `json:"unknown"`
	DeclaredWorkBudget int `json:"declared_work_budget"`
	RuntimeUnits       int `json:"runtime_units"`
}

// KILRP01Report is the top‑level structure ready for JSON marshaling.
// It includes factor rows, aggregation metrics, and search efficiency data.
// Incomparable indicates that inputs could not be combined due to inconsistent metadata.
type KILRP01Report struct {
	Factors                 []KILRP01FactorRow         `json:"factors"`
	Combination             *KILRP01CombinationSummary `json:"combination,omitempty"`
	KILRP01SearchEfficiency *KILRP01SearchEfficiency   `json:"search_efficiency,omitempty"`
	Incomparable            bool                       `json:"incomparable"`
}

// KILRP01BuildReport creates a deterministic KIL report from a bounded immutable collection of receipts.
// It validates metadata consistency, computes factor rows, weighted combination metrics,
// and aggregates search‑efficiency statistics.
func KILRP01BuildReport(receipts []KILRP01Receipt) (*KILRP01Report, error) {
	report := &KILRP01Report{}
	if len(receipts) == 0 {
		// No data – treat as incomparable.
		report.Incomparable = true
		return report, nil
	}

	// Reference metadata from first receipt.
	ref := receipts[0]

	// Validate consistent metadata across all receipts.
	for _, r := range receipts[1:] {
		if r.Dataset != ref.Dataset || r.MetricName != ref.MetricName ||
			r.MetricUnit != ref.MetricUnit || r.CostProtocol != ref.CostProtocol ||
			r.Benchmark != ref.Benchmark || r.ComputeBudget != ref.ComputeBudget {
			report.Incomparable = true
			return report, nil
		}
		// We also check that the use case ordering is consistent for comparison of generations.
		if r.Generation != ref.Generation {
			// Only same-budget reference arms are comparable – different generation makes it incomparable.
			report.Incomparable = true
			return report, nil
		}
	}

	// Build factor rows and compute combined metrics.
	var factorRows []KILRP01FactorRow
	var individualICs []*float64
	var sumWeight, sumWeightedIC float64
	baselineIC := (*float64)(nil)
	isBaselineSet := false

	for _, r := range receipts {
		if r.IC != nil && r.Weight != nil && !math.IsNaN(*r.IC) && !math.IsNaN(*r.Weight) &&
			!math.IsInf(*r.IC, 0) && !math.IsInf(*r.Weight, 0) {
			fr := KILRP01FactorRow{ID: r.ID, IC: r.IC, Weight: r.Weight}
			factorRows = append(factorRows, fr)
			individualICs = append(individualICs, r.IC)
			sumWeight += *r.Weight
			sumWeightedIC += (*r.Weight) * (*r.IC)
			if !isBaselineSet {
				baselineIC = r.IC
				isBaselineSet = true
			}
		}
		// sums for search efficiency
		if report.KILRP01SearchEfficiency == nil {
			report.KILRP01SearchEfficiency = &KILRP01SearchEfficiency{}
		}
		report.KILRP01SearchEfficiency.Attempts += r.Attempts
		report.KILRP01SearchEfficiency.Valid += r.Valid
		report.KILRP01SearchEfficiency.Failed += r.Failed
		report.KILRP01SearchEfficiency.Unknown += r.Unknown
		report.KILRP01SearchEfficiency.DeclaredWorkBudget += r.DeclaredWorkBudget
		report.KILRP01SearchEfficiency.RuntimeUnits += r.RuntimeUnits
	}

	report.Factors = factorRows
	if len(factorRows) == 0 {
		// No valid factors – leave combination nil.
		return report, nil
	}

	comb := &KILRP01CombinationSummary{IndividualICs: individualICs}
	if sumWeight > 0 {
		ci := sumWeightedIC / sumWeight
		comb.CombinedIC = &ci
	}

	if baselineIC != nil && comb.CombinedIC != nil {
		absGain := *comb.CombinedIC - *baselineIC
		comb.AbsoluteGain = &absGain
		if *baselineIC != 0 {
			rel := (math.Abs(absGain) / math.Abs(*baselineIC)) * 100
			comb.RelativeGain = &rel
		}
	}

	report.Combination = comb

	return report, nil
}
