package historical

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func TestKILRDAPRD02LegacyRejectsDenied(t *testing.T) {
	cutoff := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	r, e := KILRDAPRD02AsOfQuery([]KILRDAPRD02Record{{ID: "x", DecisionTime: cutoff, MetadataScore: 1, Rights: "DENIED"}}, cutoff, 1, 0)
	if e == nil && len(r) > 0 {
		t.Fatal("denied evidence returned", r)
	}
}

func KILRDAPRD02Fixture() (KILRDAPRD02Query, []KILRDAPRD02Record) {
	c := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	q := KILRDAPRD02Query{Cutoff: c, Instrument: "BTC", Regime: "range", Mechanism: "flow", Scope: "research", Version: "v1", Split: "TRAIN", ModelContext: "model-v1", RankingPolicySHA: KILRDAPRD02Hash("policy"), AllowedSources: []string{"public-synthetic"}, AllowedGrades: []string{"A"}, MaxResults: 2, MaxMetadataBytes: 8192, MinScore: .5}
	r := KILRDAPRD02Record{ID: "a", Revision: 1, DecisionTime: c.Add(-3 * time.Hour), AvailableAt: c.Add(-2 * time.Hour), Instrument: q.Instrument, Regime: q.Regime, Mechanism: q.Mechanism, EvidenceSource: "public-synthetic", EvidenceGrade: "A", Scope: q.Scope, Version: q.Version, Rights: "ALLOWED_RESEARCH", EvidenceBacking: KILRDAPRD02Hash("a backing"), MetadataScore: .9, Split: q.Split, ModelContext: q.ModelContext, Polarity: "SUPPORT", RankingPolicySHA: q.RankingPolicySHA, RightsReceiptSHA: KILRDAPRD02Hash("rights"), RightsAvailableAt: c.Add(-5 * time.Hour), RightsExpiresAt: c.Add(2 * time.Hour)}
	b := r
	b.ID = "b"
	b.MetadataScore = .01
	b.Polarity = "COUNTEREXAMPLE"
	b.EvidenceBacking = KILRDAPRD02Hash("b backing")
	return q, []KILRDAPRD02Record{r, b}
}
func TestKILRDAPRD02RareNegativeAndOrder(t *testing.T) {
	q, x := KILRDAPRD02Fixture()
	a, e := KILRDAPRD02Lookup(q, x)
	if e != nil || a.Status != "OK" || a.Returned != 2 || a.Counterexamples != 1 || a.Records[1].ID != "b" || a.SnapshotSHA == "" {
		t.Fatal(a, e)
	}
	x[0], x[1] = x[1], x[0]
	b, e := KILRDAPRD02Lookup(q, x)
	if e != nil || !reflect.DeepEqual(a, b) || x[0].ID != "b" {
		t.Fatal(a, b, e)
	}
	q.MaxResults = 1
	b, e = KILRDAPRD02Lookup(q, x)
	if e != nil || b.Status != "UNKNOWN" || b.Returned != 0 || len(b.Records) != 0 {
		t.Fatal(b, e)
	}
}
func TestKILRDAPRD02HistoricalRevision(t *testing.T) {
	q, x := KILRDAPRD02Fixture()
	newer := x[0]
	newer.Revision = 2
	newer.AvailableAt = q.Cutoff.Add(time.Hour)
	newer.Rights = "DENIED"
	x = append(x, newer)
	r, e := KILRDAPRD02Lookup(q, x)
	if e != nil || r.Returned != 2 || r.Records[0].Revision != 1 {
		t.Fatal(r, e)
	}
	q.Cutoff = q.Cutoff.Add(time.Hour)
	r, e = KILRDAPRD02Lookup(q, x)
	if e != nil || r.Denied != 1 || r.Returned != 1 || r.Records[0].ID != "b" {
		t.Fatal(r, e)
	}
}
func TestKILRDAPRD02RightsSplitAndModel(t *testing.T) {
	for _, tc := range []struct {
		name string
		f    func(*KILRDAPRD02Record)
	}{
		{"denied", func(r *KILRDAPRD02Record) { r.Rights = "DENIED" }},
		{"unknown", func(r *KILRDAPRD02Record) { r.Rights = "UNKNOWN" }},
		{"no proof", func(r *KILRDAPRD02Record) { r.EvidenceBacking = "" }},
		{"rights not yet available", func(r *KILRDAPRD02Record) { r.RightsAvailableAt = r.RightsExpiresAt.Add(-time.Minute) }},
		{"different model", func(r *KILRDAPRD02Record) { r.ModelContext = "other" }},
		{"different scope", func(r *KILRDAPRD02Record) { r.Scope = "other" }},
		{"sealed", func(r *KILRDAPRD02Record) { r.Split = "SEALED" }},
		{"future actual arrival", func(r *KILRDAPRD02Record) { r.AvailableAt = r.RightsExpiresAt }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q, x := KILRDAPRD02Fixture()
			tc.f(&x[0])
			r, e := KILRDAPRD02Lookup(q, x)
			if e != nil || r.Returned != 1 || r.Records[0].ID != "b" {
				t.Fatal(r, e)
			}
		})
	}
}
func TestKILRDAPRD02InvalidNoPartial(t *testing.T) {
	q, x := KILRDAPRD02Fixture()
	x[0].MetadataScore = math.NaN()
	if r, e := KILRDAPRD02Lookup(q, x); e == nil || r.Status != "INVALID" || len(r.Records) > 0 {
		t.Fatal(r, e)
	}
	q, x = KILRDAPRD02Fixture()
	x = append(x, x[0])
	if r, e := KILRDAPRD02Lookup(q, x); e == nil || r.Status != "INVALID" || len(r.Records) > 0 {
		t.Fatal(r, e)
	}
	q, x = KILRDAPRD02Fixture()
	q.Split = "SEALED"
	if r, e := KILRDAPRD02Lookup(q, x); e == nil || r.Status != "INVALID" {
		t.Fatal(r, e)
	}
	q, x = KILRDAPRD02Fixture()
	q.MaxResults = 0
	if r, e := KILRDAPRD02Lookup(q, x); e == nil || r.Status != "INVALID" {
		t.Fatal(r, e)
	}
	q, x = KILRDAPRD02Fixture()
	q.MaxMetadataBytes = 1
	if r, e := KILRDAPRD02Lookup(q, x); e != nil || r.Status != "UNKNOWN" || r.Returned != 0 {
		t.Fatal(r, e)
	}
	q, x = KILRDAPRD02Fixture()
	q.Instrument = "ETH"
	if r, e := KILRDAPRD02Lookup(q, x); e != nil || r.Status != "UNKNOWN" || r.Returned != 0 {
		t.Fatal(r, e)
	}
}
func TestKILRDAPRD02TieReferenceAndCaps(t *testing.T) {
	q, x := KILRDAPRD02Fixture()
	x[1].Polarity = "SUPPORT"
	x[1].MetadataScore = x[0].MetadataScore
	x[0], x[1] = x[1], x[0]
	r, e := KILRDAPRD02Lookup(q, x)
	if e != nil || r.Returned != 2 || r.Records[0].ID != "a" || r.Records[1].ID != "b" {
		t.Fatal(r, e)
	}
	if r, e := KILRDAPRD02Lookup(q, make([]KILRDAPRD02Record, KILRDAPRD02MaxRecords+1)); e == nil || r.Status != "INVALID" {
		t.Fatal(r, e)
	}
}
