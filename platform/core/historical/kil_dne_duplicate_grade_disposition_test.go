package historical

import "testing"

func TestKILDNEDN09_GradeSamples(t *testing.T) {
	// helper to compare expected grades
	expects := func(expected map[string]KILDNEDN09_DuplicateGrade, actual map[string]KILDNEDN09_DuplicateGrade) {
		if len(expected) != len(actual) {
			t.Fatalf("grade map length mismatch: expected %d, got %d", len(expected), len(actual))
		}
		for id, exp := range expected {
			act, ok := actual[id]
			if !ok {
				t.Fatalf("missing grade for id %s", id)
			}
			if act != exp {
				t.Fatalf("grade mismatch for %s: expected %v, got %v", id, exp, act)
			}
		}
	}

	// 1. Duplicate same source should grade S
	samples1 := []KILDNEDN09_Sample{{ID: "s1", Source: "src1", Fingerprint: "fp1", Label: "A"}, {ID: "s2", Source: "src1", Fingerprint: "fp2", Label: "A"}}
	_, grades1 := KILDNEDN09_GradeSamples(samples1)
	expects(map[string]KILDNEDN09_DuplicateGrade{"s1": KILDNEDN09_GradeS, "s2": KILDNEDN09_GradeS}, grades1)

	// 2. Duplicate fingerprint should grade D
	samples2 := []KILDNEDN09_Sample{{ID: "s3", Source: "src3", Fingerprint: "fpX", Label: "B"}, {ID: "s4", Source: "src4", Fingerprint: "fpX", Label: "B"}}
	_, grades2 := KILDNEDN09_GradeSamples(samples2)
	expects(map[string]KILDNEDN09_DuplicateGrade{"s3": KILDNEDN09_GradeD, "s4": KILDNEDN09_GradeD}, grades2)

	// 3. Mixed: one duplicate fingerprint and one unique source
	samples3 := []KILDNEDN09_Sample{{ID: "s5", Source: "src5", Fingerprint: "fpY", Label: "C"}, {ID: "s6", Source: "src6", Fingerprint: "fpY", Label: "C"}, {ID: "s7", Source: "src7", Fingerprint: "fpZ", Label: "C"}}
	_, grades3 := KILDNEDN09_GradeSamples(samples3)
	expects(map[string]KILDNEDN09_DuplicateGrade{"s5": KILDNEDN09_GradeD, "s6": KILDNEDN09_GradeD, "s7": KILDNEDN09_GradeA}, grades3)
}
