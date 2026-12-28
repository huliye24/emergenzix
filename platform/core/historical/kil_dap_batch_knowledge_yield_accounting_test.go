package historical

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"math"
	"reflect"
	"testing"
)

func KILDAPDA04Fixture() (KILDAPDA04Batch, []KILDAPDA04Receipt, []KILDAPDA04Asset, map[string]ed25519.PublicKey, ed25519.PrivateKey) {
	h := func(v string) string { return KILDAPDA04Digest([]byte(v)) }
	b := KILDAPDA04Batch{BatchID: h("batch"), InputManifest: h("in"), OutputManifest: h("out"), Currency: "USD", CostScale: 2, Start: 100, End: 3700, ExpectedReceiptIDs: []string{h("r1"), h("r2")}, ExpectedAssetIDs: []string{h("a1"), h("a2"), h("a3"), h("a4")}}
	r := []KILDAPDA04Receipt{{ID: b.ExpectedReceiptIDs[0], SourceID: h("rs"), SourceHash: h("r1hash"), BatchID: b.BatchID, InputManifest: b.InputManifest, OutputManifest: b.OutputManifest, DeviceID: h("gpu1"), Currency: "USD", CostScale: 2, Start: 100, End: 3700, CostKnown: true, CostAtoms: 200}, {ID: b.ExpectedReceiptIDs[1], SourceID: h("rs"), SourceHash: h("r2hash"), BatchID: b.BatchID, InputManifest: b.InputManifest, OutputManifest: b.OutputManifest, DeviceID: h("gpu2"), Currency: "USD", CostScale: 2, Start: 100, End: 3700, CostKnown: true, CostAtoms: 200}}
	k := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{3}, ed25519.SeedSize))
	pub := k.Public().(ed25519.PublicKey)
	id := KILDAPDA04Digest(pub)
	p := map[string]ed25519.PublicKey{id: pub}
	var a []KILDAPDA04Asset
	for i, grade := range []string{"S", "A", "B", "UNKNOWN"} {
		v := KILDAPDA04Asset{ID: b.ExpectedAssetIDs[i], SourceID: h("asset-source"), SourceHash: h("hash" + grade), BatchID: b.BatchID, InputManifest: b.InputManifest, OutputManifest: b.OutputManifest, Grade: grade, GradeVersion: h("grade-v1"), ValidationStatus: "validated", Accepted: i < 3}
		if i < 2 {
			v.ReviewerID = id
			copy(v.Signature[:], ed25519.Sign(k, KILDAPDA04AcceptanceMessage(v)))
		}
		if i == 3 {
			v.ValidationStatus = "failed"
		}
		a = append(a, v)
	}
	return b, r, a, p, k
}
func TestKILDAPDA04ArithmeticDedupAndPermutation(t *testing.T) {
	b, r, a, p, _ := KILDAPDA04Fixture()
	r = append(r, r[0])
	a = append(a, a[0])
	rc := append([]KILDAPDA04Receipt(nil), r...)
	ac := append([]KILDAPDA04Asset(nil), a...)
	q, e := KILDAPDA04ComputeReport(b, r, a, p)
	if e != nil || q.WallSeconds != 3600 || q.MeasuredDeviceSeconds != 7200 || q.DeviceCount != 2 || q.MeasuredCostAtoms != 400 || q.CandidateCount != 4 || q.AcceptedCount != 2 || q.AssertedAcceptedCount != 3 || q.UnverifiedAcceptedCount != 1 || q.FailedCount != 1 || q.DuplicateAssets != 1 || q.DuplicateReceipts != 1 || q.AcceptedPerGPUHour != (KILDAPDA04Ratio{true, 1}) || q.AcceptedPerCostUnit != (KILDAPDA04Ratio{true, .5}) || q.ActualBatchVerified || q.GradeBreakdown["S"] != 1 {
		t.Fatal(q, e)
	}
	if !reflect.DeepEqual(r, rc) || !reflect.DeepEqual(a, ac) {
		t.Fatal("mutated input")
	}
	r[0], r[1] = r[1], r[0]
	a[0], a[2] = a[2], a[0]
	again, e := KILDAPDA04ComputeReport(b, r, a, p)
	if e != nil || !reflect.DeepEqual(q, again) {
		t.Fatal(again, e)
	}
	q.GradeBreakdown["S"] = 999
	again, e = KILDAPDA04ComputeReport(b, r, a, p)
	if e != nil || again.GradeBreakdown["S"] != 1 {
		t.Fatal(again, e)
	}
}
func TestKILDAPDA04MissingZeroAndPartial(t *testing.T) {
	b, r, a, p, _ := KILDAPDA04Fixture()
	q, e := KILDAPDA04ComputeReport(b, nil, a, p)
	if e != nil || q.CandidateCount != 4 || q.AcceptedCount != 2 || q.MissingReceipts != 2 || q.GPUComplete || q.CostComplete || q.AcceptedPerGPUHour.Known || q.AcceptedPerCostUnit.Known {
		t.Fatal(q, e)
	}
	q, e = KILDAPDA04ComputeReport(b, r[:1], a, p)
	if e != nil || q.MissingReceipts != 1 || q.MeasuredDeviceSeconds != 3600 || q.AcceptedPerGPUHour.Known {
		t.Fatal(q, e)
	}
	r[0].CostKnown = false
	r[0].CostAtoms = 0
	q, e = KILDAPDA04ComputeReport(b, r, a, p)
	if e != nil || q.CostComplete || q.AcceptedPerCostUnit.Known || !q.AcceptedPerGPUHour.Known || q.UnknownCostReceipts != 1 {
		t.Fatal(q, e)
	}
	r[0].CostKnown = true
	r[1].CostAtoms = 0
	q, e = KILDAPDA04ComputeReport(b, r, a, p)
	if e != nil || !q.CostComplete || q.AcceptedPerCostUnit.Known {
		t.Fatal(q, e)
	}
	q, e = KILDAPDA04ComputeReport(b, r, a[:1], p)
	if e != nil || q.MissingAssets != 3 || q.AcceptedPerGPUHour.Known {
		t.Fatal(q, e)
	}
	b.ExpectedReceiptIDs = nil
	b.ExpectedAssetIDs = nil
	q, e = KILDAPDA04ComputeReport(b, nil, nil, p)
	if e != nil || q.CandidateCount != 0 || q.AcceptedPerGPUHour.Known {
		t.Fatal(q, e)
	}
}
func TestKILDAPDA04Invalid(t *testing.T) {
	for name, mut := range map[string]func(*KILDAPDA04Batch, *[]KILDAPDA04Receipt, *[]KILDAPDA04Asset){
		"receipt conflict": func(b *KILDAPDA04Batch, r *[]KILDAPDA04Receipt, a *[]KILDAPDA04Asset) {
			v := (*r)[0]
			v.CostAtoms++
			*r = append(*r, v)
		},
		"duplicate mixed currency": func(b *KILDAPDA04Batch, r *[]KILDAPDA04Receipt, a *[]KILDAPDA04Asset) {
			v := (*r)[0]
			v.Currency = "EUR"
			*r = append(*r, v)
		},
		"overlap": func(b *KILDAPDA04Batch, r *[]KILDAPDA04Receipt, a *[]KILDAPDA04Asset) {
			(*r)[1].DeviceID = (*r)[0].DeviceID
		},
		"negative cost": func(b *KILDAPDA04Batch, r *[]KILDAPDA04Receipt, a *[]KILDAPDA04Asset) { (*r)[0].CostAtoms = -1 },
		"cost overflow": func(b *KILDAPDA04Batch, r *[]KILDAPDA04Receipt, a *[]KILDAPDA04Asset) {
			(*r)[0].CostAtoms = math.MaxInt64
		},
		"time overflow": func(b *KILDAPDA04Batch, r *[]KILDAPDA04Receipt, a *[]KILDAPDA04Asset) {
			b.End = math.MaxInt64
			(*r)[0].End = b.End
			(*r)[1].End = b.End
		},
		"scale": func(b *KILDAPDA04Batch, r *[]KILDAPDA04Receipt, a *[]KILDAPDA04Asset) { (*r)[1].CostScale = 3 },
		"asset conflict": func(b *KILDAPDA04Batch, r *[]KILDAPDA04Receipt, a *[]KILDAPDA04Asset) {
			v := (*a)[2]
			v.Grade = "C"
			*a = append(*a, v)
		},
		"forged signature": func(b *KILDAPDA04Batch, r *[]KILDAPDA04Receipt, a *[]KILDAPDA04Asset) { (*a)[0].Signature[0] ^= 1 },
		"unknown grade":    func(b *KILDAPDA04Batch, r *[]KILDAPDA04Receipt, a *[]KILDAPDA04Asset) { (*a)[2].Grade = "X" },
		"wrong manifest identity": func(b *KILDAPDA04Batch, r *[]KILDAPDA04Receipt, a *[]KILDAPDA04Asset) {
			b.OutputManifest = KILDAPDA04Digest([]byte("other"))
		},
		"wrong manifest membership": func(b *KILDAPDA04Batch, r *[]KILDAPDA04Receipt, a *[]KILDAPDA04Asset) {
			b.ExpectedAssetIDs = b.ExpectedAssetIDs[:1]
		},
	} {
		t.Run(name, func(t *testing.T) {
			b, r, a, p, _ := KILDAPDA04Fixture()
			mut(&b, &r, &a)
			q, e := KILDAPDA04ComputeReport(b, r, a, p)
			if e == nil || q.BatchID != "" {
				t.Fatal(q, e)
			}
		})
	}
}

func TestKILDAPDA04SourceDigestAlias(t *testing.T) {
	b, r, a, p, k := KILDAPDA04Fixture()
	r[1].SourceHash = r[0].SourceHash
	if q, e := KILDAPDA04ComputeReport(b, r, a, p); e == nil {
		t.Errorf("same source receipt counted twice: %+v", q)
	}
	b, r, a, p, k = KILDAPDA04Fixture()
	a[1].SourceHash = a[0].SourceHash
	copy(a[1].Signature[:], ed25519.Sign(k, KILDAPDA04AcceptanceMessage(a[1])))
	if q, e := KILDAPDA04ComputeReport(b, r, a, p); e == nil {
		t.Errorf("same signed evidence counted twice: %+v", q)
	}
	b, r, a, p, k = KILDAPDA04Fixture()
	r[1].SourceHash = r[0].SourceHash
	r[1].SourceID = KILDAPDA04Digest([]byte("mirror"))
	if q, e := KILDAPDA04ComputeReport(b, r, a, p); e == nil {
		t.Errorf("mirrored receipt counted twice: %+v", q)
	}
	b, r, a, p, k = KILDAPDA04Fixture()
	a[1].SourceHash = a[0].SourceHash
	a[1].SourceID = KILDAPDA04Digest([]byte("mirror"))
	copy(a[1].Signature[:], ed25519.Sign(k, KILDAPDA04AcceptanceMessage(a[1])))
	if q, e := KILDAPDA04ComputeReport(b, r, a, p); e == nil {
		t.Errorf("mirrored asset counted twice: %+v", q)
	}
}

func TestKILDAPDA04CanonicalCohort(t *testing.T) {
	b, r, a, p, _ := KILDAPDA04Fixture()
	q, e := KILDAPDA04ComputeReport(b, r, a, p)
	if e != nil || q.BatchSHA == "" || q.ReportSHA == "" || q.ReceiptCohortSHA == "" || q.AssetCohortSHA == "" {
		t.Fatal(q, e)
	}
	oldB := append([]string(nil), b.ExpectedReceiptIDs...)
	b.ExpectedReceiptIDs[0], b.ExpectedReceiptIDs[1] = b.ExpectedReceiptIDs[1], b.ExpectedReceiptIDs[0]
	b.ExpectedAssetIDs[0], b.ExpectedAssetIDs[1] = b.ExpectedAssetIDs[1], b.ExpectedAssetIDs[0]
	before := append([]string(nil), b.ExpectedReceiptIDs...)
	again, e := KILDAPDA04ComputeReport(b, r, a, p)
	if e != nil || !reflect.DeepEqual(q, again) || !reflect.DeepEqual(before, b.ExpectedReceiptIDs) || reflect.DeepEqual(oldB, b.ExpectedReceiptIDs) {
		t.Fatal(q, again, e)
	}
	r[1].SourceHash = KILDAPDA04Digest([]byte("different member"))
	again, e = KILDAPDA04ComputeReport(b, r, a, p)
	if e != nil || again.MeasuredDeviceSeconds != q.MeasuredDeviceSeconds || again.MeasuredCostAtoms != q.MeasuredCostAtoms || again.ReceiptCohortSHA == q.ReceiptCohortSHA || again.ReportSHA == q.ReportSHA || again.AssetCohortSHA != q.AssetCohortSHA {
		t.Fatal(q, again, e)
	}
	a[2].SourceHash = KILDAPDA04Digest([]byte("different asset"))
	last, e := KILDAPDA04ComputeReport(b, r, a, p)
	if e != nil || last.AssetCohortSHA == again.AssetCohortSHA || last.ReportSHA == again.ReportSHA || last.AcceptedCount != again.AcceptedCount {
		t.Fatal(last, e)
	}
	r[0].SourceHash = b.InputManifest
	if _, e := KILDAPDA04ComputeReport(b, r, a, p); e == nil {
		t.Fatal("manifest aggregate masquerades as member")
	}
}

func TestKILDAPDA04RejectDegenerateReviewerPin(t *testing.T) {
	// Deliberately invalid synthetic public point, never a real key.
	identity := make(ed25519.PublicKey, ed25519.PublicKeySize)
	identity[0] = 1
	b, r, a, p, _ := KILDAPDA04Fixture()
	id := KILDAPDA04Digest(identity)
	p[id] = identity
	a[0].ReviewerID = id
	a[0].Signature = [ed25519.SignatureSize]byte{1}
	q, e := KILDAPDA04ComputeReport(b, r, a, p)
	if e == nil {
		t.Fatalf("degenerate synthetic pin admitted; accepted=%d", q.AcceptedCount)
	}
}

func TestKILDAPDA04CanonicalNonTorsionPins(t *testing.T) {
	for _, encoded := range []string{
		"0000000000000000000000000000000000000000000000000000000000000000",
		"0100000000000000000000000000000000000000000000000000000000000000",
		"ecffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f",
		"26e8958fc2b227b045c3f489f2ef98f0d5dfac05d3c63339b13802886d53fc05",
		"c7176a703d4dd84fba3c0b760d10670f2a2053fa2c39ccc64ec7fd7792ac037a",
		"edffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f",
		"ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f",
	} {
		k, err := hex.DecodeString(encoded)
		if err != nil {
			t.Fatal(err)
		}
		for _, sign := range []byte{0, 128} {
			k[31] = (k[31] & 127) | sign
			b, r, a, p, _ := KILDAPDA04Fixture()
			p[KILDAPDA04Digest(k)] = k
			if _, err := KILDAPDA04ComputeReport(b, r, a, p); err == nil {
				t.Fatal("invalid synthetic pin admitted")
			}
		}
	}
	for i := 0; i < 32; i++ {
		k := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{byte(i)}, ed25519.SeedSize)).Public().(ed25519.PublicKey)
		b, r, a, p, _ := KILDAPDA04Fixture()
		p[KILDAPDA04Digest(k)] = k
		if _, err := KILDAPDA04ComputeReport(b, r, a, p); err != nil {
			t.Fatal(err)
		}
	}
}
