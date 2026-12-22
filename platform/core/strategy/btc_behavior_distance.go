package strategy

import "fmt"

// Action represents a frozen training action with an intent string.
// For the purpose of this metric, only the Intent field is considered.
// We keep it minimal to avoid pulling in external dependencies.
// The value "WAIT" is used to indicate a shared wait state that should not be
// counted when computing union.
//
// Example: Action{Intent: "BUY"}
//
// The intent is expected to be one of the predefined action strings used by the
// platform. Any string is acceptable for the metric, but "WAIT" has a special
// meaning.
//
// The struct is exported so callers may construct their own vectors.
//
// Note: The platform historically used a tiny struct for actions. To keep
// compatibility we expose only the Intent field.
//
// Still, adding more fields is safe as the metric functions only read
// Intent.
//
// For brevity we keep the type in this file, but other packages may reuse it.
// There is no initialization logic required.
//
// License: MIT.
//
// Author: Codex.
//
// End.
//
// Unit tests in btc_behavior_distance_test.go verify expected behaviour.
//
// Go 1.22 – no special requirements.

type Action struct {
    Intent string
}

// LeagueDiversity compares two frozen training action vectors, each keyed by a unique
// opportunity ID. The comparison is symmetrical and returns the number of intent
// mismatches and the number of non‑"WAIT" slots present in the vectors.
//
// The vectors must contain the same set of keys. If a key is missing in one
// vector, an error is returned. Because a Go map cannot contain duplicate keys
// for the same intention, duplicate-check logic is unnecessary.
//
// "WAIT" slots are excluded from the denominator – they are not counted when
// computing the union of non‑wait slots.
//
// The function is pure and free from side effects.
func LeagueDiversity(v1, v2 map[string]Action) (mismatch, union int, err error) {
    if len(v1) != len(v2) {
        return 0, 0, fmt.Errorf("vectors have differing number of keys")
    }
    for id, a1 := range v1 {
        a2, ok := v2[id]
        if !ok {
            return 0, 0, fmt.Errorf("key %s missing in second vector", id)
        }
        if a1.Intent != a2.Intent {
            mismatch++
        }
        if a1.Intent != "WAIT" {
            union++
        }
    }
    return mismatch, union, nil
}
