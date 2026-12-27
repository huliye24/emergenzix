package historical

// KILDNEDN09_Sample represents a training sample with minimal metadata.
// It contains only immutable fields and no side‑effects.
//
// The struct fields are exported and prefixed with the task identifier to avoid
// collisions with other packages.
//
// All values are treated as frozen; the struct is safe for concurrent use.
type KILDNEDN09_Sample struct {
	// ID is a unique string identifying the sample.
	ID string
	// Source records the original data provenance.
	Source string
	// Fingerprint is a deterministic hash of the sample contents.
	Fingerprint string
	// Label is an optional classification string.
	Label string
}

// KILDNEDN09_DuplicateGrade represents the assessed grading of a sample.
// The grading categories follow the specification:
// S – Independent repetitive observation (same source, distinct fingerprints or
// independent but identical); A – Reliable structured observation; B –
// Research; C – Raw; D – Duplicate or contaminated.
type KILDNEDN09_DuplicateGrade int

const (
	KILDNEDN09_GradeS KILDNEDN09_DuplicateGrade = iota
	KILDNEDN09_GradeA
	KILDNEDN09_GradeB
	KILDNEDN09_GradeC
	KILDNEDN09_GradeD
)

// KILDNEDN09_GradeSamples evaluates a slice of samples and returns a canonical
// representative ID along with a mapping of the sample ID to its duplicate grade.
// The algorithm is deterministic and free of external dependencies.
func KILDNEDN09_GradeSamples(samples []KILDNEDN09_Sample) (canonical string, grades map[string]KILDNEDN09_DuplicateGrade) {
	grades = make(map[string]KILDNEDN09_DuplicateGrade, len(samples))
	if len(samples) == 0 {
		return "", grades
	}

	// Track fingerprints seen to flag duplicates (D).
	fpMap := make(map[string]string)
	for _, s := range samples {
		if other, ok := fpMap[s.Fingerprint]; ok {
			grades[s.ID] = KILDNEDN09_GradeD
			// Mark the previous occurrence as duplicate too.
			if _, exists := grades[other]; !exists {
				grades[other] = KILDNEDN09_GradeD
			}
			continue
		}
		fpMap[s.Fingerprint] = s.ID
	}

	// Track same source to flag independent repetitions (S).
	srcMap := make(map[string]string)
	for _, s := range samples {
		if other, ok := srcMap[s.Source]; ok {
			grades[s.ID] = KILDNEDN09_GradeS
			if _, exists := grades[other]; !exists {
				grades[other] = KILDNEDN09_GradeS
			}
			continue
		}
		srcMap[s.Source] = s.ID
	}

	// Assign remaining ungraded samples a default reliable grade (A).
	for _, s := range samples {
		if _, exists := grades[s.ID]; !exists {
			grades[s.ID] = KILDNEDN09_GradeA
		}
	}

	// Determine canonical id deterministically – use lexicographically smallest ID.
	canonical = samples[0].ID
	for _, s := range samples[1:] {
		if s.ID < canonical {
			canonical = s.ID
		}
	}

	return canonical, grades
}
