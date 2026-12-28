package strategy

import (
	"crypto/sha256"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"testing"
)

func kILSN04TestSHA(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func kILSN04Fixture() (KILSN04Plan, []KILSN04Frame) {
	h := kILSN04TestSHA
	p := KILSN04Plan{"SYNTHETIC_DEVELOPMENT", h("data"), h("source"), "INTEGER_FEATURE_ATOMS", "SYNTHETIC_TARGET_ATOMS", "noise", "SIGNED_WEIGHTED_SCORE_PRE_SCALE_POPULATION_VARIANCE", 1, 10, 17, 1, 2, 4, []KILSN04FeatureSpec{{"active", 1}, {"inactive", 0}}, nil}
	r := []KILSN04Frame{}
	for i := 0; i < 8; i++ {
		at := int64(20 + i*10)
		p.Anchors = append(p.Anchors, KILSN04Anchor{at, at + 1, at + 10, 1})
		r = append(r, KILSN04Frame{at, []KILSN04Feature{{"active", p.DatasetSHA, p.SourceSHA, p.FeatureUnit, at, at, true, float64(i)}, {"inactive", p.DatasetSHA, p.SourceSHA, p.FeatureUnit, at, at, true, 99}}})
	}
	return p, r
}
func TestKILSN04MatchedStrengthAndNull(t *testing.T) {
	p, f := kILSN04Fixture()
	a, e := KILSN04Generate(p, f)
	if e != nil || !a.TargetSNRKnown || a.TargetSNR != "1" || !a.RealizedSNRKnown || a.ActualVerified {
		t.Fatal(a, e)
	}
	p.SignalScale = 4
	b, e := KILSN04Generate(p, f)
	if e != nil || b.NoiseSHA != a.NoiseSHA || b.TargetSNR != "16" {
		t.Fatal(b, e)
	}
	u, _ := new(big.Rat).SetString(a.RealizedSNR)
	v, _ := new(big.Rat).SetString(b.RealizedSNR)
	if v.Cmp(new(big.Rat).Mul(u, big.NewRat(16, 1))) != 0 {
		t.Fatal(a, b)
	}
	p.SignalScale = 0
	q, e := KILSN04Generate(p, f)
	if e != nil || q.NoiseSHA != a.NoiseSHA || q.RealizedSNR != "0" {
		t.Fatal(q, e)
	}
	for _, r := range q.Rows {
		if r.SignalAtoms != 0 || r.TargetAtoms != r.NoiseAtoms {
			t.Fatal(r)
		}
	}
}
func TestKILSN04RegimePITAndDegenerate(t *testing.T) {
	p, f := kILSN04Fixture()
	a, _ := KILSN04Generate(p, f)
	p.Anchors[5].Sign = -1
	b, e := KILSN04Generate(p, f)
	if e != nil || b.NoiseSHA != a.NoiseSHA || b.Rows[5].SignalAtoms != -a.Rows[5].SignalAtoms {
		t.Fatal(b, e)
	}
	f[2].Features[0].AvailableAt = p.Anchors[2].DecisionAt + 1
	f[2].Features[0].Value = math.NaN()
	f[2].Features[0].ID = "unseen"
	b, e = KILSN04Generate(p, f)
	if e != nil || b.Rows[2].Known || b.Unknown != 1 || b.NoiseSHA != a.NoiseSHA {
		t.Fatal(b, e)
	}
	p, f = kILSN04Fixture()
	p.NoiseScale = 0
	b, e = KILSN04Generate(p, f)
	if e != nil || b.RealizedSNRKnown || b.TargetSNRKnown {
		t.Fatal(b, e)
	}
}
func TestKILSN04Invalid(t *testing.T) {
	p, f := kILSN04Fixture()
	f[0].Features[0].Value = math.Inf(1)
	if q, e := KILSN04Generate(p, f); e == nil || !reflect.DeepEqual(q, KILSN04Report{}) {
		t.Fatal(q, e)
	}
	p, f = kILSN04Fixture()
	p.Features = make([]KILSN04FeatureSpec, KILSN04MaxFeatures+1)
	if _, e := KILSN04Generate(p, f); e == nil {
		t.Fatal("cap")
	}
}

func TestKILSN04ReviewerSignedVarianceDeclaration(t *testing.T) {
	p, f := kILSN04Fixture()
	for i := range f {
		f[i].Features[0].Value = 5
		if i%2 == 0 {
			p.Anchors[i].Sign = -1
		}
	}
	raw := reflect.ValueOf(&p).Elem()
	varField := raw.FieldByName("DesignSignedScoreVariance")
	if !varField.IsValid() {
		t.Errorf("ambiguous raw design variance field, signed score variance contract missing")
		return
	}
	varField.SetInt(25)
	q, e := KILSN04Generate(p, f)
	basis := reflect.ValueOf(q).FieldByName("TargetSNRBasis")
	if e != nil || q.TargetSNR != "25/4" || q.SignalVariance != "25" || !basis.IsValid() || basis.String() != "CALLER_ASSERTED_SIGNED_WEIGHTED_SCORE_PRE_SCALE_POPULATION_VARIANCE" {
		t.Errorf("wrong signed design/realized basis: %+v %v", q, e)
	}
}

func TestKILSN04ReviewerNoiseSeedAlias(t *testing.T) {
	p, f := kILSN04Fixture()
	p.NoiseSeed = 2147483648
	if q, e := KILSN04Generate(p, f); e == nil || !reflect.DeepEqual(q, KILSN04Report{}) {
		t.Errorf("noncanonical random seed accepted")
	}
}

func TestKILSN04ReviewerAmbiguousDesignRejected(t *testing.T) {
	p, f := kILSN04Fixture()
	p.DesignVarianceBasis = "RAW_UNSIGNED"
	if q, e := KILSN04Generate(p, f); e == nil || !reflect.DeepEqual(q, KILSN04Report{}) {
		t.Fatal(q, e)
	}
}
