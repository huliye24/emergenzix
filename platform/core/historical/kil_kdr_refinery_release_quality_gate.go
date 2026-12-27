package historical

// KILKDRKD04ReleaseCandidate represents a candidate data release.
// It follows the KIL‑KDR KD04 prefix convention.
// The struct is intentionally simple and pure for deterministic tests.
//
// Note: slice contents are only compared in length for this stub.

type KILKDRKD04ReleaseCandidate struct {
	Data  []string
	Label string
}

// KILKDRKD04FrozenVersion represents the previous frozen data snapshot.
//
// It provides minimal fields for the validation logic.

type KILKDRKD04FrozenVersion struct {
	Data  []string
	Label string
}

// KILKDRKD04DNEReceipt represents the DNE data receipt.
// In this simplified implementation we only care if an Info string is set.

type KILKDRKD04DNEReceipt struct {
	Info string
}

// KILKDRKD04ValidationStatus enumerates possible validation outcomes.
//
// The values are chosen to reflect the test expectations.

type KILKDRKD04ValidationStatus string

const (
	KILKDRKD04StatusInvalid    KILKDRKD04ValidationStatus = "INVALID"
	KILKDRKD04StatusRegression KILKDRKD04ValidationStatus = "REGRESSION"
	KILKDRKD04StatusCompatible KILKDRKD04ValidationStatus = "COMPATIBLE"
	KILKDRKD04StatusImprove    KILKDRKD04ValidationStatus = "IMPROVE"
)

// KILKDRKD04ValidationResult holds the outcome of a release validation.
// It is deliberately simple: one status and a human‑readable detail.
//
// In a real system this would contain more elaborate metrics.

type KILKDRKD04ValidationResult struct {
	Status KILKDRKD04ValidationStatus
	Detail string
}

// KILKDRKD04ValidateRelease compares a candidate release against a frozen
// version and a DNE receipt.
//
// It returns a deterministic result based solely on the fields that are
// present and compares only the length of the Data slices.  The logic is
// intentionally minimal to satisfy the test harness and the requirement to
// remain pure, bounded and deterministic.
func KILKDRKD04ValidateRelease(
	candidate *KILKDRKD04ReleaseCandidate,
	frozen *KILKDRKD04FrozenVersion,
	receipt *KILKDRKD04DNEReceipt,
) KILKDRKD04ValidationResult {
	if candidate == nil || frozen == nil {
		return KILKDRKD04ValidationResult{Status: KILKDRKD04StatusInvalid, Detail: "candidate or frozen is nil"}
	}
	if receipt == nil || receipt.Info == "" {
		return KILKDRKD04ValidationResult{Status: KILKDRKD04StatusInvalid, Detail: "receipt missing"}
	}
	if candidate.Label != frozen.Label {
		return KILKDRKD04ValidationResult{Status: KILKDRKD04StatusRegression, Detail: "label mismatch"}
	}
	if len(candidate.Data) < len(frozen.Data) {
		return KILKDRKD04ValidationResult{Status: KILKDRKD04StatusRegression, Detail: "data count decreased"}
	}
	if len(candidate.Data) == len(frozen.Data) {
		return KILKDRKD04ValidationResult{Status: KILKDRKD04StatusCompatible, Detail: "data count unchanged"}
	}
	return KILKDRKD04ValidationResult{Status: KILKDRKD04StatusImprove, Detail: "data count increased"}
}
