package historical

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func KILDAPDA03Fixture(t *testing.T) (*KILDAPDA03Store, KILDAPDA03Metadata, ed25519.PrivateKey, string) {
	t.Helper()
	m := KILDAPDA03Metadata{WorkflowKind: "experiment", SourceClass: "synthetic", SourceID: KILDAPDA03Digest([]byte("source")), RecordID: KILDAPDA03Digest([]byte("sample")), Version: KILDAPDA03Digest([]byte("version")), SourceRecordHash: KILDAPDA03Digest([]byte("content")), Event: "run", Attempt: "success", EventAt: 10, AvailableAt: 20, Cutoff: 30}
	k := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{7}, ed25519.SeedSize))
	pub := k.Public().(ed25519.PublicKey)
	id := KILDAPDA03Digest(pub)
	s, e := KILDAPDA03NewStore([]string{m.SourceID}, map[string]ed25519.PublicKey{id: pub})
	if e != nil {
		t.Fatal(e)
	}
	return s, m, k, id
}
func TestKILDAPDA03DeterministicCapture(t *testing.T) {
	s, m, _, _ := KILDAPDA03Fixture(t)
	r, e := s.KILDAPDA03Capture(m, nil)
	if e != nil || r.ID == "" || r.EvidenceStatus != "UNKNOWN" || r.ActualWorkflowVerified {
		t.Fatal(r, e)
	}
	r2, e := s.KILDAPDA03Capture(m, nil)
	if e != nil || r2 != r {
		t.Fatal(r2, e)
	}
	s2, _, _, _ := KILDAPDA03Fixture(t)
	r2, e = s2.KILDAPDA03Capture(m, nil)
	if e != nil || r2 != r {
		t.Fatal(r2, e)
	}
	changed := m
	changed.SourceClass = "real"
	if _, e = s.KILDAPDA03Capture(changed, nil); e == nil {
		t.Fatal("conflicting source class")
	}
	changed = m
	changed.SourceRecordHash = KILDAPDA03Digest([]byte("changed"))
	if _, e = s.KILDAPDA03Capture(changed, nil); e == nil {
		t.Fatal("conflicting content")
	}
	r.Metadata.RecordID = "mutation"
	r2, e = s.KILDAPDA03Capture(m, nil)
	if e != nil || r2.Metadata != m {
		t.Fatal(r2, e)
	}
	for i, kind := range []string{"backtest", "failed_attempt", "engineering_decision", "tool_observation"} {
		n := m
		n.WorkflowKind = kind
		n.RecordID = KILDAPDA03Digest([]byte{byte(i)})
		if kind == "failed_attempt" {
			n.Attempt = "failed"
		}
		r, e := s.KILDAPDA03Capture(n, nil)
		if e != nil || r.Metadata.Attempt != n.Attempt {
			t.Fatal(r, e)
		}
	}
}
func TestKILDAPDA03EvidenceSeparation(t *testing.T) {
	s, m, k, id := KILDAPDA03Fixture(t)
	m.SourceClass = "real"
	m.ProvenanceAsserted = true
	r, e := s.KILDAPDA03Capture(m, nil)
	if e != nil || r.EvidenceStatus != "UNKNOWN" || r.ActualWorkflowVerified {
		t.Fatal(r, e)
	}
	s, _, _, _ = KILDAPDA03Fixture(t)
	sig := ed25519.Sign(k, KILDAPDA03ReceiptMessage(m))
	rec := &KILDAPDA03Receipt{ReviewerID: id, Signature: sig}
	r, e = s.KILDAPDA03Capture(m, rec)
	if e != nil || r.EvidenceStatus != "REAL_ASSERTION_PINNED_SIGNATURE_MATCH" || r.ActualWorkflowVerified || r.ReceiptHash == "" {
		t.Fatal(r, e)
	}
	m.SourceRecordHash = KILDAPDA03Digest([]byte("different"))
	if _, e = s.KILDAPDA03Capture(m, rec); e == nil {
		t.Fatal("wrong binding")
	}
	s, m, k, id = KILDAPDA03Fixture(t)
	m.ProvenanceAsserted = true
	rec = &KILDAPDA03Receipt{id, ed25519.Sign(k, KILDAPDA03ReceiptMessage(m))}
	r, e = s.KILDAPDA03Capture(m, rec)
	if e != nil || r.EvidenceStatus != "NONREAL_PINNED_SIGNATURE_MATCH" || r.ActualWorkflowVerified {
		t.Fatal(r, e)
	}
	rec.Signature[0] ^= 1
	if _, e = s.KILDAPDA03Capture(m, rec); e == nil {
		t.Fatal("forged signature")
	}
}
func TestKILDAPDA03StrictInvalidAndDecode(t *testing.T) {
	for name, mut := range map[string]func(*KILDAPDA03Metadata){"unknownkind": func(m *KILDAPDA03Metadata) { m.WorkflowKind = "other" }, "script": func(m *KILDAPDA03Metadata) { m.Event = "<script>" }, "secret": func(m *KILDAPDA03Metadata) { m.Rights = "password=foo" }, "unsafe version": func(m *KILDAPDA03Metadata) { m.Version = "v|2" }, "unknown source": func(m *KILDAPDA03Metadata) { m.SourceID = KILDAPDA03Digest([]byte("rogue")) }, "reverse time": func(m *KILDAPDA03Metadata) { m.EventAt = 21 }, "future": func(m *KILDAPDA03Metadata) { m.AvailableAt = 31 }, "missing": func(m *KILDAPDA03Metadata) { m.SourceRecordHash = "" }, "oversize": func(m *KILDAPDA03Metadata) { m.Lineage = strings.Repeat("a", 4096) }} {
		t.Run(name, func(t *testing.T) {
			s, m, _, _ := KILDAPDA03Fixture(t)
			mut(&m)
			r, e := s.KILDAPDA03Capture(m, nil)
			if e == nil || r.ID != "" {
				t.Fatal(r, e)
			}
		})
	}
	_, m, _, _ := KILDAPDA03Fixture(t)
	b, _ := json.Marshal(m)
	decoded, e := KILDAPDA03Decode(b)
	if e != nil || !reflect.DeepEqual(m, decoded) {
		t.Fatal(decoded, e)
	}
	for _, data := range []string{string(b[:len(b)-1]) + "," + "\"rawLog\":\"SECRET\"}", string(b[:len(b)-1]) + "," + "\"Event\":\"run\"}", string(b) + " {}", strings.Replace(string(b), "\"Event\":\"run\"", "\"Event\":null", 1), strings.Repeat(" ", 5000)} {
		if _, e = KILDAPDA03Decode([]byte(data)); e == nil {
			t.Fatal("accepted unknown/duplicate/null or oversized envelope")
		}
	}
}
