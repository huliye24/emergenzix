package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
)

func KILSN07Hash(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func KILSN07Fixture(lifts []int64) (KILSN07Plan, []KILSN07Receipt) {
	h := KILSN07Hash
	p := KILSN07Plan{"SYNTHETIC_DEVELOPMENT", h("candidate"), h("baseline"), h("data"), h("metric"), h("cost"), "ATOMS", "EQUAL_CELL", []string{"S1", "S2", "S3"}, []KILSN07Window{{"W1", 20, 30}, {"W2", 25, 35}}, 10, 50, 2, 2}
	var r []KILSN07Receipt
	for i, s := range p.Seeds {
		for j, w := range p.Windows {
			v := lifts[i*2+j]
			r = append(r, KILSN07Receipt{KILSN07Digest(p), s, w.ID, p.Candidate, "KNOWN", 40, 100, 1}, KILSN07Receipt{KILSN07Digest(p), s, w.ID, p.Baseline, "KNOWN", 40, 100 + v, 1})
		}
	}
	return p, r
}
func TestKILSN07LuckySeedAndRegime(t *testing.T) {
	p, v := KILSN07Fixture([]int64{20, 20, -3, -3, -3, -3})
	before := append([]KILSN07Receipt(nil), v...)
	r, e := KILSN07Audit(p, v)
	if e != nil || r.Status != "COMPLETE_SYNTHETIC_STABILITY" || r.MeanLift != "14/3" || r.MedianLift != "-3" || r.WorstLift != -3 || r.SeedReversalRate != "2/3" || r.WindowReversalRate != "0" || !r.LeaveOneOut[0].SignChanged || r.LeaveOneOut[0].MeanLift != "-3" || !r.OverlapWindowDependence || !r.SharedWindowDependence || r.ActualVerified || !reflect.DeepEqual(v, before) {
		t.Fatal(r, e)
	}
	p, v = KILSN07Fixture([]int64{20, -3, 20, -3, 20, -3})
	r, e = KILSN07Audit(p, v)
	if e != nil || r.WindowReversalRate != "1" || !r.LeaveOneOut[3].SignChanged {
		t.Fatal(r, e)
	}
}
func TestKILSN07TiesMissingFailure(t *testing.T) {
	p, v := KILSN07Fixture([]int64{0, 0, 0, 0, 0, 0})
	r, e := KILSN07Audit(p, v)
	if e != nil || r.SeedTiePairs != 6 || r.SeedComparablePairs != 0 || r.SeedReversalRate != "" || r.MedianLift != "0" {
		t.Fatal(r, e)
	}
	v[0].Status = "FAILED"
	v[0].LossAtoms = 0
	v[0].CostAtoms = 0
	v[1].AvailableAt = p.Cutoff + 1
	r, e = KILSN07Audit(p, v)
	if e != nil || r.UnknownCells != 1 || r.FailedArms != 1 || r.MissingArms != 1 || r.MeanLift != "" || len(r.LeaveOneOut) != 0 {
		t.Fatal(r, e)
	}
	q, e := KILSN07Audit(p, append(append([]KILSN07Receipt(nil), v[:1]...), v[2:]...))
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
}
func TestKILSN07InvalidPermutation(t *testing.T) {
	p, v := KILSN07Fixture([]int64{1, 2, 3, 4, 5, 6})
	r, e := KILSN07Audit(p, v)
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < len(v)/2; i++ {
		v[i], v[len(v)-1-i] = v[len(v)-1-i], v[i]
	}
	q, e := KILSN07Audit(p, v)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
	if _, e = KILSN07Audit(p, append(v, v[0])); e == nil {
		t.Fatal("duplicate")
	}
	p.MinSeeds = 4
	q, e = KILSN07Audit(p, nil)
	if e != nil || q.Status != "UNKNOWN_INSUFFICIENT_DECLARED_GROUPS" || q.MeanLift != "" {
		t.Fatal(q, e)
	}
}

func TestKILSN07NoReceiptSentinelOrder(t *testing.T) {
	p, v := KILSN07Fixture([]int64{1, 2, 3, 4, 5, 6})
	want, e := KILSN07Audit(p, v)
	if e != nil {
		t.Fatal(e)
	}
	sentinel := v[0]
	sentinel.Status = "UNKNOWN"
	sentinel.AvailableAt = 0
	sentinel.LossAtoms = 0
	sentinel.CostAtoms = 0
	for _, rows := range [][]KILSN07Receipt{append([]KILSN07Receipt{sentinel}, v...), append(append([]KILSN07Receipt(nil), v...), sentinel)} {
		q, e := KILSN07Audit(p, rows)
		if e != nil || !reflect.DeepEqual(q, want) {
			t.Errorf("no-receipt sentinel changes visible receipt: %v", e)
		}
	}
	missing, e := KILSN07Audit(p, v[1:])
	if e != nil {
		t.Fatal(e)
	}
	q, e := KILSN07Audit(p, append(append([]KILSN07Receipt(nil), v[1:]...), sentinel))
	if e != nil || !reflect.DeepEqual(q, missing) {
		t.Fatal(q, e)
	}
	sentinel.LossAtoms = 1
	if _, e := KILSN07Audit(p, append(append([]KILSN07Receipt(nil), v...), sentinel)); e == nil {
		t.Fatal("nonzero sentinel payload")
	}
}
