package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"sort"
	"strings"
	"time"
)

const KILRDAPRD02MaxRecords = 4096
const KILRDAPRD02MaxResults = 128
const KILRDAPRD02MaxBytes = 1 << 20

type KILRDAPRD02Record struct {
	ID                                                                                                    string
	DecisionTime                                                                                          time.Time
	Instrument, Regime, Mechanism, EvidenceSource, EvidenceGrade, Scope, Version, Rights, EvidenceBacking string
	MetadataScore                                                                                         float64
	// Revision increases within one logical ID. AvailableAt is actual
	// caller-declared availability; DecisionTime is not an arrival clock.
	Revision                                                          uint64
	AvailableAt                                                       time.Time
	Split, ModelContext, Polarity, RankingPolicySHA, RightsReceiptSHA string
	RightsAvailableAt, RightsExpiresAt                                time.Time
}
type KILRDAPRD02Query struct {
	Cutoff                                                                               time.Time
	Instrument, Regime, Mechanism, Scope, Version, Split, ModelContext, RankingPolicySHA string
	AllowedSources, AllowedGrades                                                        []string
	MaxResults, MaxMetadataBytes                                                         int
	MinScore                                                                             float64
}
type KILRDAPRD02Result struct {
	Status, SnapshotSHA                                                                             string
	Records                                                                                         []KILRDAPRD02Record
	Expected, AsOf, Eligible, Supporting, Counterexamples, Denied, Unknown, Returned, MetadataBytes int
}

// The historical API cannot specify scope, actual arrival, split, rights,
// ranking policy or model context. Keep its signature but fail closed.
func KILRDAPRD02AsOfQuery(records []KILRDAPRD02Record, cutoff time.Time, maxResults int, minScore float64) ([]KILRDAPRD02Record, error) {
	return nil, errors.New("explicit bound RDAP query required")
}
func KILRDAPRD02ID(s string) bool {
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
func KILRDAPRD02SHA(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func KILRDAPRD02Time(t time.Time) bool {
	return t.Location() == time.UTC && !t.IsZero() && t.Year() >= 1970 && t.Year() <= 9999
}
func KILRDAPRD02Score(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 && v <= 1 }
func KILRDAPRD02List(xs []string) (map[string]bool, bool) {
	if len(xs) == 0 || len(xs) > 32 {
		return nil, false
	}
	m := map[string]bool{}
	for _, x := range xs {
		if !KILRDAPRD02ID(x) || m[x] {
			return nil, false
		}
		m[x] = true
	}
	return m, true
}
func KILRDAPRD02Hash(v any) string {
	b, e := json.Marshal(v)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func KILRDAPRD02Scope(q KILRDAPRD02Query, r KILRDAPRD02Record) bool {
	return q.Instrument == r.Instrument && q.Regime == r.Regime && q.Mechanism == r.Mechanism && q.Scope == r.Scope && q.Version == r.Version && q.Split == r.Split && q.ModelContext == r.ModelContext && q.RankingPolicySHA == r.RankingPolicySHA
}

// KILRDAPRD02Lookup validates caller-declared synthetic metadata only. It
// neither authenticates receipts nor grants rights or opens heldout records.
// Score threshold applies to supporters; a qualifying counterexample is never
// suppressed by low score. If both polarities cannot fit, report UNKNOWN
// without an apparently successful support-only selection.
func KILRDAPRD02Lookup(q KILRDAPRD02Query, records []KILRDAPRD02Record) (KILRDAPRD02Result, error) {
	bad := KILRDAPRD02Result{Status: "INVALID"}
	invalid := func() (KILRDAPRD02Result, error) { return bad, errors.New("invalid bounded RDAP query or evidence") }
	if len(records) > KILRDAPRD02MaxRecords || !KILRDAPRD02Time(q.Cutoff) || q.MaxResults <= 0 || q.MaxResults > KILRDAPRD02MaxResults || q.MaxMetadataBytes <= 0 || q.MaxMetadataBytes > KILRDAPRD02MaxBytes || !KILRDAPRD02Score(q.MinScore) || !(q.Split == "TRAIN" || q.Split == "DEV") || !KILRDAPRD02SHA(q.RankingPolicySHA) {
		return invalid()
	}
	for _, v := range []string{q.Instrument, q.Regime, q.Mechanism, q.Scope, q.Version, q.ModelContext} {
		if !KILRDAPRD02ID(v) {
			return invalid()
		}
	}
	sources, ok := KILRDAPRD02List(q.AllowedSources)
	if !ok {
		return invalid()
	}
	grades, ok := KILRDAPRD02List(q.AllowedGrades)
	if !ok {
		return invalid()
	}
	type KILRDAPRD02RevisionKey struct {
		ID       string
		Revision uint64
	}
	ids := map[KILRDAPRD02RevisionKey]bool{}
	// Each ID is one immutable context; revisions cannot silently retarget.
	identity := map[string]KILRDAPRD02Record{}
	latest := map[string]KILRDAPRD02Record{}
	for _, r := range records {
		for _, v := range []string{r.ID, r.Instrument, r.Regime, r.Mechanism, r.EvidenceSource, r.EvidenceGrade, r.Scope, r.Version, r.Split, r.ModelContext, r.Polarity, r.Rights} {
			if !KILRDAPRD02ID(v) {
				return invalid()
			}
		}
		if !(r.Split == "TRAIN" || r.Split == "DEV" || r.Split == "SEALED" || r.Split == "OOS" || r.Split == "PAPER") || !(r.Polarity == "SUPPORT" || r.Polarity == "COUNTEREXAMPLE") || !(r.Rights == "ALLOWED_RESEARCH" || r.Rights == "DENIED" || r.Rights == "UNKNOWN") || !KILRDAPRD02Score(r.MetadataScore) || r.Revision == 0 || !KILRDAPRD02Time(r.DecisionTime) || !KILRDAPRD02Time(r.AvailableAt) || r.AvailableAt.Before(r.DecisionTime) || !KILRDAPRD02SHA(r.RankingPolicySHA) {
			return invalid()
		}
		for _, v := range []string{r.EvidenceBacking, r.RightsReceiptSHA} {
			if v != "" && !KILRDAPRD02SHA(v) {
				return invalid()
			}
		}
		if !r.RightsAvailableAt.IsZero() && !KILRDAPRD02Time(r.RightsAvailableAt) || !r.RightsExpiresAt.IsZero() && !KILRDAPRD02Time(r.RightsExpiresAt) {
			return invalid()
		}
		if !r.RightsAvailableAt.IsZero() && !r.RightsExpiresAt.IsZero() && !r.RightsExpiresAt.After(r.RightsAvailableAt) {
			return invalid()
		}
		key := KILRDAPRD02RevisionKey{r.ID, r.Revision}
		if ids[key] {
			return invalid()
		}
		ids[key] = true
		if prev, exists := identity[r.ID]; exists && (prev.Instrument != r.Instrument || prev.Regime != r.Regime || prev.Mechanism != r.Mechanism || prev.Scope != r.Scope || prev.Version != r.Version || prev.Split != r.Split || prev.ModelContext != r.ModelContext || prev.EvidenceSource != r.EvidenceSource || prev.RankingPolicySHA != r.RankingPolicySHA) {
			return invalid()
		}
		identity[r.ID] = r
		if r.AvailableAt.After(q.Cutoff) {
			continue
		}
		if prev, ok := latest[r.ID]; !ok || r.Revision > prev.Revision {
			latest[r.ID] = r
		}
	}
	// Revisions must be strictly chronological, preventing a higher revision
	// from being treated as historical before a lower revision's availability.
	order := append([]KILRDAPRD02Record(nil), records...)
	sort.Slice(order, func(i, j int) bool {
		if order[i].ID != order[j].ID {
			return order[i].ID < order[j].ID
		}
		return order[i].Revision < order[j].Revision
	})
	for i := 1; i < len(order); i++ {
		if order[i].ID == order[i-1].ID && !order[i].AvailableAt.After(order[i-1].AvailableAt) {
			return invalid()
		}
	}
	out := KILRDAPRD02Result{Status: "UNKNOWN", Expected: len(records)}
	eligible := []KILRDAPRD02Record{}
	for _, r := range latest {
		if !KILRDAPRD02Scope(q, r) || !sources[r.EvidenceSource] || !grades[r.EvidenceGrade] {
			continue
		}
		out.AsOf++
		if r.Rights == "DENIED" || !r.RightsExpiresAt.IsZero() && !r.RightsExpiresAt.After(q.Cutoff) {
			out.Denied++
			continue
		}
		if r.Rights != "ALLOWED_RESEARCH" || r.EvidenceBacking == "" || r.RightsReceiptSHA == "" || r.RightsAvailableAt.IsZero() || r.RightsAvailableAt.After(q.Cutoff) || r.RightsExpiresAt.IsZero() {
			out.Unknown++
			continue
		}
		if r.Polarity == "SUPPORT" && r.MetadataScore < q.MinScore {
			continue
		}
		if r.Polarity == "SUPPORT" {
			out.Supporting++
		} else {
			out.Counterexamples++
		}
		eligible = append(eligible, r)
	}
	out.Eligible = len(eligible)
	sort.Slice(eligible, func(i, j int) bool {
		if eligible[i].MetadataScore != eligible[j].MetadataScore {
			return eligible[i].MetadataScore > eligible[j].MetadataScore
		}
		return eligible[i].ID < eligible[j].ID
	})
	// Reserve one best record of each polarity before filling remaining slots.
	selected := map[string]bool{}
	choose := func(r KILRDAPRD02Record) bool {
		b, e := json.Marshal(r)
		if e != nil || len(out.Records) >= q.MaxResults || len(b) > q.MaxMetadataBytes-out.MetadataBytes {
			return false
		}
		out.MetadataBytes += len(b)
		out.Records = append(out.Records, r)
		selected[r.ID] = true
		return true
	}
	if out.Supporting > 0 && out.Counterexamples > 0 {
		for _, pol := range []string{"SUPPORT", "COUNTEREXAMPLE"} {
			for _, r := range eligible {
				if r.Polarity == pol {
					if !choose(r) {
						out.Records = nil
						out.MetadataBytes = 0
						return out, nil
					}
					break
				}
			}
		}
	}
	for _, r := range eligible {
		if !selected[r.ID] && !choose(r) {
			break
		}
	}
	sort.Slice(out.Records, func(i, j int) bool {
		if out.Records[i].MetadataScore != out.Records[j].MetadataScore {
			return out.Records[i].MetadataScore > out.Records[j].MetadataScore
		}
		return out.Records[i].ID < out.Records[j].ID
	})
	out.Returned = len(out.Records)
	if out.Returned == 0 {
		return out, nil
	}
	if out.Unknown == 0 {
		out.Status = "OK"
	}
	q.AllowedSources = append([]string(nil), q.AllowedSources...)
	sort.Strings(q.AllowedSources)
	q.AllowedGrades = append([]string(nil), q.AllowedGrades...)
	sort.Strings(q.AllowedGrades)
	out.SnapshotSHA = KILRDAPRD02Hash(struct {
		Query  KILRDAPRD02Query
		Result KILRDAPRD02Result
	}{q, out})
	return out, nil
}
