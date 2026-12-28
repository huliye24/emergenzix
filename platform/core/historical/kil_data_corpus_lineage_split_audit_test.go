package historical

import (
	"reflect"
	"testing"
)

func TestKILDA07_LegacyFailClosed(t *testing.T) {
	a := []KILDA07_CorpusItem{{ID: "b", Split: "dev", Content: "transformed", Lineage: []string{"event"}}, {ID: "a", Split: "train", Content: "raw", Lineage: []string{"event"}}}
	before := append([]KILDA07_CorpusItem(nil), a...)
	got := KILDA07_AuditCorpus(a)
	if got["a"] != "DUPLICATE" || got["b"] != "DUPLICATE" {
		t.Errorf("cross lineage escaped: %v", got)
	}
	if !reflect.DeepEqual(a, before) {
		t.Error("input mutated")
	}
	if KILDA07_AuditCorpus([]KILDA07_CorpusItem{{ID: "x", Split: "train", Content: "x", Lineage: []string{"root"}}})["x"] != "UNKNOWN" {
		t.Error("legacy absent frozen metadata falsely OK")
	}
}

func KILDA07_fixture() (KILDA07_FrozenSplit, []KILDA07_ItemEvidence) {
	p := KILDA07_FrozenSplit{Train: KILDA07_Partition{"train-v1", 10, 30, []string{"a"}, nil}, Dev: KILDA07_Partition{"dev-v1", 37, 57, []string{"b"}, nil}, Holdout: KILDA07_Partition{"sealed-v1", 64, 84, []string{"c"}, nil}, HorizonSeconds: 5, EmbargoSeconds: 2, FrozenAtUTC: 1, EvidenceCollectedAtUTC: 84, HoldoutLocked: true}
	items := []KILDA07_ItemEvidence{}
	for i, id := range []string{"a", "b", "c"} {
		h := func(s string) string { return KILDA07_Fingerprint(id + s) }
		event := int64(11 + i*27)
		items = append(items, KILDA07_ItemEvidence{ID: id, SplitID: []string{"train-v1", "dev-v1", "sealed-v1"}[i], Content: id, ContentSHA: KILDA07_Fingerprint(id), SemanticSHA: h("semantic"), FamilySHA: h("family"), RevisionFamilySHA: h("revision"), EvidenceSHA: h("receipt"), RawEventSHAs: []string{h("root")}, EvidenceComplete: true, EventUTC: event, LabelEndUTC: event + 5, AvailableUTC: event + 5})
	}
	return KILDA07_bind(p, items), items
}
func KILDA07_bind(p KILDA07_FrozenSplit, x []KILDA07_ItemEvidence) KILDA07_FrozenSplit {
	for i, part := range []*KILDA07_Partition{&p.Train, &p.Dev, &p.Holdout} {
		part.MemberEvidenceSHAs = []string{KILDA07_MemberSHA(x[i])}
	}
	return p
}
func TestKILDA07_FrozenDistinct(t *testing.T) {
	p, x := KILDA07_fixture()
	h := KILDA07_SplitSHA(p)
	if h == "" {
		t.Fatal("plan invalid")
	}
	got := KILDA07_AuditFrozen(p, h, KILDA07_EvidenceSnapshotSHA(p), x)
	if got.Status != "OK" || len(got.Rows) != 3 {
		t.Fatalf("%+v", got)
	}
	x[0], x[2] = x[2], x[0]
	if !reflect.DeepEqual(got, KILDA07_AuditFrozen(p, h, KILDA07_EvidenceSnapshotSHA(p), x)) {
		t.Fatal("input order unstable")
	}
	if x[0].ID != "c" {
		t.Fatal("mutated")
	}
	if KILDA07_AuditResultString(map[string]string{"b": "OK", "a": "UNKNOWN"}) != "a: UNKNOWN\nb: OK\n" {
		t.Fatal("unstable legacy formatting")
	}
}
func TestKILDA07_LeakageKinds(t *testing.T) {
	cases := []struct {
		name   string
		mutate func([]KILDA07_ItemEvidence)
	}{
		{"same raw different transform", func(x []KILDA07_ItemEvidence) { x[2].RawEventSHAs = x[0].RawEventSHAs }},
		{"paraphrase", func(x []KILDA07_ItemEvidence) { x[1].SemanticSHA = x[0].SemanticSHA }},
		{"siblings", func(x []KILDA07_ItemEvidence) { x[1].FamilySHA = x[0].FamilySHA }},
		{"revision", func(x []KILDA07_ItemEvidence) { x[1].RevisionFamilySHA = x[0].RevisionFamilySHA }},
		{"exact", func(x []KILDA07_ItemEvidence) { x[2].Content = x[0].Content; x[2].ContentSHA = x[0].ContentSHA }},
		{"model target foreign role", func(x []KILDA07_ItemEvidence) {
			x[0].ModelDerived = true
			x[0].ModelTargetSplitID = x[2].SplitID
			x[0].ModelTargetEventSHAs = x[2].RawEventSHAs
		}},
		{"model target mislabeled same role", func(x []KILDA07_ItemEvidence) {
			x[0].ModelDerived = true
			x[0].ModelTargetSplitID = x[0].SplitID
			x[0].ModelTargetEventSHAs = x[2].RawEventSHAs
		}},
		{"late correction", func(x []KILDA07_ItemEvidence) { x[0].AvailableUTC = 38 }},
		{"overlapping horizon", func(x []KILDA07_ItemEvidence) { x[0].EventUTC = 28; x[0].LabelEndUTC = 33; x[0].AvailableUTC = 33 }},
		{"bad horizon", func(x []KILDA07_ItemEvidence) { x[0].LabelEndUTC = 12 }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, x := KILDA07_fixture()
			c.mutate(x)
			p = KILDA07_bind(p, x)
			if r := KILDA07_AuditFrozen(p, KILDA07_SplitSHA(p), KILDA07_EvidenceSnapshotSHA(p), x); r.Status != "LEAKAGE" {
				t.Fatalf("%+v", r)
			}
		})
	}
}
func TestKILDA07_UnknownAndInvalid(t *testing.T) {
	p, x := KILDA07_fixture()
	h := KILDA07_SplitSHA(p)
	x[0].RawEventSHAs = nil
	p = KILDA07_bind(p, x)
	h = KILDA07_SplitSHA(p)
	if r := KILDA07_AuditFrozen(p, h, KILDA07_EvidenceSnapshotSHA(p), x); r.Status != "UNKNOWN" || r.Rows[0].Status != "UNKNOWN" {
		t.Fatalf("%+v", r)
	}
	x[1].Content = x[0].Content
	x[1].ContentSHA = x[0].ContentSHA
	p = KILDA07_bind(p, x)
	h = KILDA07_SplitSHA(p)
	if r := KILDA07_AuditFrozen(p, h, KILDA07_EvidenceSnapshotSHA(p), x); r.Status != "LEAKAGE" {
		t.Fatalf("known negative lost: %+v", r)
	}
	if r := KILDA07_AuditFrozen(p, "", KILDA07_EvidenceSnapshotSHA(p), x); r.Status != "UNKNOWN" || len(r.Rows) != 0 {
		t.Fatalf("%+v", r)
	}
	x[1].ID = x[0].ID
	if r := KILDA07_AuditFrozen(p, h, KILDA07_EvidenceSnapshotSHA(p), x); r.Status != "INVALID" || len(r.Rows) != 0 {
		t.Fatalf("%+v", r)
	}
	p, x = KILDA07_fixture()
	h = KILDA07_SplitSHA(p)
	x[0].Content = "corrupt"
	if r := KILDA07_AuditFrozen(p, h, KILDA07_EvidenceSnapshotSHA(p), x); r.Status != "INVALID" || len(r.Rows) != 0 {
		t.Fatalf("%+v", r)
	}
	p, x = KILDA07_fixture()
	h = KILDA07_SplitSHA(p)
	x[0].SplitID = p.Holdout.ID
	if r := KILDA07_AuditFrozen(p, h, KILDA07_EvidenceSnapshotSHA(p), x); r.Status != "INVALID" {
		t.Fatalf("%+v", r)
	}
	p, x = KILDA07_fixture()
	h = KILDA07_SplitSHA(p)
	if r := KILDA07_AuditFrozen(p, h, KILDA07_EvidenceSnapshotSHA(p), x[:2]); r.Status != "UNKNOWN" || len(r.Rows) != 0 {
		t.Fatalf("%+v", r)
	}
}
func TestKILDA07_FrozenGapAndIdentity(t *testing.T) {
	p, x := KILDA07_fixture()
	h := KILDA07_SplitSHA(p)
	p.Dev.StartUTC = 36
	if KILDA07_SplitSHA(p) != "" {
		t.Fatal("gap insufficient")
	}
	p, _ = KILDA07_fixture()
	p.HoldoutLocked = false
	if KILDA07_SplitSHA(p) != "" {
		t.Fatal("holdout unlocked")
	}
	p, _ = KILDA07_fixture()
	p.Holdout.ID = p.Dev.ID
	if KILDA07_SplitSHA(p) != "" {
		t.Fatal("split ID collision")
	}
	p, _ = KILDA07_fixture()
	p.FrozenAtUTC++
	if KILDA07_AuditFrozen(p, h, KILDA07_EvidenceSnapshotSHA(p), x).Status != "INVALID" {
		t.Fatal("modified freeze accepted")
	}
	p, _ = KILDA07_fixture()
	p.Train.MemberIDs = append(p.Train.MemberIDs, "b")
	if KILDA07_SplitSHA(p) != "" {
		t.Fatal("duplicate membership")
	}
}
func TestKILDA07_Caps(t *testing.T) {
	p, x := KILDA07_fixture()
	h := KILDA07_SplitSHA(p)
	x[0].RawEventSHAs = make([]string, KILDA07_MaxLinks+1)
	if KILDA07_AuditFrozen(p, h, KILDA07_EvidenceSnapshotSHA(p), x).Status != "INVALID" {
		t.Fatal("links cap")
	}
	if KILDA07_AuditFrozen(p, h, KILDA07_EvidenceSnapshotSHA(p), make([]KILDA07_ItemEvidence, KILDA07_MaxItems+1)).Status != "INVALID" {
		t.Fatal("item cap")
	}
	if KILDA07_AuditCorpus(make([]KILDA07_CorpusItem, KILDA07_MaxItems+1)) != nil {
		t.Fatal("legacy item cap")
	}
	p, _ = KILDA07_fixture()
	p.Train.MemberIDs = make([]string, KILDA07_MaxItems+1)
	if KILDA07_SplitSHA(p) != "" {
		t.Fatal("membership cap")
	}
}

func TestKILDA07_FrozenEvidenceTamper(t *testing.T) {
	p, x := KILDA07_fixture()
	h := KILDA07_SplitSHA(p)
	x[0].SemanticSHA = KILDA07_Fingerprint("changed")
	if r := KILDA07_AuditFrozen(p, h, KILDA07_EvidenceSnapshotSHA(p), x); r.Status != "INVALID" || len(r.Rows) != 0 {
		t.Fatalf("%+v", r)
	}
	p, x = KILDA07_fixture()
	x[0].RawEventSHAs = append(x[0].RawEventSHAs, KILDA07_Fingerprint("extra"))
	p = KILDA07_bind(p, x)
	h = KILDA07_SplitSHA(p)
	x[0].RawEventSHAs[0], x[0].RawEventSHAs[1] = x[0].RawEventSHAs[1], x[0].RawEventSHAs[0]
	if r := KILDA07_AuditFrozen(p, h, KILDA07_EvidenceSnapshotSHA(p), x); r.Status != "OK" {
		t.Fatalf("%+v", r)
	}
}

func TestKILDA07_FreezeCannotPostdateHoldout(t *testing.T) {
	p, x := KILDA07_fixture()
	p.FrozenAtUTC = 85
	if got := KILDA07_AuditFrozen(p, KILDA07_SplitSHA(p), KILDA07_EvidenceSnapshotSHA(p), x); got.Status != "INVALID" {
		t.Fatalf("retroactive freeze accepted: %+v", got)
	}
}
func TestKILDA07_SeparatePlanAndSnapshot(t *testing.T) {
	p, x := KILDA07_fixture()
	plan, evidence := KILDA07_SplitSHA(p), KILDA07_EvidenceSnapshotSHA(p)
	if plan == "" || evidence == "" || plan == evidence {
		t.Fatal("bad digest domains")
	}
	if r := KILDA07_AuditFrozen(p, plan, "", x); r.Status != "UNKNOWN" {
		t.Fatal(r)
	}
	x[0].SemanticSHA = KILDA07_Fingerprint("revised")
	p = KILDA07_bind(p, x)
	if KILDA07_SplitSHA(p) != plan || KILDA07_EvidenceSnapshotSHA(p) == evidence {
		t.Fatal("post-observation revision changed plan or failed to change snapshot")
	}
	if r := KILDA07_AuditFrozen(p, plan, evidence, x); r.Status != "INVALID" {
		t.Fatal(r)
	}
	if r := KILDA07_AuditFrozen(p, plan, KILDA07_EvidenceSnapshotSHA(p), x); r.Status != "OK" {
		t.Fatal(r)
	}
	p.EvidenceCollectedAtUTC = 63
	if KILDA07_SplitSHA(p) != plan || KILDA07_EvidenceSnapshotSHA(p) != "" {
		t.Fatal("premature evidence collected")
	}
	p.EvidenceCollectedAtUTC = 84
	p.Train.MemberEvidenceSHAs = nil
	if KILDA07_SplitSHA(p) != plan || KILDA07_EvidenceSnapshotSHA(p) != "" {
		t.Fatal("predeclared plan depends on future evidence")
	}
}
