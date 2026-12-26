package historical

import "fmt"

// Compare the complete business records, excluding host and timing.
// A build change is never authorized by equality alone.
func HistShadowParity(a, b []HistResultEnvelope, approvedBuild bool) error {
	if len(a) == 0 || len(a) != len(b) {
		return fmt.Errorf("missing arm")
	}
	for i, x := range a {
		y := b[i]
		u, e := x.Business.Digest()
		v, f := y.Business.Digest()
		if e != nil || f != nil || u != x.Digest || v != y.Digest || !x.Attempt.Valid() || !y.Attempt.Valid() || !x.Attempt.Reusable(y.Attempt) && !approvedBuild {
			return fmt.Errorf("identity %d", i)
		}
		if x.Business.Failure == "" && (len(x.Business.Decisions) == 0 || len(x.Business.Arms) < 2) {
			return fmt.Errorf("missing decisions %d", i)
		}
		for n, z := range x.Business.Decisions {
			if n >= len(y.Business.Decisions) || z != y.Business.Decisions[n] {
				return fmt.Errorf("decision %d:%d", i, n)
			}
		}
		if u != v {
			return fmt.Errorf("business mismatch %d", i)
		}
	}
	return nil
}
