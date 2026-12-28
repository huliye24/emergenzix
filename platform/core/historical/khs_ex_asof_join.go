package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
)

// AsOfJoin is an ordinal legacy helper, NOT a PIT/availability join.
// It returns the most recent Bar satisfying the constraints:
//   - bar.Time <= cutoff
//   - cutoff - bar.Time <= maxAge
//   - all numeric fields are finite
//   - no duplicate timestamps
//
// On success the chosen Bar is returned with a nil error. If any
// rule is violated an error describing the problem is returned.
func AsOfJoin(bars []Bar, cutoff time.Time, maxAge time.Duration) (Bar, error) {
	if len(bars) > KHSEx679MaxRecords || !KHSEx679Time(cutoff) || maxAge < 0 {
		return Bar{}, fmt.Errorf("invalid legacy join envelope")
	}
	if len(bars) == 0 {
		return Bar{}, fmt.Errorf("unknown: no bars supplied")
	}

	seen := make(map[time.Time]struct{})
	var newest Bar
	for _, b := range bars {
		if !KHSEx679Time(b.Time) {
			return Bar{}, fmt.Errorf("invalid timestamp: zero time")
		}

		// Ensure numeric fields are finite.
		if math.IsNaN(b.Open) || math.IsNaN(b.High) || math.IsNaN(b.Low) || math.IsNaN(b.Close) || math.IsNaN(b.Volume) {
			return Bar{}, fmt.Errorf("nonfinite bar value at %s", b.Time)
		}
		if math.IsInf(b.Open, 0) || math.IsInf(b.High, 0) || math.IsInf(b.Low, 0) || math.IsInf(b.Close, 0) || math.IsInf(b.Volume, 0) {
			return Bar{}, fmt.Errorf("infinite bar value at %s", b.Time)
		}

		// Duplicate timestamps disallowed.
		if _, dup := seen[b.Time]; dup {
			return Bar{}, fmt.Errorf("duplicate timestamp: %s", b.Time)
		}
		seen[b.Time] = struct{}{}

		// Consider only bars not after cutoff.
		if !b.Time.After(cutoff) {
			if newest.Time.IsZero() || b.Time.After(newest.Time) {
				newest = b
			}
		}
	}

	if newest.Time.IsZero() {
		return Bar{}, fmt.Errorf("unknown: no eligible bar")
	}

	// Age check: cutoff never earlier than newest.Time.
	if cutoff.Sub(newest.Time) > maxAge {
		return Bar{}, fmt.Errorf("unknown: bar age exceeds maxAge")
	}

	return newest, nil
}

const KHSEx679MaxRecords = 4096
const KHSEx679MaxQueries = 128

type KHSEx679Query struct {
	ID, Instrument, Feature, Source, SchemaSHA, Unit, Kind string
	Resolution, MaxAge                                     time.Duration
	Cutoff                                                 time.Time
	ExpectedSHA                                            string
}
type KHSEx679Observation struct {
	ID, Instrument, Feature, Source, SchemaSHA, Unit, Kind, EvidenceSHA string
	EventAt, CloseAt, AvailableAt                                       time.Time
	Value                                                               float64
	Known                                                               bool
}
type KHSEx679Result struct {
	QueryID, Status, QuerySHA, SnapshotSHA string
	Observation                            KHSEx679Observation
}

func KHSEx679ID(s string) bool {
	if len(s) == 0 || len(s) > 128 || strings.TrimSpace(s) != s {
		return false
	}
	for _, c := range []byte(s) {
		if c < 33 || c > 126 {
			return false
		}
	}
	return true
}
func KHSEx679SHA(s string) bool {
	if len(s) != 64 || s == strings.Repeat("0", 64) {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func KHSEx679Time(t time.Time) bool {
	return t.Location() == time.UTC && !t.IsZero() && t.Unix() >= 0 && time.Unix(0, t.UnixNano()).UTC().Equal(t)
}
func KHSEx679Hash(v any) string {
	b, e := json.Marshal(v)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func KHSEx679QuerySHA(q KHSEx679Query) string {
	for _, v := range []string{q.ID, q.Instrument, q.Feature, q.Source, q.Unit} {
		if !KHSEx679ID(v) {
			return ""
		}
	}
	if !KHSEx679SHA(q.SchemaSHA) || !KHSEx679Time(q.Cutoff) || q.MaxAge < 0 {
		return ""
	}
	if q.Kind == "BAR" {
		if q.Resolution != time.Hour && q.Resolution != 4*time.Hour && q.Resolution != 24*time.Hour {
			return ""
		}
	} else if q.Kind == "DERIVATIVE" {
		if q.Resolution != 0 {
			return ""
		}
	} else {
		return ""
	}
	q.ExpectedSHA = ""
	return KHSEx679Hash(struct {
		Domain string
		Query  KHSEx679Query
	}{"KHSEx679/query/v1", q})
}

// KHSEx679Join returns one explicit result per caller-frozen query, in query
// order. Actual close/event and arrival both gate visibility. Future rows
// are not payload-validated or returned; no cross-instrument/source/schema
// fallback. A visible unknown latest record is not forward-filled. Caller
// metadata and evidence hashes are assertions, not independent provenance.
func KHSEx679Join(queries []KHSEx679Query, records []KHSEx679Observation) ([]KHSEx679Result, error) {
	invalid := func() ([]KHSEx679Result, error) {
		return nil, fmt.Errorf("invalid KHSEx679 join plan or visible evidence")
	}
	if len(queries) == 0 || len(queries) > KHSEx679MaxQueries || len(records) > KHSEx679MaxRecords {
		return invalid()
	}
	seenQueries := map[string]bool{}
	out := make([]KHSEx679Result, 0, len(queries))
	for _, q := range queries {
		digest := KHSEx679QuerySHA(q)
		if digest == "" || q.ExpectedSHA != digest || seenQueries[q.ID] {
			return invalid()
		}
		seenQueries[q.ID] = true
		seenTimes := map[time.Time]bool{}
		seenIDs := map[string]bool{}
		var newest KHSEx679Observation
		found := false
		for _, r := range records {
			if r.Instrument != q.Instrument || r.Feature != q.Feature || r.Source != q.Source || r.SchemaSHA != q.SchemaSHA || r.CloseAt.After(q.Cutoff) || r.AvailableAt.After(q.Cutoff) {
				continue
			}
			if !KHSEx679ID(r.ID) || seenIDs[r.ID] || r.Unit != q.Unit || r.Kind != q.Kind || !KHSEx679Time(r.EventAt) || !KHSEx679Time(r.CloseAt) || !KHSEx679Time(r.AvailableAt) || r.EventAt.After(r.CloseAt) || r.AvailableAt.Before(r.CloseAt) || seenTimes[r.CloseAt] {
				return invalid()
			}
			seenIDs[r.ID] = true
			seenTimes[r.CloseAt] = true
			if q.Kind == "BAR" {
				if r.CloseAt.Sub(r.EventAt) != q.Resolution || r.CloseAt.UnixNano()%int64(q.Resolution) != 0 {
					return invalid()
				}
			} else if !r.EventAt.Equal(r.CloseAt) {
				return invalid()
			}
			if r.Known {
				if !KHSEx679SHA(r.EvidenceSHA) || math.IsNaN(r.Value) || math.IsInf(r.Value, 0) {
					return invalid()
				}
			} else if r.Value != 0 || r.EvidenceSHA != "" {
				return invalid()
			}
			if !found || r.CloseAt.After(newest.CloseAt) {
				newest = r
				found = true
			}
		}
		result := KHSEx679Result{QueryID: q.ID, Status: "UNKNOWN", QuerySHA: digest}
		if found && newest.Known && q.Cutoff.Sub(newest.CloseAt) <= q.MaxAge {
			result.Status = "OK"
			result.Observation = newest
		}
		result.SnapshotSHA = KHSEx679Hash(struct {
			Domain string
			Result KHSEx679Result
		}{"KHSEx679/result/v1", result})
		out = append(out, result)
	}
	return out, nil
}
