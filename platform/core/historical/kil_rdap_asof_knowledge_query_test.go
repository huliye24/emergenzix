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
	r := KILRDAPRD02Record{ID: "a", Revision: 1, DecisionTime: c.Add(-3 * time.Hour), AvailableAt: c.Add(-2 * time.Hour), Instrument: q.Instrument, Regime: q.Regime, Mechanism: q.Mechanism, EvidenceSource: "public-synthetic", EvidenceGrade: "A", Scope: q.Scope, Version: q.Version, Rights: "ALLOWED_RESEARCH", EvidenceBacking: KILRDAPRD02Hash("a backing"), MetadataScore: .9, Split: q.Split, ModelContext: q.ModelContext, Polarity: "SUPPORT", RankingPolicySHA: q.RankingPolicySHA, RightsReceiptSHA: KILRDAPRD02Hash("rights"), RightsAvailableAt: c.Add(-5 * time.Hour), RightsExpiresAt: c.Add(2 * time.Hour), RightsSource: "public-synthetic", RightsVersion: q.Version, RightsScope: q.Scope, RightsUse: "RESEARCH_ONLY"}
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
	// A denied content row is not a revocation receipt. The older valid
	// grant remains unless an effective, known, matching receipt exists.
	r, e = KILRDAPRD02Lookup(q, x)
	if e != nil || r.Returned != 2 {
		t.Fatal(r, e)
	}
	q.Revocations = []KILRDAPRD02Revocation{{RecordID: "a", Source: x[0].EvidenceSource, Version: q.Version, Scope: q.Scope, Use: "RESEARCH_ONLY", ReceiptSHA: KILRDAPRD02Hash("revocation"), ThroughRevision: 1, EffectiveAt: q.Cutoff, AvailableAt: q.Cutoff}}
	r, e = KILRDAPRD02Lookup(q, x)
	if e != nil || r.Returned != 1 || r.Records[0].ID != "b" {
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

func TestKILRDAPRD02ReviewerInvisibleAppend(t *testing.T) {
	q, x := KILRDAPRD02Fixture()
	before, e := KILRDAPRD02Lookup(q, x)
	if e != nil {
		t.Fatal(e)
	}
	future := x[0]
	future.ID = "future"
	future.AvailableAt = q.Cutoff.Add(time.Hour)
	future.MetadataScore = math.NaN()
	held := x[0]
	held.ID = "held"
	held.Split = "SEALED"
	held.MetadataScore = math.NaN()
	got, e := KILRDAPRD02Lookup(q, append(x, future, held))
	if e != nil || !reflect.DeepEqual(before, got) {
		t.Fatalf("invisible append altered decision: before=%+v after=%+v err=%v", before, got, e)
	}
}

func TestKILRDAPRD02ReviewerSnapshotAndRightsBinding(t *testing.T) {
	q, x := KILRDAPRD02Fixture()
	before, e := KILRDAPRD02Lookup(q, x)
	if e != nil {
		t.Fatal(e)
	}
	denied := x[0]
	denied.ID = "denied"
	denied.Rights = "DENIED"
	denied.MetadataScore = math.NaN()
	if got, e := KILRDAPRD02Lookup(q, append(x, denied)); e != nil || !reflect.DeepEqual(before, got) {
		t.Fatal(got, e)
	}
	for _, change := range []func(*KILRDAPRD02Record){
		func(r *KILRDAPRD02Record) { r.RightsSource = "other" },
		func(r *KILRDAPRD02Record) { r.RightsVersion = "wrong" },
		func(r *KILRDAPRD02Record) { r.RightsScope = "wrong" },
		func(r *KILRDAPRD02Record) { r.RightsUse = "TRAINING" },
		func(r *KILRDAPRD02Record) {
			r.RightsReceiptSHA = "0000000000000000000000000000000000000000000000000000000000000000"
		},
	} {
		q, x := KILRDAPRD02Fixture()
		change(&x[0])
		got, e := KILRDAPRD02Lookup(q, x)
		if e != nil || got.Returned != 1 || got.Records[0].ID != "b" {
			t.Fatal(got, e)
		}
	}
	q, x = KILRDAPRD02Fixture()
	x[0].EvidenceBacking = "0000000000000000000000000000000000000000000000000000000000000000"
	if got, e := KILRDAPRD02Lookup(q, x); e == nil || got.Status != "INVALID" || len(got.Records) > 0 {
		t.Fatal(got, e)
	}
	q, x = KILRDAPRD02Fixture()
	extra := x[0]
	extra.ID = "extra"
	extra.MetadataScore = .1
	x = append(x, extra)
	first, e := KILRDAPRD02Lookup(q, x)
	if e != nil || !reflect.DeepEqual(first.Records, before.Records) {
		t.Fatal(first, e)
	}
	x[2].EvidenceBacking = KILRDAPRD02Hash("changed but not selected")
	second, e := KILRDAPRD02Lookup(q, x)
	if e != nil || first.SnapshotSHA == second.SnapshotSHA || first.ResultSHA == second.ResultSHA || !reflect.DeepEqual(first.Records, second.Records) {
		t.Fatal(first, second, e)
	}
}

func TestKILRDAPRD02ReviewerDeniedEnvelope(t *testing.T) {
	q, x := KILRDAPRD02Fixture()
	before, e := KILRDAPRD02Lookup(q, x)
	if e != nil {
		t.Fatal(e)
	}
	denied := x[0]
	denied.ID = ""
	denied.Revision = 0
	denied.Rights = "DENIED"
	denied.MetadataScore = math.NaN()
	got, e := KILRDAPRD02Lookup(q, append(x, denied, denied))
	if e != nil || !reflect.DeepEqual(before, got) {
		t.Fatalf("denied malformed metadata altered visible result: %+v %v", got, e)
	}
}

func TestKILRDAPRD02ReviewerFutureRightsNoRetroRevocation(t *testing.T) {
	q, x := KILRDAPRD02Fixture()
	before, e := KILRDAPRD02Lookup(q, x)
	if e != nil {
		t.Fatal(e)
	}
	futureGrant := x[0]
	futureGrant.Revision = 2
	futureGrant.AvailableAt = q.Cutoff
	futureGrant.RightsAvailableAt = q.Cutoff.Add(time.Minute)
	futureGrant.MetadataScore = math.NaN()
	q.Revocations = []KILRDAPRD02Revocation{{RecordID: "a", Source: x[0].EvidenceSource, Version: q.Version, Scope: q.Scope, Use: "RESEARCH_ONLY", ReceiptSHA: KILRDAPRD02Hash("revocation"), ThroughRevision: 1, EffectiveAt: q.Cutoff, AvailableAt: q.Cutoff.Add(time.Minute)}}
	after, e := KILRDAPRD02Lookup(q, append(x, futureGrant))
	if e != nil || !reflect.DeepEqual(before, after) {
		t.Fatal(after, e)
	}
	q.Revocations[0].AvailableAt = q.Cutoff
	after, e = KILRDAPRD02Lookup(q, append(x, futureGrant))
	if e != nil || after.Returned != 1 || after.Records[0].ID != "b" || after.Authority != "SYNTHETIC_ONLY_UNVERIFIED" {
		t.Fatal(after, e)
	}
}

func TestKILRDAPRD02ReviewerRevokedDuplicateInvisible(t *testing.T) {
	q, x := KILRDAPRD02Fixture()
	q.Revocations = []KILRDAPRD02Revocation{{RecordID: "a", Source: x[0].EvidenceSource, Version: q.Version, Scope: q.Scope, Use: "RESEARCH_ONLY", ReceiptSHA: KILRDAPRD02Hash("revocation"), ThroughRevision: 1, EffectiveAt: q.Cutoff, AvailableAt: q.Cutoff}}
	before, e := KILRDAPRD02Lookup(q, x)
	if e != nil || before.Returned != 1 {
		t.Fatal(before, e)
	}
	hidden := x[0]
	hidden.MetadataScore = math.NaN()
	hidden.EvidenceBacking = "malformed"
	got, e := KILRDAPRD02Lookup(q, append(x, hidden, hidden))
	if e != nil || !reflect.DeepEqual(before, got) {
		t.Fatalf("known revoked duplicate altered visible output: %+v %v", got, e)
	}
}

func TestKILRDAPRD02ReviewerVisibleDuplicateStillInvalid(t *testing.T) {
	q, x := KILRDAPRD02Fixture()
	q.Revocations = []KILRDAPRD02Revocation{{RecordID: "a", Source: x[0].EvidenceSource, Version: q.Version, Scope: q.Scope, Use: "RESEARCH_ONLY", ReceiptSHA: KILRDAPRD02Hash("revocation"), ThroughRevision: 1, EffectiveAt: q.Cutoff, AvailableAt: q.Cutoff}}
	later := x[0]
	later.Revision = 2
	later.AvailableAt = q.Cutoff
	x = append(x, later, later)
	if got, e := KILRDAPRD02Lookup(q, x); e == nil || got.Status != "INVALID" || len(got.Records) > 0 {
		t.Fatal(got, e)
	}
}
