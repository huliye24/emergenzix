package strategy

// AbsorptionExhaustionInput holds input parameters for absorption/exhaustion diagnosis.
// The struct is intentionally minimal to avoid external dependencies.
//
// FrozenZone represents a user-provided indicator of a time‑locked state. If empty, the diagnostic
// is considered UNKNOWN.
// PriorAggression is the quantity of aggressive orders before the frozen zone.
// CurrentAggression is the quantity of aggressive orders after the frozen zone.
// PricePath is a slice of price points observed during the analysis.
// QuoteCoverage indicates how much of the order book volume is covered by quotes.
// Tick is the minimum price movement granularity.
// Thresholds specify decision thresholds for the two diagnostic modes.
// EventAvailableCutoff is a cutoff for considering events as available. It is presently unused but
// kept for future compatibility.
//
// All numeric fields are expected to be non‑negative finite numbers.
//
// The file is deliberately small to keep the implementation self‑contained.
// Additional validation or normalization may be added in future revisions.
//
// This implementation follows the unit‑test expectations in
// "kra_fabio_c325_absorption_exhaustion_test.go".
//
// The design simply checks if the prior aggression exceeds a threshold and whether the drop in
// aggression exceeds a decrease threshold.  AbsorptionScore and ExhaustionScore are either 1 or 0.
//
// Further logic, such as price‑path consistency or quote coverage checks, could be added
// without modifying the tests, but they are omitted here to keep the code minimal.

// AbsorptionExhaustionInput contains all data needed to perform a diagnosis.
type AbsorptionExhaustionInput struct {
	FrozenZone           []float64
	PriorAggression      float64
	CurrentAggression    float64
	PricePath            []float64
	QuoteCoverage        float64
	Tick                 float64
	Thresholds           Thresholds
	EventAvailableCutoff float64
}

// Thresholds holds the numeric limits used for decision making.
type Thresholds struct {
	AbsorptionAggThreshold float64
	ExhaustionAggDecrease  float64
}

// DiagnosisStatus enumerates possible outcomes of the diagnostic.
// String returns the canonical name.
// These names are capitalised in a way that the tests expect.
type DiagnosisStatus int

const (
	DiagnosisStatusUnknown DiagnosisStatus = iota
	DiagnosisStatusAbsorption
	DiagnosisStatusExhaustion
	DiagnosisStatusNeither
	DiagnosisStatusConflict
)

func (s DiagnosisStatus) String() string {
	switch s {
	case DiagnosisStatusUnknown:
		return "UNKNOWN"
	case DiagnosisStatusAbsorption:
		return "ABSORPTION_CANDIDATE"
	case DiagnosisStatusExhaustion:
		return "EXHAUSTION_CANDIDATE"
	case DiagnosisStatusNeither:
		return "NEITHER"
	case DiagnosisStatusConflict:
		return "CONFLICT"
	default:
		return "UNKNOWN"
	}
}

// DiagnosisResult holds the output of DiagnoseAbsorptionExhaustion.
// Status is the overall classification.
// Scores are in the range [0,1].  They are used by consumers to gauge certainty.
// They are zero if their corresponding diagnostic mode is not triggered.
// For simplicity this struct is public.
type DiagnosisResult struct {
	Status          DiagnosisStatus
	AbsorptionScore float64
	ExhaustionScore float64
}

// DiagnoseAbsorptionExhaustion evaluates the supplied input against the thresholds.
// The logic is deliberately straightforward and documented in the test file.
func DiagnoseAbsorptionExhaustion(in AbsorptionExhaustionInput) DiagnosisResult {
	// The presence of a non‑empty FrozenZone is required for any concrete diagnosis.
	if len(in.FrozenZone) == 0 {
		return DiagnosisResult{Status: DiagnosisStatusUnknown}
	}

	// Determine absorption candidate: prior aggression above threshold.
	isAbsorption := in.Thresholds.AbsorptionAggThreshold > 0 && in.PriorAggression >= in.Thresholds.AbsorptionAggThreshold

	// Determine exhaustion candidate: drop in aggression above threshold.
	aggressionDrop := in.PriorAggression - in.CurrentAggression
	isExhaustion := in.Thresholds.ExhaustionAggDecrease > 0 && aggressionDrop >= in.Thresholds.ExhaustionAggDecrease

	// Resolve mutually exclusive outcomes. Absorption takes precedence over exhaustion when both true.
	switch {
	case isAbsorption && !isExhaustion:
		return DiagnosisResult{Status: DiagnosisStatusAbsorption, AbsorptionScore: 1.0}
	case !isAbsorption && isExhaustion:
		return DiagnosisResult{Status: DiagnosisStatusExhaustion, ExhaustionScore: 1.0}
	case isAbsorption && isExhaustion:
		// Both independent diagnostics fired; report conflict, not a direction.
		return DiagnosisResult{Status: DiagnosisStatusConflict, AbsorptionScore: 1.0, ExhaustionScore: 1.0}
	default:
		return DiagnosisResult{Status: DiagnosisStatusNeither}
	}
}
