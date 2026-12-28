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
	RightsSource, RightsVersion, RightsScope, RightsUse               string
}

// Separate synthetic revocation routing receipt; only a declaration known
// by cutoff can suppress older grant revisions. No authentication is implied.
type KILRDAPRD02Revocation struct {
	RecordID, Source, Version, Scope, Use, ReceiptSHA string
	ThroughRevision                                   uint64
	EffectiveAt, AvailableAt                          time.Time
}
type KILRDAPRD02Query struct {
	Cutoff                                                                               time.Time
	Instrument, Regime, Mechanism, Scope, Version, Split, ModelContext, RankingPolicySHA string
	AllowedSources, AllowedGrades                                                        []string
	MaxResults, MaxMetadataBytes                                                         int
	MinScore                                                                             float64
	Revocations                                                                          []KILRDAPRD02Revocation
}
type KILRDAPRD02Result struct {
	Status, SnapshotSHA, ResultSHA, Authority                                      string
	Records                                                                        []KILRDAPRD02Record
	Expected, AsOf, Eligible, Supporting, Counterexamples, Returned, MetadataBytes int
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
	if len(records) > KILRDAPRD02MaxRecords || len(q.Revocations) > KILRDAPRD02MaxRecords || !KILRDAPRD02Time(q.Cutoff) || q.MaxResults <= 0 || q.MaxResults > KILRDAPRD02MaxResults || q.MaxMetadataBytes <= 0 || q.MaxMetadataBytes > KILRDAPRD02MaxBytes || !KILRDAPRD02Score(q.MinScore) || !(q.Split == "TRAIN" || q.Split == "DEV") || !KILRDAPRD02SHA(q.RankingPolicySHA) {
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

	// Filter scope and actual visibility from routing envelope before inspecting
	// any score/grade/polarity/evidence of unrelated, future or sealed records.
	// Input cap is a transport-level safety bound, not a corpus count.
	revocations := KILRDAPRD02RevocationIndex(q)
	candidates := []KILRDAPRD02Record{}
	for _, r := range records {
		if !KILRDAPRD02Scope(q, r) || !sources[r.EvidenceSource] || r.AvailableAt.After(q.Cutoff) {
			continue
		}

		// Explicitly unauthorized or not-yet-known rights envelopes are invisible:
		// do not inspect their identifiers, revisions, payload, or duplicates.
		if !KILRDAPRD02GrantVisible(q, r) {
			continue
		}
		// A known effective matching revocation is also an opaque routing
		// decision. Filter before inspecting identity, duplicate or quality.
		if through, revoked := revocations[KILRDAPRD02RevocationKey{r.ID, r.EvidenceSource}]; revoked && r.Revision <= through {
			continue
		}
		if !KILRDAPRD02Time(r.AvailableAt) || !KILRDAPRD02ID(r.ID) || r.Revision == 0 {
			return invalid()
		}
		candidates = append(candidates, r)
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].ID != candidates[j].ID {
			return candidates[i].ID < candidates[j].ID
		}
		return candidates[i].Revision < candidates[j].Revision
	})
	latest := []KILRDAPRD02Record{}
	for i, r := range candidates {
		if i > 0 && r.ID == candidates[i-1].ID {
			prev := candidates[i-1]
			if r.Revision == prev.Revision || !r.AvailableAt.After(prev.AvailableAt) || r.EvidenceSource != prev.EvidenceSource {
				return invalid()
			}
		}
		if i == len(candidates)-1 || r.ID != candidates[i+1].ID {
			latest = append(latest, r)
		}
	}
	out := KILRDAPRD02Result{Status: "UNKNOWN", Authority: "SYNTHETIC_ONLY_UNVERIFIED"}
	visible := []KILRDAPRD02Record{}
	eligible := []KILRDAPRD02Record{}
	for _, r := range latest {
		if !grades[r.EvidenceGrade] {
			continue
		}
		// Only currently authorized matching evidence is inspected. Missing proof
		// is not returned; malformed authorized numeric/identity metadata fails
		// closed and yields no partial selection.
		if r.EvidenceBacking == "" {
			continue
		}
		if !KILRDAPRD02SHA(r.EvidenceBacking) || !KILRDAPRD02Score(r.MetadataScore) || !(r.Polarity == "SUPPORT" || r.Polarity == "COUNTEREXAMPLE") || !KILRDAPRD02Time(r.DecisionTime) || r.AvailableAt.Before(r.DecisionTime) {
			return invalid()
		}
		visible = append(visible, r)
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
	out.Expected = len(visible)
	out.AsOf = len(visible)
	out.Eligible = len(eligible)
	// Complete visible preselection digest, canonical logical-ID order,
	// separate from result hash. No hidden/future counts or payload.
	q.AllowedSources = append([]string(nil), q.AllowedSources...)
	sort.Strings(q.AllowedSources)
	q.AllowedGrades = append([]string(nil), q.AllowedGrades...)
	sort.Strings(q.AllowedGrades)
	// Do not expose unrelated/future/invalid revocation metadata in the query
	// digest. Its only decision effect is removing a matching revoked grant.
	q.Revocations = nil
	out.SnapshotSHA = KILRDAPRD02Hash(struct {
		Domain  string
		Query   KILRDAPRD02Query
		Visible []KILRDAPRD02Record
	}{"RD02/preselection/v2", q, visible})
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
	out.Status = "OK"
	out.ResultSHA = KILRDAPRD02Hash(struct {
		Domain string
		Result KILRDAPRD02Result
	}{"RD02/result/v2", out})
	return out, nil
}

// Rights metadata is an opaque caller-provided grant envelope. A real
// authorization layer must authenticate the snapshot before use. Missing or
// future grants are not usable; they cannot revoke prior grants by inference.
func KILRDAPRD02GrantVisible(q KILRDAPRD02Query, r KILRDAPRD02Record) bool {
	return r.Rights == "ALLOWED_RESEARCH" && r.RightsSource == r.EvidenceSource && r.RightsVersion == r.Version && r.RightsScope == r.Scope && r.RightsUse == "RESEARCH_ONLY" && KILRDAPRD02SHA(r.RightsReceiptSHA) && KILRDAPRD02Time(r.RightsAvailableAt) && KILRDAPRD02Time(r.RightsExpiresAt) && !r.RightsAvailableAt.After(q.Cutoff) && r.RightsExpiresAt.After(q.Cutoff) && r.RightsExpiresAt.After(r.RightsAvailableAt)
}

type KILRDAPRD02RevocationKey struct{ ID, Source string }

func KILRDAPRD02RevocationIndex(q KILRDAPRD02Query) map[KILRDAPRD02RevocationKey]uint64 {
	out := map[KILRDAPRD02RevocationKey]uint64{}
	for _, v := range q.Revocations {
		if v.Version != q.Version || v.Scope != q.Scope || v.Use != "RESEARCH_ONLY" || v.ThroughRevision == 0 || !KILRDAPRD02ID(v.RecordID) || !KILRDAPRD02ID(v.Source) {
			continue
		}
		if KILRDAPRD02SHA(v.ReceiptSHA) && KILRDAPRD02Time(v.EffectiveAt) && KILRDAPRD02Time(v.AvailableAt) && !v.EffectiveAt.After(q.Cutoff) && !v.AvailableAt.After(q.Cutoff) {
			key := KILRDAPRD02RevocationKey{v.RecordID, v.Source}
			if v.ThroughRevision > out[key] {
				out[key] = v.ThroughRevision
			}
		}
	}
	return out
}
