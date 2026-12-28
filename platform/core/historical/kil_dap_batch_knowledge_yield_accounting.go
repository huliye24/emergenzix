package historical

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"sort"
)

const KILDAPDA04Limit = 10000

// Batch configuration freezes manifests, cohort membership and wall interval.
type KILDAPDA04Batch struct {
	BatchID, InputManifest, OutputManifest, Currency string
	CostScale                                        int   // integer atoms per currency unit = 10^CostScale
	Start, End                                       int64 // Unix seconds; half-open interval
	ExpectedReceiptIDs, ExpectedAssetIDs             []string
}
type KILDAPDA04Receipt struct {
	ID, SourceID, SourceHash, BatchID, InputManifest, OutputManifest, DeviceID, Currency string
	CostScale                                                                            int
	Start, End                                                                           int64 // one GPU device, half-open seconds, not wall-time aggregate
	CostKnown                                                                            bool
	CostAtoms                                                                            int64
}
type KILDAPDA04Asset struct {
	ID, SourceID, SourceHash, BatchID, InputManifest, OutputManifest, Grade, GradeVersion, ValidationStatus string
	Accepted                                                                                                bool // caller assertion alone never counts
	ReviewerID                                                                                              string
	Signature                                                                                               [ed25519.SignatureSize]byte
}
type KILDAPDA04Ratio struct {
	Known bool
	Value float64
}
type KILDAPDA04Report struct {
	BatchSHA, ReceiptCohortSHA, AssetCohortSHA, ReportSHA                                                                                                                  string
	BatchID, InputManifest, OutputManifest, Currency, Scope                                                                                                                string
	CostScale                                                                                                                                                              int
	WallSeconds, MeasuredDeviceSeconds, MeasuredCostAtoms                                                                                                                  int64
	DeviceCount, ExpectedReceipts, UniqueReceipts, DuplicateReceipts, MissingReceipts, UnknownCostReceipts                                                                 int
	GPUComplete, CostComplete                                                                                                                                              bool
	ExpectedAssets, CandidateCount, DuplicateAssets, MissingAssets, AcceptedCount, AssertedAcceptedCount, UnverifiedAcceptedCount, InvalidCount, FailedCount, UnknownCount int
	GradeBreakdown                                                                                                                                                         map[string]int
	AcceptedPerGPUHour, AcceptedPerCostUnit                                                                                                                                KILDAPDA04Ratio
	ActualBatchVerified                                                                                                                                                    bool // never inferred from supplied metadata or pins
}

func KILDAPDA04Digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func KILDAPDA04DigestOK(v string) bool {
	if len(v) != 64 {
		return false
	}
	b, e := hex.DecodeString(v)
	return e == nil && hex.EncodeToString(b) == v && v != "0000000000000000000000000000000000000000000000000000000000000000"
}
func KILDAPDA04Expected(ids []string) (map[string]bool, bool) {
	m := make(map[string]bool, len(ids))
	for _, v := range ids {
		if !KILDAPDA04DigestOK(v) || m[v] {
			return nil, false
		}
		m[v] = true
	}
	return m, true
}
func KILDAPDA04AcceptanceMessage(a KILDAPDA04Asset) []byte {
	a.Signature = [ed25519.SignatureSize]byte{}
	b, _ := json.Marshal(a)
	return append([]byte("KILDAPDA04/asset-validation/v1\x00"), b...)
}
func KILDAPDA04CanonicalDigest(domain string, v any) string {
	b, _ := json.Marshal(v)
	return KILDAPDA04Digest(append([]byte(domain+"\x00"), b...))
}
func KILDAPDA04RatioOf(n, scale, d int64) KILDAPDA04Ratio {
	if d <= 0 {
		return KILDAPDA04Ratio{}
	}
	v, _ := new(big.Rat).SetFrac(new(big.Int).Mul(big.NewInt(n), big.NewInt(scale)), big.NewInt(d)).Float64()
	return KILDAPDA04Ratio{true, v}
}

// ComputeReport is a bounded offline calculation. The receipt IDs are frozen
// independently; absent expected receipts make ratios UNKNOWN, never zero-cost.
// Each counted resource receipt covers one named GPU and disjoint device time.
// SourceHash is the digest of ONE canonical member record, not its containing
// manifest/archive. Every distinct member must have its own digest. Repeated
// bytes under a different ID or mirror source are rejected, not counted twice.
// A valid signature against a caller-pinned distinct reviewer binds acceptance
// metadata, but cannot establish real-world identity, eligibility or rights.
func KILDAPDA04ComputeReport(b KILDAPDA04Batch, receipts []KILDAPDA04Receipt, assets []KILDAPDA04Asset, pins map[string]ed25519.PublicKey) (KILDAPDA04Report, error) {
	fail := func() (KILDAPDA04Report, error) {
		return KILDAPDA04Report{}, errors.New("INVALID or conflicting batch accounting")
	}
	if !KILDAPDA04DigestOK(b.BatchID) || !KILDAPDA04DigestOK(b.InputManifest) || !KILDAPDA04DigestOK(b.OutputManifest) || len(b.Currency) != 3 || b.CostScale < 0 || b.CostScale > 9 || b.Start <= 0 || b.End <= b.Start || len(receipts) > KILDAPDA04Limit || len(assets) > KILDAPDA04Limit || len(b.ExpectedReceiptIDs) > KILDAPDA04Limit || len(b.ExpectedAssetIDs) > KILDAPDA04Limit || len(pins) > KILDAPDA04Limit {
		return fail()
	}
	for _, c := range b.Currency {
		if c < 'A' || c > 'Z' {
			return fail()
		}
	}
	er, ok := KILDAPDA04Expected(b.ExpectedReceiptIDs)
	if !ok {
		return fail()
	}
	ea, ok := KILDAPDA04Expected(b.ExpectedAssetIDs)
	if !ok {
		return fail()
	}
	for id, k := range pins {
		if !KILDAPDA04ReviewerPinOK(k) || id != KILDAPDA04Digest(k) {
			return fail()
		}
	}
	r := KILDAPDA04Report{BatchID: b.BatchID, InputManifest: b.InputManifest, OutputManifest: b.OutputManifest, Currency: b.Currency, CostScale: b.CostScale, WallSeconds: b.End - b.Start, ExpectedReceipts: len(er), ExpectedAssets: len(ea), GradeBreakdown: map[string]int{"S": 0, "A": 0, "B": 0, "C": 0, "D": 0, "UNKNOWN": 0}, Scope: "OFFLINE_RECEIPT_METADATA_NOT_REAL_BATCH_OR_KNOWLEDGE_VALUE"}
	seen := map[string]KILDAPDA04Receipt{}
	byDevice := map[string][]KILDAPDA04Receipt{}
	receiptContent := map[string]string{}
	for _, v := range receipts {
		if !er[v.ID] || !KILDAPDA04DigestOK(v.SourceID) || !KILDAPDA04DigestOK(v.SourceHash) || !KILDAPDA04DigestOK(v.DeviceID) || v.BatchID != b.BatchID || v.InputManifest != b.InputManifest || v.OutputManifest != b.OutputManifest || v.Currency != b.Currency || v.CostScale != b.CostScale || v.Start < b.Start || v.End > b.End || v.End <= v.Start || v.CostAtoms < 0 || (!v.CostKnown && v.CostAtoms != 0) {
			return fail()
		}
		if old, ok := seen[v.ID]; ok {
			if old != v {
				return fail()
			}
			r.DuplicateReceipts++
			continue
		}
		if v.SourceHash == b.InputManifest || v.SourceHash == b.OutputManifest || receiptContent[v.SourceHash] != "" {
			return fail()
		}
		receiptContent[v.SourceHash] = v.ID
		seen[v.ID] = v
		byDevice[v.DeviceID] = append(byDevice[v.DeviceID], v)
		seconds := v.End - v.Start
		if r.MeasuredDeviceSeconds > math.MaxInt64-seconds || r.MeasuredCostAtoms > math.MaxInt64-v.CostAtoms {
			return fail()
		}
		r.MeasuredDeviceSeconds += seconds
		r.MeasuredCostAtoms += v.CostAtoms
		if !v.CostKnown {
			r.UnknownCostReceipts++
		}
	}
	for _, vs := range byDevice {
		sort.Slice(vs, func(i, j int) bool { return vs[i].Start < vs[j].Start })
		for i := 1; i < len(vs); i++ {
			if vs[i].Start < vs[i-1].End {
				return fail()
			}
		}
	}
	r.DeviceCount = len(byDevice)
	r.UniqueReceipts = len(seen)
	r.MissingReceipts = len(er) - len(seen)
	r.GPUComplete = len(er) > 0 && r.MissingReceipts == 0
	r.CostComplete = r.GPUComplete && r.UnknownCostReceipts == 0
	sa := map[string]KILDAPDA04Asset{}
	assetContent := map[string]string{}
	for _, a := range assets {
		if !ea[a.ID] || !KILDAPDA04DigestOK(a.SourceID) || !KILDAPDA04DigestOK(a.SourceHash) || !KILDAPDA04DigestOK(a.GradeVersion) || a.BatchID != b.BatchID || a.InputManifest != b.InputManifest || a.OutputManifest != b.OutputManifest {
			return fail()
		}
		if _, ok := r.GradeBreakdown[a.Grade]; !ok {
			return fail()
		}
		switch a.ValidationStatus {
		case "validated", "invalid", "failed", "unknown":
		default:
			return fail()
		}
		if old, ok := sa[a.ID]; ok {
			if old != a {
				return fail()
			}
			r.DuplicateAssets++
			continue
		}
		if a.SourceHash == b.InputManifest || a.SourceHash == b.OutputManifest || assetContent[a.SourceHash] != "" {
			return fail()
		}
		assetContent[a.SourceHash] = a.ID
		sa[a.ID] = a
		r.CandidateCount++
		r.GradeBreakdown[a.Grade]++
		switch a.ValidationStatus {
		case "invalid":
			r.InvalidCount++
		case "failed":
			r.FailedCount++
		case "unknown":
			r.UnknownCount++
		}
		if a.Accepted {
			r.AssertedAcceptedCount++
		}
		signed := a.ReviewerID != "" || a.Signature != [ed25519.SignatureSize]byte{}
		if signed {
			key, ok := pins[a.ReviewerID]
			if !ok || a.ReviewerID == a.SourceID || !ed25519.Verify(key, KILDAPDA04AcceptanceMessage(a), a.Signature[:]) {
				return fail()
			}
		}
		// Only S/A eligible for this conservative accepted-evidence accounting.
		if a.Accepted && a.ValidationStatus == "validated" && (a.Grade == "S" || a.Grade == "A") && signed {
			r.AcceptedCount++
		} else if a.Accepted {
			r.UnverifiedAcceptedCount++
		}
	}
	r.MissingAssets = len(ea) - len(sa)
	if r.MissingAssets == 0 && r.GPUComplete {
		r.AcceptedPerGPUHour = KILDAPDA04RatioOf(int64(r.AcceptedCount), 3600, r.MeasuredDeviceSeconds)
	}
	if r.MissingAssets == 0 && r.CostComplete {
		scale := int64(1)
		for i := 0; i < b.CostScale; i++ {
			scale *= 10
		}
		r.AcceptedPerCostUnit = KILDAPDA04RatioOf(int64(r.AcceptedCount), scale, r.MeasuredCostAtoms)
	}

	// Canonical frozen plan and complete observed unique member cohorts,
	// not just aggregates. Caller manifest references remain unverified.
	plan := b
	plan.ExpectedReceiptIDs = append([]string(nil), b.ExpectedReceiptIDs...)
	plan.ExpectedAssetIDs = append([]string(nil), b.ExpectedAssetIDs...)
	sort.Strings(plan.ExpectedReceiptIDs)
	sort.Strings(plan.ExpectedAssetIDs)
	r.BatchSHA = KILDAPDA04CanonicalDigest("DA04/batch/v2", plan)
	rs := make([]KILDAPDA04Receipt, 0, len(seen))
	for _, v := range seen {
		rs = append(rs, v)
	}
	as := make([]KILDAPDA04Asset, 0, len(sa))
	for _, v := range sa {
		as = append(as, v)
	}
	sort.Slice(rs, func(i, j int) bool { return rs[i].ID < rs[j].ID })
	sort.Slice(as, func(i, j int) bool { return as[i].ID < as[j].ID })
	r.ReceiptCohortSHA = KILDAPDA04CanonicalDigest("DA04/receipts/v2", struct {
		BatchSHA string
		Members  []KILDAPDA04Receipt
	}{r.BatchSHA, rs})
	r.AssetCohortSHA = KILDAPDA04CanonicalDigest("DA04/assets/v2", struct {
		BatchSHA string
		Members  []KILDAPDA04Asset
	}{r.BatchSHA, as})
	r.ReportSHA = KILDAPDA04CanonicalDigest("DA04/report/v2", r)
	return r, nil
}

// KILDAPDA04ReviewerPinOK rejects noncanonical compressed y and every
// small-order Edwards25519 point (orders 1,2,4,8); the sign bit does not
// change the order. The five canonical y values below are 0, 1, -1 and the
// two order-eight y roots. For order eight, doubling gives y'=0, hence
// d*y^4+2*y^2-1=0 modulo p=2^255-19, d=-121665/121666.
// This is a pin filter, not a replacement for crypto/ed25519 verification,
// a prime-subgroup membership test or proof of reviewer identity.
func KILDAPDA04ReviewerPinOK(k ed25519.PublicKey) bool {
	if len(k) != ed25519.PublicKeySize {
		return false
	}
	var y [32]byte
	copy(y[:], k)
	y[31] &= 127
	// Reject canonical-field overflow (little-endian y>=2^255-19).
	if y[31] == 127 && y[0] >= 237 {
		high := true
		for i := 1; i < 31; i++ {
			if y[i] != 255 {
				high = false
				break
			}
		}
		if high {
			return false
		}
	}
	switch hex.EncodeToString(y[:]) {
	case "0000000000000000000000000000000000000000000000000000000000000000",
		"0100000000000000000000000000000000000000000000000000000000000000",
		"ecffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f",
		"26e8958fc2b227b045c3f489f2ef98f0d5dfac05d3c63339b13802886d53fc05",
		"c7176a703d4dd84fba3c0b760d10670f2a2053fa2c39ccc64ec7fd7792ac037a":
		return false
	}
	return true
}
