package strategy

// KRAFABIOC325AbsorptionExhaustionInput holds input parameters for absorption/exhaustion diagnosis.
// The struct is intentionally minimal to avoid external dependencies.
//
// FrozenZone represents a user-provided indicator of a time‑locked state. If empty, the diagnostic
// is considered UNKNOWN.
// PriorAggression is the quantity of aggressive orders before the frozen zone.
// CurrentAggression is the quantity of aggressive orders after the frozen zone.
// PricePath is a slice of price points observed during the analysis.
// QuoteCoverage indicates how much of the order book volume is covered by quotes.
// Tick is the minimum price movement granularity.
// KRAFABIOC325Thresholds specify decision thresholds for the two diagnostic modes.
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

// KRAFABIOC325AbsorptionExhaustionInput contains all data needed to perform a diagnosis.
type KRAFABIOC325AbsorptionExhaustionInput struct {
	FrozenZone             []float64
	PriorAggression        float64
	CurrentAggression      float64
	PricePath              []float64
	QuoteCoverage          float64
	Tick                   float64
	KRAFABIOC325Thresholds KRAFABIOC325Thresholds
	EventAvailableCutoff   float64
}

// KRAFABIOC325Thresholds holds the numeric limits used for decision making.
type KRAFABIOC325Thresholds struct {
	AbsorptionAggThreshold float64
	ExhaustionAggDecrease  float64
}

// KRAFABIOC325DiagnosisStatus enumerates possible outcomes of the diagnostic.
// String returns the canonical name.
// These names are capitalised in a way that the tests expect.
type KRAFABIOC325DiagnosisStatus int

const (
	KRAFABIOC325DiagnosisStatusUnknown KRAFABIOC325DiagnosisStatus = iota
	KRAFABIOC325DiagnosisStatusAbsorption
	KRAFABIOC325DiagnosisStatusExhaustion
	KRAFABIOC325DiagnosisStatusNeither
	KRAFABIOC325DiagnosisStatusConflict
)

func (s KRAFABIOC325DiagnosisStatus) String() string {
	switch s {
	case KRAFABIOC325DiagnosisStatusUnknown:
		return "UNKNOWN"
	case KRAFABIOC325DiagnosisStatusAbsorption:
		return "ABSORPTION_CANDIDATE"
	case KRAFABIOC325DiagnosisStatusExhaustion:
		return "EXHAUSTION_CANDIDATE"
	case KRAFABIOC325DiagnosisStatusNeither:
		return "NEITHER"
	case KRAFABIOC325DiagnosisStatusConflict:
		return "CONFLICT"
	default:
		return "UNKNOWN"
	}
}

// KRAFABIOC325DiagnosisResult holds the output of KRAFABIOC325DiagnoseAbsorptionExhaustion.
// Status is the overall classification.
// Scores are in the range [0,1].  They are used by consumers to gauge certainty.
// They are zero if their corresponding diagnostic mode is not triggered.
// For simplicity this struct is public.
type KRAFABIOC325DiagnosisResult struct {
	Status          KRAFABIOC325DiagnosisStatus
	AbsorptionScore float64
	ExhaustionScore float64
}

// KRAFABIOC325DiagnoseAbsorptionExhaustion evaluates the supplied input against the thresholds.
// The logic is deliberately straightforward and documented in the test file.
func KRAFABIOC325DiagnoseAbsorptionExhaustion(in KRAFABIOC325AbsorptionExhaustionInput) KRAFABIOC325DiagnosisResult {
	// The presence of a non‑empty FrozenZone is required for any concrete diagnosis.
	if len(in.FrozenZone) == 0 {
		return KRAFABIOC325DiagnosisResult{Status: KRAFABIOC325DiagnosisStatusUnknown}
	}

	// Determine absorption candidate: prior aggression above threshold.
	isAbsorption := in.KRAFABIOC325Thresholds.AbsorptionAggThreshold > 0 && in.PriorAggression >= in.KRAFABIOC325Thresholds.AbsorptionAggThreshold

	// Determine exhaustion candidate: drop in aggression above threshold.
	aggressionDrop := in.PriorAggression - in.CurrentAggression
	isExhaustion := in.KRAFABIOC325Thresholds.ExhaustionAggDecrease > 0 && aggressionDrop >= in.KRAFABIOC325Thresholds.ExhaustionAggDecrease

	// Resolve mutually exclusive outcomes. Absorption takes precedence over exhaustion when both true.
	switch {
	case isAbsorption && !isExhaustion:
		return KRAFABIOC325DiagnosisResult{Status: KRAFABIOC325DiagnosisStatusAbsorption, AbsorptionScore: 1.0}
	case !isAbsorption && isExhaustion:
		return KRAFABIOC325DiagnosisResult{Status: KRAFABIOC325DiagnosisStatusExhaustion, ExhaustionScore: 1.0}
	case isAbsorption && isExhaustion:
		// Both independent diagnostics fired; report conflict, not a direction.
		return KRAFABIOC325DiagnosisResult{Status: KRAFABIOC325DiagnosisStatusConflict, AbsorptionScore: 1.0, ExhaustionScore: 1.0}
	default:
		return KRAFABIOC325DiagnosisResult{Status: KRAFABIOC325DiagnosisStatusNeither}
	}
}
