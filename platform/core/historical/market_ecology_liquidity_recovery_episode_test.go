package historical

import (
	"math/rand"
	"reflect"
	"testing"
)

func me276Fixture() (ME276Plan, []ME276Snapshot) {
	id := ME276Identity{"SYNTHETIC_ENGINEERING", "D", "V", "S", "M", "VENUE", "BASE_LOTS", "PRICE_TICKS", "UTC_UNIX_MS"}
	p := ME276Plan{Identity: id, BaselineID: "base", TrainingStart: 1, TrainingEnd: 5, BaselineAvailableAt: 6, FrozenAt: 7, Cutoff: 80, Step: 10, BaselineDepth: 10, BaselineSpread: 5, DepthThreshold: 10, SpreadThreshold: 5, StabilitySlots: 2, Events: []ME276Event{{"e", 6, 20, 1, 5}}}
	v := []ME276Snapshot{}
	for i, x := range [][2]int64{{2, 9}, {11, 9}, {12, 4}, {2, 4}, {11, 4}} {
		at := int64(20 + i*10)
		v = append(v, ME276Snapshot{id, ME276PlanSHA(p), "e", at, at, uint64(i + 1), true, true, x[0], x[1]})
	}
	return p, v
}
func TestME276SeparateRecoveryAndFalseRecovery(t *testing.T) {
	p, v := me276Fixture()
	r, e := ME276Audit(p, v)
	x := r.Episodes[0]
	if e != nil || !x.Depth.Recovered || x.Depth.FirstAt != 30 || x.Depth.ConfirmedEventAt != 40 || !x.Spread.Recovered || x.Spread.FirstAt != 40 || x.Both.Status != "RIGHT_CENSORED" || x.Both.DurationMillis != 40 {
		t.Fatal(r, e)
	}
	v[3].DepthLots = 12
	v[2].AvailableAt = 55
	r, e = ME276Audit(p, v)
	x = r.Episodes[0]
	if e != nil || !x.Both.Recovered || x.Both.FirstAt != 40 || x.Both.ConfirmedEventAt != 50 || x.Both.ConfirmedAvailableAt != 55 {
		t.Fatal(r, e)
	}
}
func TestME276GapAndCutoff(t *testing.T) {
	p, v := me276Fixture()
	r, e := ME276Audit(p, v[:1])
	if e != nil || r.Episodes[0].Both.Status != "UNKNOWN_GAP" {
		t.Fatal(r, e)
	}
	p.Cutoff = 30
	r, e = ME276Audit(p, v)
	if e != nil || r.NotDue != 3 || r.Missing != 0 || r.Episodes[0].Both.Status != "PENDING" {
		t.Fatal(r, e)
	}
	p, v = me276Fixture()
	q, e := ME276Audit(p, []ME276Snapshot{v[0], v[2], v[3], v[4]})
	if e != nil || q.Missing != 1 {
		t.Fatal(q, e)
	}
	late := v[1]
	late.AvailableAt = 81
	late.EventID = "bad"
	late.DepthLots = -1
	r, e = ME276Audit(p, []ME276Snapshot{v[0], late, v[2], v[3], v[4]})
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(r, q, e)
	}
}
func TestME276ReferenceStableRuns(t *testing.T) {
	rng := rand.New(rand.NewSource(276))
	for k := 0; k < 200; k++ {
		p, v := me276Fixture()
		p.StabilitySlots = 1 + rng.Intn(4)
		for i := range v {
			v[i].PlanSHA = ME276PlanSHA(p)
			v[i].DepthLots = int64(rng.Intn(20))
			v[i].SpreadTicks = 1 + int64(rng.Intn(10))
		}
		r, e := ME276Audit(p, v)
		if e != nil {
			t.Fatal(e)
		}
		for j, got := range []ME276Recovery{r.Episodes[0].Depth, r.Episodes[0].Spread, r.Episodes[0].Both} {
			want := -1
			for i := 0; i+p.StabilitySlots <= len(v); i++ {
				ok := true
				for x := i; x < i+p.StabilitySlots; x++ {
					a, b := v[x].DepthLots >= p.DepthThreshold, v[x].SpreadTicks <= p.SpreadThreshold
					ok = ok && []bool{a, b, a && b}[j]
				}
				if ok {
					want = i
					break
				}
			}
			if (want >= 0) != got.Recovered || want >= 0 && got.FirstAt != v[want].At {
				t.Fatal(want, got)
			}
		}
	}
}
func TestME276Invalid(t *testing.T) {
	p, v := me276Fixture()
	p.Events = append(p.Events, ME276Event{"overlap", 6, 40, 6, 5})
	if _, e := ME276Audit(p, v); e == nil {
		t.Fatal("overlap")
	}
	for _, mut := range []func(*ME276Snapshot){func(x *ME276Snapshot) { x.Sequence++ }, func(x *ME276Snapshot) { x.Identity.Venue = "bad" }, func(x *ME276Snapshot) { x.DepthLots = -1 }, func(x *ME276Snapshot) { x.AvailableAt-- }} {
		p, v := me276Fixture()
		mut(&v[0])
		if _, e := ME276Audit(p, v); e == nil {
			t.Fatal("invalid")
		}
	}
	p, v = me276Fixture()
	if _, e := ME276Audit(p, append(v, v[0])); e == nil {
		t.Fatal("duplicate")
	}
}

func TestME276FuturePlaceholderOmission(t *testing.T) {
	p, v := me276Fixture()
	p.Cutoff = 30
	base, e := ME276Audit(p, v[:2])
	if e != nil {
		t.Fatal(e)
	}
	fake := ME276Snapshot{At: 40, EventID: string(make([]byte, 300)), Sequence: 999, PlanSHA: "bad", DepthLots: -1}
	got, e := ME276Audit(p, append(append([]ME276Snapshot(nil), v[:2]...), fake))
	if e != nil || !reflect.DeepEqual(got, base) {
		t.Fatal("unseen placeholder changed as-of", got, e)
	}
	fake.At = 30
	if _, e := ME276Audit(p, append(v[:2], fake)); e == nil {
		t.Fatal("visible invalid placeholder accepted")
	}
}

func TestME276EvidenceDeclaration(t *testing.T) {
	p, v := me276Fixture()
	r, e := ME276Audit(p, v)
	if e != nil || r.BaselineStatus != "CALLER_DECLARED_SYNTHETIC_TRAINING_BASELINE_NOT_AUTHENTICATED" || r.ThresholdStatus != "CALLER_FROZEN_SYNTHETIC_THRESHOLDS_NOT_ESTIMATED" || r.ActualVerified {
		t.Fatal(r, e)
	}
}
