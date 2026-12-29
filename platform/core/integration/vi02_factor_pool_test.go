package integration

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func vi02Fixture() VI02Fixture {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	f := VI02Fixture{TrainFreeze: start.Add(36 * time.Hour), DevFreeze: start.Add(84 * time.Hour), Review: start.Add(85 * time.Hour)}
	ohlc := [4][4]float64{{11, 10, 12, 10}, {9, 10, 12, 8}, {22, 20, 26, 18}, {7, 8, 9, 7}}
	targets := [4][4]float64{{3, -1, 1, -3}, {2, -4, 3, -2}, {-2, 3, 1, -1}, {4, -2, -1, 1}}
	for i := 0; i < 4; i++ {
		at := start.Add(time.Duration(i) * 24 * time.Hour)
		d := VI02Day{Event: at, Cutoff: at.Add(time.Minute)}
		for j, id := range vi02Assets() {
			row := VI02Row{Asset: id, OHLC: ohlc[j], Present: [4]bool{true, true, true, true}, Target: targets[i][j], TargetPresent: true, TargetAvailable: at.Add(6 * time.Hour)}
			for k := range row.Available {
				row.Available[k] = at.Add(30 * time.Second)
			}
			// Distinct dates, including a second independently changing cause.
			if i == 1 || i == 3 {
				row.OHLC[0] = []float64{10.5, 11, 21, 8.5}[j]
			}
			d.Rows = append(d.Rows, row)
		}
		if i < 2 {
			f.Train = append(f.Train, d)
		} else {
			f.Dev = append(f.Dev, d)
		}
	}
	return f
}

// Independent small ordinary-range reference in the test, not an evaluator in
// the adapter. Uses frozen fitted weights and actual reported factor values.
func vi02ReferenceLoss(f VI02Fixture, r VI02Report, w []float64) float64 {
	total := 0.0
	for d, day := range f.Dev {
		var normalized [2][4]float64
		for j := range w {
			mean := 0.0
			for i, row := range r.Days[d+2].Rows {
				normalized[j][i] = row.Factors[j].Value
				mean += normalized[j][i] / 4
			}
			sq := 0.0
			for i := range normalized[j] {
				normalized[j][i] -= mean
				sq += normalized[j][i] * normalized[j][i]
			}
			for i := range normalized[j] {
				normalized[j][i] /= math.Sqrt(sq)
			}
		}
		for i, row := range day.Rows {
			pred := 0.0
			for j, v := range w {
				pred += v * normalized[j][i]
			}
			residual := pred - row.Target
			total += residual * residual / 2
		}
	}
	return total
}

func TestVI02ActualSyntheticEndToEnd(t *testing.T) {
	f := vi02Fixture()
	before := vi02Fixture()
	r, e := RunVI02(f)
	if e != nil || r.Status != "SYNTHETIC_FIXTURE_ONLY" {
		t.Fatalf("status=%s reason=%s err=%v", r.Status, r.Reason, e)
	}
	if !reflect.DeepEqual(f, before) {
		t.Fatal("fixture mutated")
	}
	if len(r.Days) != 4 || r.FullNativeVM07 != "UNSUPPORTED_FOUR_FEATURE_NATIVE_TRACE" || r.ReceiptSHA == "" {
		t.Fatal("bad fixture evidence")
	}
	for _, day := range r.Days {
		if day.TensorSHA == "" || len(day.Rows) != 4 || day.NormalizationSHA[0] == "" || day.NormalizationSHA[1] == "" {
			t.Fatal("missing day identity")
		}
		for _, row := range day.Rows {
			if len(row.PIT) != 4 || !row.TargetKnown {
				t.Fatal("missing PIT/target")
			}
			for i, factor := range row.Factors {
				if factor.ExpressionID == "" || factor.DAGSHA == "" || !factor.Known || !factor.DAGKnown || !factor.StackKnown || !factor.RegisterKnown || factor.Value != factor.DAGValue || factor.Value != factor.StackValue || factor.Value != factor.RegisterValue {
					t.Fatal("native mismatch", factor)
				}
				if i == 1 && factor.VM07 != "PASS_RESTRICTED_NORMALIZED_C_OVER_O" {
					t.Fatal("missing restricted trace", factor)
				}
			}
		}
	}
	if r.Days[0].Rows[0].Factors[0].Value != 0.5 || r.Days[0].Rows[0].Factors[1].Value != 11.0/10.0 {
		t.Fatal("known OHLC reference")
	}
	for i, arm := range []VI02Arm{r.Baseline, r.Candidate} {
		if len(arm.Fit.Beta) != i+1 || arm.Fit.Rows != 8 || arm.Fit.Lambda != vi02Lambda || arm.PoolSHA == "" || arm.EvidenceSHA == "" || arm.Loss.KILLC02TotalRows != 8 || len(arm.Pearson) != 2 || len(arm.Combined) != 2 {
			t.Fatal("invalid arm", arm)
		}
		want := vi02ReferenceLoss(f, r, arm.Fit.Beta)
		if math.Abs(want-arm.Loss.KILLC02DirectSSE) > 1e-10 || math.Abs(arm.Loss.KILLC02MatrixSSE-want) > 1e-10 {
			t.Fatalf("arm loss direct=%g matrix=%g independent=%g", arm.Loss.KILLC02DirectSSE, arm.Loss.KILLC02MatrixSSE, want)
		}
	}
	wantReward := r.Baseline.Loss.KILLC02DirectSSE - r.Candidate.Loss.KILLC02DirectSSE
	t.Logf("actual fixture baseline SSE %.17g candidate SSE %.17g reward %.17g receipt %s", r.Baseline.Loss.KILLC02DirectSSE, r.Candidate.Loss.KILLC02DirectSSE, wantReward, r.ReceiptSHA)
	if len(r.RL.Arms) != 3 || !r.TrainNonRedundant {
		t.Fatal("missing RL arms or train nonredundancy")
	}
	// Report both positive and negative; there is no admission threshold.
	for _, arm := range r.RL.Arms {
		if arm.Evaluated != 1 || arm.AttemptedActions != 6 || arm.EvaluationWork != 8 || arm.Pending != 0 || len(arm.Trials) != 1 {
			t.Fatal("RL budget", arm)
		}
		trial := arm.Trials[0]
		if !trial.RewardKnown || trial.Reward != wantReward || trial.EvidenceSHA != r.Candidate.EvidenceSHA || trial.CandidatePoolSHA != r.Candidate.PoolSHA {
			t.Fatal("unbound reward", trial)
		}
		for _, step := range trial.Steps {
			if step.ImmediateReward != 0 {
				t.Fatal("guessed intermediate reward")
			}
		}
	}
	r2, e := RunVI02(f)
	if e != nil || !reflect.DeepEqual(r, r2) {
		t.Fatal("nondeterministic replay", e)
	}
}

func TestVI02DevMutationNeverRefits(t *testing.T) {
	f := vi02Fixture()
	a, e := RunVI02(f)
	if e != nil || a.Status != "SYNTHETIC_FIXTURE_ONLY" {
		t.Fatalf("baseline %s %v", a.Reason, e)
	}
	f.Dev[0].Rows[0].Target += 100
	b, e := RunVI02(f)
	if e != nil || b.Status != "SYNTHETIC_FIXTURE_ONLY" {
		t.Fatalf("modified %s %v", b.Reason, e)
	}
	if a.TrainSHA != b.TrainSHA || a.DevSHA == b.DevSHA || a.DataSHA == b.DataSHA || !reflect.DeepEqual(a.Baseline.Fit, b.Baseline.Fit) || !reflect.DeepEqual(a.Candidate.Fit, b.Candidate.Fit) || a.Baseline.PoolSHA != b.Baseline.PoolSHA || a.Candidate.PoolSHA != b.Candidate.PoolSHA {
		t.Fatal("DEV altered TRAIN fit or pool")
	}
	if a.Baseline.EvidenceSHA == b.Baseline.EvidenceSHA || a.Candidate.EvidenceSHA == b.Candidate.EvidenceSHA {
		t.Fatal("DEV mutation failed to alter evidence")
	}
}

func TestVI02UnknownNeverFiltersCohort(t *testing.T) {
	cases := []struct {
		name   string
		edit   func(*VI02Fixture)
		factor int
		reason string
	}{
		{"zero range", func(f *VI02Fixture) { f.Dev[0].Rows[0].OHLC = [4]float64{10, 10, 10, 10} }, 0, "DOMAIN_UNKNOWN"},
		{"late", func(f *VI02Fixture) { f.Dev[0].Rows[0].Available[0] = f.Dev[0].Cutoff.Add(time.Second) }, 0, "PIT_UNKNOWN"},
		{"missing", func(f *VI02Fixture) { f.Dev[0].Rows[0].Present[0] = false }, 0, "PIT_UNKNOWN"},
		{"target unmatured", func(f *VI02Fixture) { f.Dev[0].Rows[0].TargetAvailable = f.DevFreeze.Add(time.Second) }, -1, ""},
		{"target missing", func(f *VI02Fixture) { f.Dev[0].Rows[0].TargetPresent = false }, -1, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := vi02Fixture()
			tc.edit(&f)
			r, e := RunVI02(f)
			if e != nil || r.Status != "HOLD" || r.Reason != "UNKNOWN_INCOMPLETE_COHORT" || len(r.Days) != 4 || r.ReceiptSHA == "" || r.Baseline.PoolSHA != "" || r.Candidate.PoolSHA != "" || len(r.RL.Arms) != 0 {
				t.Fatalf("unknown treated as valid: %s %s %v", r.Status, r.Reason, e)
			}
			for _, day := range r.Days {
				if len(day.Rows) != 4 {
					t.Fatal("filtered failed rows")
				}
			}
			row := r.Days[2].Rows[0]
			if tc.factor >= 0 {
				v := row.Factors[tc.factor]
				if v.Known || v.RegisterKnown || v.StackKnown || v.DAGKnown || v.Reason != tc.reason {
					t.Fatal("incorrect knownness", v)
				}
			} else if row.TargetKnown {
				t.Fatal("unmatured target accepted")
			}
			if tc.name == "late" || tc.name == "missing" {
				if row.PIT[0].Status != "UNKNOWN" {
					t.Fatal("PIT bypass")
				}
			}
		})
	}
}

func TestVI02RejectInvalidOrUnsupported(t *testing.T) {
	for _, change := range []func(*VI02Fixture){
		func(f *VI02Fixture) { f.Train[0].Rows = f.Train[0].Rows[:1] },
		func(f *VI02Fixture) { f.Dev[0].Rows[1].Asset = f.Dev[0].Rows[0].Asset },
		func(f *VI02Fixture) { f.Dev[0].Rows[0].OHLC[0] = math.NaN() },
		func(f *VI02Fixture) { f.TrainFreeze = f.Dev[0].Event },
	} {
		f := vi02Fixture()
		change(&f)
		r, e := RunVI02(f)
		if e == nil || r.Status != "HOLD" || r.Baseline.PoolSHA != "" || len(r.RL.Arms) != 0 {
			t.Fatal("invalid fixture accepted")
		}
	}
	// The two typed accepted program signatures must differ before evaluation.
	a, e := vi02Compile(false)
	if e != nil {
		t.Fatal(e)
	}
	b, e := vi02Compile(true)
	if e != nil || a.exprSHA == b.exprSHA {
		t.Fatal("formula identity not bound")
	}
}

func TestVI02LateOpaquePayloadAndConstantTarget(t *testing.T) {
	f := vi02Fixture()
	f.Dev[0].Rows[0].Available[0] = f.Dev[0].Cutoff.Add(time.Second)
	a, e := RunVI02(f)
	if e != nil || a.Reason != "UNKNOWN_INCOMPLETE_COHORT" {
		t.Fatal(a.Reason, e)
	}
	f.Dev[0].Rows[0].OHLC[0] = math.NaN()
	b, e := RunVI02(f)
	if e != nil || b.Reason != a.Reason || a.DataSHA == b.DataSHA || !reflect.DeepEqual(a.Days, b.Days) {
		t.Fatal("late payload changed prior PIT evidence or knownness", b.Reason, e)
	}
	f = vi02Fixture()
	for i := range f.Dev[0].Rows {
		f.Dev[0].Rows[i].Target = 7
	}
	r, e := RunVI02(f)
	if e != nil || r.Reason != "UNKNOWN_INCOMPLETE_COHORT" || r.Days[2].Rows[0].Reason != "CONSTANT_TARGET_UNKNOWN" || r.Candidate.PoolSHA != "" {
		t.Fatal("constant target passed", r.Reason, e)
	}
}

// Explicit counterexample data where the candidate is worse. The fixture
// test constructs synthetic targets from a separately frozen baseline, and
// checks that the adapter never tunes or admits a candidate using DEV.
func TestVI02RetainsNegativeDevelopmentOutcome(t *testing.T) {
	f := vi02Fixture()
	a, e := RunVI02(f)
	if e != nil || a.Status != "SYNTHETIC_FIXTURE_ONLY" {
		t.Fatal(a.Reason, e)
	}
	for d := range f.Dev {
		var x [4]float64
		mean := 0.0
		for i, row := range a.Days[d+2].Rows {
			x[i] = row.Factors[0].Value
			mean += x[i] / 4
		}
		sq := 0.0
		for i := range x {
			x[i] -= mean
			sq += x[i] * x[i]
		}
		for i := range x {
			f.Dev[d].Rows[i].Target = a.Baseline.Fit.Beta[0] * x[i] / math.Sqrt(sq)
		}
	}
	b, e := RunVI02(f)
	if e != nil || b.Status != "SYNTHETIC_FIXTURE_ONLY" {
		t.Fatal(b.Reason, e)
	}
	if !reflect.DeepEqual(a.Baseline.Fit, b.Baseline.Fit) || !reflect.DeepEqual(a.Candidate.Fit, b.Candidate.Fit) || !(b.Candidate.Loss.KILLC02DirectSSE > b.Baseline.Loss.KILLC02DirectSSE) {
		t.Fatal("negative candidate not preserved")
	}
	for _, arm := range b.RL.Arms {
		if len(arm.Trials) != 1 || !arm.Trials[0].RewardKnown || arm.Trials[0].Reward >= 0 || arm.Trials[0].ArchiveSHA == "" {
			t.Fatal("negative terminal evidence lost", arm)
		}
	}
	t.Logf("negative fixture baseline SSE %.17g candidate SSE %.17g receipt %s", b.Baseline.Loss.KILLC02DirectSSE, b.Candidate.Loss.KILLC02DirectSSE, b.ReceiptSHA)
}
