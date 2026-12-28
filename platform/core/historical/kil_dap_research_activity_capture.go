package historical

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"sync"
)

// KILDAPDA03Metadata is an offline allowlist, not a log or free-text parser.
// IDs, version, lineage and rights references are nonzero SHA-256 digests;
// the caller is responsible for pre-sanitizing and hashing underlying material.
type KILDAPDA03Metadata struct {
	WorkflowKind                                  string
	SourceClass                                   string
	SourceID, RecordID, Version, SourceRecordHash string
	Event, Attempt                                string
	EventAt, AvailableAt, Cutoff                  int64 // UTC Unix milliseconds
	Lineage, Rights                               string
	ProvenanceAsserted                            bool
}
type KILDAPDA03Receipt struct {
	ReviewerID string // SHA-256 of caller-pinned reviewer public key
	Signature  []byte // covers complete canonical metadata, never copied into output
}
type KILDAPDA03Record struct {
	ID                      string
	Metadata                KILDAPDA03Metadata
	EvidenceStatus          string
	ReviewerID, ReceiptHash string
	ActualWorkflowVerified  bool // always false: real integration is outside this adapter
}

const KILDAPDA03Limit = 10000

type KILDAPDA03Key struct{ SourceID, RecordID, Version string }
type KILDAPDA03Store struct {
	mu        sync.Mutex
	sources   map[string]bool
	reviewers map[string]ed25519.PublicKey
	records   map[KILDAPDA03Key]KILDAPDA03Record
}

func KILDAPDA03DigestOK(v string) bool {
	if len(v) != 64 {
		return false
	}
	b, e := hex.DecodeString(v)
	return e == nil && hex.EncodeToString(b) == v && v != "0000000000000000000000000000000000000000000000000000000000000000"
}
func KILDAPDA03Digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func KILDAPDA03NewStore(sources []string, reviewers map[string]ed25519.PublicKey) (*KILDAPDA03Store, error) {
	if len(sources) == 0 || len(sources) > KILDAPDA03Limit || len(reviewers) > KILDAPDA03Limit {
		return nil, errors.New("INVALID trust configuration")
	}
	s := &KILDAPDA03Store{sources: make(map[string]bool), reviewers: make(map[string]ed25519.PublicKey), records: make(map[KILDAPDA03Key]KILDAPDA03Record)}
	for _, v := range sources {
		if !KILDAPDA03DigestOK(v) || s.sources[v] {
			return nil, errors.New("INVALID source allowlist")
		}
		s.sources[v] = true
	}
	for id, k := range reviewers {
		if !KILDAPDA03ReviewerPinOK(k) || id != KILDAPDA03Digest(k) || s.sources[id] {
			return nil, errors.New("INVALID independent reviewer pin")
		}
		s.reviewers[id] = append(ed25519.PublicKey(nil), k...)
	}
	return s, nil
}

// KILDAPDA03Decode rejects unknown and duplicate keys before typed decoding.
// Raw data is not stored, returned or interpreted. The size cap bounds parsing.
func KILDAPDA03Decode(raw []byte) (KILDAPDA03Metadata, error) {
	fail := func() (KILDAPDA03Metadata, error) {
		return KILDAPDA03Metadata{}, errors.New("INVALID metadata envelope")
	}
	if len(raw) == 0 || len(raw) > 4096 {
		return fail()
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, e := dec.Token()
	if e != nil || tok != json.Delim('{') {
		return fail()
	}
	seen := map[string]bool{}
	allow := map[string]bool{"WorkflowKind": true, "SourceClass": true, "SourceID": true, "RecordID": true, "Version": true, "SourceRecordHash": true, "Event": true, "Attempt": true, "EventAt": true, "AvailableAt": true, "Cutoff": true, "Lineage": true, "Rights": true, "ProvenanceAsserted": true}
	for dec.More() {
		tok, e = dec.Token()
		key, ok := tok.(string)
		if e != nil || !ok || !allow[key] || seen[key] {
			return fail()
		}
		seen[key] = true
		var v json.RawMessage
		if dec.Decode(&v) != nil || bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return fail()
		}
	}
	if _, e = dec.Token(); e != nil {
		return fail()
	}
	var trailing json.RawMessage
	if dec.Decode(&trailing) != io.EOF {
		return fail()
	}
	var md KILDAPDA03Metadata
	if json.Unmarshal(raw, &md) != nil || !KILDAPDA03Valid(md) {
		return fail()
	}
	return md, nil
}
func KILDAPDA03Valid(m KILDAPDA03Metadata) bool {
	switch m.WorkflowKind {
	case "experiment", "backtest", "failed_attempt", "engineering_decision", "tool_observation":
	default:
		return false
	}
	switch m.SourceClass {
	case "real", "simulation", "synthetic":
	default:
		return false
	}
	switch m.Event {
	case "run", "decision", "observation":
	default:
		return false
	}
	switch m.Attempt {
	case "success", "failed", "unknown":
	default:
		return false
	}
	if m.WorkflowKind == "failed_attempt" && m.Attempt != "failed" {
		return false
	}
	for _, v := range []string{m.SourceID, m.RecordID, m.Version, m.SourceRecordHash} {
		if !KILDAPDA03DigestOK(v) {
			return false
		}
	}
	for _, v := range []string{m.Lineage, m.Rights} {
		if v != "" && !KILDAPDA03DigestOK(v) {
			return false
		}
	}
	return m.EventAt > 0 && m.EventAt <= m.AvailableAt && m.AvailableAt <= m.Cutoff
}
func KILDAPDA03ReceiptMessage(m KILDAPDA03Metadata) []byte {
	b, _ := json.Marshal(m)
	return append([]byte("KILDAPDA03/metadata/v1\x00"), b...)
}

// Capture uses isolated bounded caller-owned state, no global map or clock.
// A caller assertion never confers verified evidence. A valid signature only
// demonstrates a match to the supplied reviewer pin, not a verified real workflow.
func (s *KILDAPDA03Store) KILDAPDA03Capture(m KILDAPDA03Metadata, receipt *KILDAPDA03Receipt) (KILDAPDA03Record, error) {
	fail := func() (KILDAPDA03Record, error) {
		return KILDAPDA03Record{}, errors.New("INVALID or conflicting capture")
	}
	if s == nil || !KILDAPDA03Valid(m) || !s.sources[m.SourceID] {
		return fail()
	}
	r := KILDAPDA03Record{ID: KILDAPDA03Digest(KILDAPDA03ReceiptMessage(m)), Metadata: m, EvidenceStatus: "UNKNOWN"}
	if receipt != nil {
		key, ok := s.reviewers[receipt.ReviewerID]
		if !ok || receipt.ReviewerID == m.SourceID || len(receipt.Signature) != ed25519.SignatureSize || !ed25519.Verify(key, KILDAPDA03ReceiptMessage(m), receipt.Signature) {
			return fail()
		}
		r.ReviewerID = receipt.ReviewerID
		r.ReceiptHash = KILDAPDA03Digest(receipt.Signature)
		if m.SourceClass == "real" {
			r.EvidenceStatus = "REAL_ASSERTION_PINNED_SIGNATURE_MATCH"
		} else {
			r.EvidenceStatus = "NONREAL_PINNED_SIGNATURE_MATCH"
		}
	}
	k := KILDAPDA03Key{m.SourceID, m.RecordID, m.Version}
	s.mu.Lock()
	defer s.mu.Unlock()
	if old, ok := s.records[k]; ok {
		if old != r {
			return fail()
		}
		return old, nil
	}
	if len(s.records) >= KILDAPDA03Limit {
		return fail()
	}
	s.records[k] = r
	return r, nil
}

// KILDAPDA03ReviewerPinOK rejects noncanonical compressed y and every
// small-order Edwards25519 point (orders 1,2,4,8); the sign bit does not
// change the order. The five canonical y values below are 0, 1, -1 and the
// two order-eight y roots. For order eight, doubling gives y'=0, hence
// d*y^4+2*y^2-1=0 modulo p=2^255-19, d=-121665/121666.
// This is a pin filter, not a replacement for crypto/ed25519 verification,
// a prime-subgroup membership test or proof of reviewer identity.
func KILDAPDA03ReviewerPinOK(k ed25519.PublicKey) bool {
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
