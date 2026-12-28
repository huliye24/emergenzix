package historical

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
)

const KILRDAPRD01Prefix = "KILRDAPRD01"
const KILRDAPRD01AllowUseDA03Receipt uint32 = 1
const KILRDAPRD01MaxReferences = 1024
const KILRDAPRD01MaxContent = 1 << 20
const KILRDAPRD01MaxBytes = 8 << 20

type KILRDAPRD01Grade int

const (
	KILRDAPRD01GradePositive KILRDAPRD01Grade = 1
	KILRDAPRD01GradeNegative KILRDAPRD01Grade = 2
)

// Envelope is a canonical immutable reference value, not itself bytes or
// permission. Exported fields are verified against ReferenceSHA when used.
type KILRDAPRD01AssetReferenceEnvelope struct {
	URL, Revision, KILRDAPRD01Digest                                                        string // URL is a synthetic identifier only, never an endpoint/path
	KILRDAPRD01Grade                                                                        KILRDAPRD01Grade
	AllowUse                                                                                uint32
	Cutoff                                                                                  time.Time
	AssetID, Schema, SourceID, SourceVersion, Partition, ReceiptSHA, GrantSHA, ReferenceSHA string
	AvailableAt                                                                             time.Time
	Size                                                                                    int
}
type KILRDAPRD01Spec struct {
	AssetID, Revision, Schema, SourceID, SourceVersion, Partition string
	Grade                                                         KILRDAPRD01Grade
	AvailableAt, Cutoff                                           time.Time
}

// Grant is a synthetic caller-provided structural projection of the DA03
// receipt, not independently verified real rights. Both receipt identity and
// exact grant projection are pinned to the envelope.
type KILRDAPRD01Grant struct {
	SourceID, SourceVersion, ReceiptSHA, Partition, Status, Classification string
	AvailableAt, ExpiresAt                                                 time.Time
	AllowedOperations, DeniedOperations                                    []string
	Sensitive                                                              bool
}
type KILRDAPRD01Request struct {
	AssetID, Revision, Schema, ReferenceSHA, Partition, Operation, ModelContext string
	Cutoff                                                                      time.Time
}

func KILRDAPRD01ID(s string) bool {
	if len(s) == 0 || len(s) > 128 || strings.EqualFold(s, "unknown") {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
			return false
		}
	}
	return s != "." && s != ".."
}
func KILRDAPRD01SHA(s string) bool {
	if len(s) != 64 || strings.Trim(s, "0") == "" {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func KILRDAPRD01UTC(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Year() >= 1970 && t.Year() <= 9999
}
func KILRDAPRD01Hash(raw []byte) string { h := sha256.Sum256(raw); return hex.EncodeToString(h[:]) }
func KILRDAPRD01Canonical(v any) string {
	b, e := json.Marshal(v)
	if e != nil {
		return ""
	}
	return KILRDAPRD01Hash(b)
}
func KILRDAPRD01Opcode(s string) bool {
	switch s {
	case "ingest", "train", "archive", "external_share":
		return true
	}
	return false
}
func KILRDAPRD01GrantHash(g KILRDAPRD01Grant) string {
	if !KILRDAPRD01ID(g.SourceID) || !KILRDAPRD01ID(g.SourceVersion) || !KILRDAPRD01SHA(g.ReceiptSHA) || g.Partition != "SYNTHETIC_METADATA" || g.Status != "STRUCTURAL_METADATA_ONLY" || g.Classification != "public" || g.Sensitive || !KILRDAPRD01UTC(g.AvailableAt) || !KILRDAPRD01UTC(g.ExpiresAt) || !g.ExpiresAt.After(g.AvailableAt) || len(g.AllowedOperations) == 0 || len(g.AllowedOperations) > 4 || len(g.DeniedOperations) > 4 {
		return ""
	}
	seen := map[string]bool{}
	for _, o := range g.AllowedOperations {
		if !KILRDAPRD01Opcode(o) || seen[o] {
			return ""
		}
		seen[o] = true
	}
	denied := map[string]bool{}
	for _, o := range g.DeniedOperations {
		if !KILRDAPRD01Opcode(o) || denied[o] {
			return ""
		}
		denied[o] = true
	}
	g.AllowedOperations = append([]string{}, g.AllowedOperations...)
	sort.Strings(g.AllowedOperations)
	g.DeniedOperations = append([]string{}, g.DeniedOperations...)
	sort.Strings(g.DeniedOperations)
	return KILRDAPRD01Canonical(struct {
		Schema string
		Grant  KILRDAPRD01Grant
	}{"rd01-grant-v1", g})
}
func KILRDAPRD01GradeValid(g KILRDAPRD01Grade) bool {
	return g == KILRDAPRD01GradePositive || g == KILRDAPRD01GradeNegative
}
func KILRDAPRD01EnvelopeHash(e KILRDAPRD01AssetReferenceEnvelope) string {
	e.ReferenceSHA = ""
	return KILRDAPRD01Canonical(struct {
		Schema   string
		Envelope KILRDAPRD01AssetReferenceEnvelope
	}{"rd01-envelope-v1", e})
}
func KILRDAPRD01EnvelopeValid(e *KILRDAPRD01AssetReferenceEnvelope) bool {
	return e != nil && e.Partition == "SYNTHETIC" && KILRDAPRD01ID(e.AssetID) && e.URL == "synthetic:"+e.AssetID && KILRDAPRD01ID(e.Revision) && KILRDAPRD01ID(e.Schema) && KILRDAPRD01ID(e.SourceID) && KILRDAPRD01ID(e.SourceVersion) && KILRDAPRD01GradeValid(e.KILRDAPRD01Grade) && e.AllowUse == KILRDAPRD01AllowUseDA03Receipt && KILRDAPRD01UTC(e.AvailableAt) && KILRDAPRD01UTC(e.Cutoff) && !e.AvailableAt.After(e.Cutoff) && e.Size >= 0 && e.Size <= KILRDAPRD01MaxContent && KILRDAPRD01SHA(e.KILRDAPRD01Digest) && KILRDAPRD01SHA(e.ReceiptSHA) && KILRDAPRD01SHA(e.GrantSHA) && KILRDAPRD01SHA(e.ReferenceSHA) && KILRDAPRD01EnvelopeHash(*e) == e.ReferenceSHA
}
func KILRDAPRD01GrantMatches(e *KILRDAPRD01AssetReferenceEnvelope, g KILRDAPRD01Grant) bool {
	return KILRDAPRD01EnvelopeValid(e) && KILRDAPRD01GrantHash(g) == e.GrantSHA && g.ReceiptSHA == e.ReceiptSHA && g.SourceID == e.SourceID && g.SourceVersion == e.SourceVersion && !g.AvailableAt.After(e.Cutoff) && g.ExpiresAt.After(e.Cutoff)
}

// Legacy signature lacks schema and exact DA03 evidence/cutoff context.
// It can create a synthetic hash-only pointer, never resolve/admit data.
func NewKILRDAPRD01AssetReferenceEnvelope(url, rev string, content []byte, grade KILRDAPRD01Grade, allowUse uint32, cutoff time.Time) (*KILRDAPRD01AssetReferenceEnvelope, error) {
	if !strings.HasPrefix(url, "synthetic:") || !KILRDAPRD01ID(strings.TrimPrefix(url, "synthetic:")) || !KILRDAPRD01ID(rev) || len(content) > KILRDAPRD01MaxContent || !KILRDAPRD01GradeValid(grade) || allowUse != KILRDAPRD01AllowUseDA03Receipt || !KILRDAPRD01UTC(cutoff) {
		return nil, errors.New("INVALID: synthetic pointer only")
	}
	return &KILRDAPRD01AssetReferenceEnvelope{URL: url, Revision: rev, KILRDAPRD01Digest: KILRDAPRD01Hash(content), KILRDAPRD01Grade: grade, AllowUse: allowUse, Cutoff: cutoff, Size: len(content)}, nil
}
func KILRDAPRD01NewSyntheticReference(spec KILRDAPRD01Spec, content []byte, grant KILRDAPRD01Grant) (*KILRDAPRD01AssetReferenceEnvelope, error) {
	if len(content) > KILRDAPRD01MaxContent || !KILRDAPRD01ID(spec.AssetID) || !KILRDAPRD01ID(spec.Revision) || !KILRDAPRD01ID(spec.Schema) || !KILRDAPRD01ID(spec.SourceID) || !KILRDAPRD01ID(spec.SourceVersion) || spec.Partition != "SYNTHETIC" || !KILRDAPRD01UTC(spec.AvailableAt) || !KILRDAPRD01UTC(spec.Cutoff) || !KILRDAPRD01GradeValid(spec.Grade) {
		return nil, errors.New("INVALID: bounded synthetic spec")
	}
	gh := KILRDAPRD01GrantHash(grant)
	if gh == "" {
		return nil, errors.New("HOLD: invalid synthetic grant")
	}
	e := &KILRDAPRD01AssetReferenceEnvelope{URL: "synthetic:" + spec.AssetID, AssetID: spec.AssetID, Revision: spec.Revision, Schema: spec.Schema, SourceID: spec.SourceID, SourceVersion: spec.SourceVersion, Partition: spec.Partition, KILRDAPRD01Digest: KILRDAPRD01Hash(content), KILRDAPRD01Grade: spec.Grade, AllowUse: KILRDAPRD01AllowUseDA03Receipt, Cutoff: spec.Cutoff, AvailableAt: spec.AvailableAt, ReceiptSHA: grant.ReceiptSHA, GrantSHA: gh, Size: len(content)}
	e.ReferenceSHA = KILRDAPRD01EnvelopeHash(*e)
	if !KILRDAPRD01GrantMatches(e, grant) {
		return nil, errors.New("HOLD: invalid or unavailable synthetic grant/reference")
	}
	return e, nil
}

// Validate checks bytes only, not rights. It never performs data access.
func (e *KILRDAPRD01AssetReferenceEnvelope) Validate(content []byte) error {
	if e == nil || len(content) > KILRDAPRD01MaxContent || len(content) != e.Size || !KILRDAPRD01SHA(e.KILRDAPRD01Digest) || KILRDAPRD01Hash(content) != e.KILRDAPRD01Digest {
		return errors.New("INVALID: content mismatch")
	}
	if e.ReferenceSHA != "" && !KILRDAPRD01EnvelopeValid(e) {
		return errors.New("INVALID: envelope mismatch")
	}
	return nil
}
func (e *KILRDAPRD01AssetReferenceEnvelope) Equal(other *KILRDAPRD01AssetReferenceEnvelope) bool {
	if e == nil || other == nil {
		return false
	}
	if e.ReferenceSHA == "" && other.ReferenceSHA == "" {
		return *e == *other
	}
	return KILRDAPRD01EnvelopeValid(e) && KILRDAPRD01EnvelopeValid(other) && e.ReferenceSHA == other.ReferenceSHA
}

type KILRDAPRD01Stored struct {
	Envelope KILRDAPRD01AssetReferenceEnvelope
	Content  []byte
}
type KILRDAPRD01VersionIdentity struct {
	Schema, SourceID, SourceVersion, Digest string
	Size                                    int
}
type InMemoryKILRDAPRD01Resolver struct {
	mu                sync.Mutex
	grantByReceipt    map[string]string
	conflictedReceipt map[string]bool
	store             map[string]KILRDAPRD01Stored
	versions          map[[2]string]KILRDAPRD01VersionIdentity
	bytes             int
}

func NewInMemoryKILRDAPRD01Resolver() *InMemoryKILRDAPRD01Resolver {
	return &InMemoryKILRDAPRD01Resolver{store: map[string]KILRDAPRD01Stored{}, versions: map[[2]string]KILRDAPRD01VersionIdentity{}, grantByReceipt: map[string]string{}, conflictedReceipt: map[string]bool{}}
}

// Legacy API has no grant and cannot admit bytes or resolve them.
func (r *InMemoryKILRDAPRD01Resolver) Add(_ *KILRDAPRD01AssetReferenceEnvelope, _ []byte) error {
	return errors.New("HOLD: explicit synthetic grant required")
}
func (r *InMemoryKILRDAPRD01Resolver) Resolve(_ context.Context, _ *KILRDAPRD01AssetReferenceEnvelope) ([]byte, error) {
	return nil, errors.New("HOLD: explicit synthetic context required")
}

// Receipt consistency is checked only for coherent bounded synthetic
// envelope/grant pairs. A contradiction irreversibly quarantines the receipt
// for this resolver's lifetime, not just the competing reference.
// Caller holds mu so admission and resolution cannot race this decision.
func (r *InMemoryKILRDAPRD01Resolver) kilrdaprd01ReceiptConflict(e *KILRDAPRD01AssetReferenceEnvelope) bool {
	if r.conflictedReceipt[e.ReceiptSHA] {
		return true
	}
	if prior, ok := r.grantByReceipt[e.ReceiptSHA]; ok && prior != e.GrantSHA {
		if r.conflictedReceipt == nil {
			r.conflictedReceipt = map[string]bool{}
		}
		r.conflictedReceipt[e.ReceiptSHA] = true
		return true
	}
	return false
}
func (r *InMemoryKILRDAPRD01Resolver) KILRDAPRD01AddSynthetic(e *KILRDAPRD01AssetReferenceEnvelope, content []byte, g KILRDAPRD01Grant) error {
	if r == nil || !KILRDAPRD01GrantMatches(e, g) || e.Validate(content) != nil {
		return errors.New("HOLD: invalid synthetic admission")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.kilrdaprd01ReceiptConflict(e) {
		return errors.New("HOLD: conflicting synthetic receipt quarantined")
	}
	key := [2]string{e.AssetID, e.Revision}
	v := KILRDAPRD01VersionIdentity{e.Schema, e.SourceID, e.SourceVersion, e.KILRDAPRD01Digest, e.Size}
	if old, ok := r.versions[key]; ok && old != v {
		return errors.New("INVALID: conflicting asset revision")
	}
	if _, ok := r.store[e.ReferenceSHA]; ok {
		return nil
	}
	if len(r.store) >= KILRDAPRD01MaxReferences || len(content) > KILRDAPRD01MaxBytes-r.bytes {
		return errors.New("INVALID: reference storage budget")
	}
	if r.store == nil {
		r.store = map[string]KILRDAPRD01Stored{}
		r.versions = map[[2]string]KILRDAPRD01VersionIdentity{}
	}
	if r.grantByReceipt == nil {
		r.grantByReceipt = map[string]string{}
	}
	r.grantByReceipt[e.ReceiptSHA] = e.GrantSHA
	r.store[e.ReferenceSHA] = KILRDAPRD01Stored{*e, append([]byte(nil), content...)}
	r.versions[key] = v
	r.bytes += len(content)
	return nil
}

// ResolveSynthetic returns only a copy of caller-provided synthetic bytes.
// It performs no file/network/user/credential access or training operation.
func (r *InMemoryKILRDAPRD01Resolver) KILRDAPRD01ResolveSynthetic(ctx context.Context, e *KILRDAPRD01AssetReferenceEnvelope, g KILRDAPRD01Grant, q KILRDAPRD01Request) ([]byte, error) {
	if r == nil || ctx == nil || ctx.Err() != nil || !KILRDAPRD01GrantMatches(e, g) || q.Partition != "SYNTHETIC" || !KILRDAPRD01UTC(q.Cutoff) || !q.Cutoff.Equal(e.Cutoff) || q.AssetID != e.AssetID || q.Revision != e.Revision || q.Schema != e.Schema || q.ReferenceSHA != e.ReferenceSHA || !KILRDAPRD01ID(q.ModelContext) || !KILRDAPRD01Opcode(q.Operation) {
		return nil, errors.New("HOLD: incompatible synthetic context")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if ctx.Err() != nil {
		return nil, errors.New("HOLD: cancelled synthetic context")
	}
	if r.kilrdaprd01ReceiptConflict(e) {
		return nil, errors.New("HOLD: conflicting synthetic receipt quarantined")
	}
	if r.grantByReceipt[e.ReceiptSHA] != e.GrantSHA {
		return nil, errors.New("UNKNOWN: unresolved synthetic receipt")
	}
	for _, o := range g.DeniedOperations {
		if o == q.Operation {
			return nil, errors.New("HOLD: operation explicitly denied")
		}
	}
	allowed := false
	for _, o := range g.AllowedOperations {
		if o == q.Operation {
			allowed = true
		}
	}
	if !allowed {
		return nil, errors.New("HOLD: requested operation absent from frozen synthetic grant")
	}
	stored, ok := r.store[e.ReferenceSHA]
	if !ok {
		return nil, errors.New("UNKNOWN: unresolved synthetic reference")
	}
	if !stored.Envelope.Equal(e) || stored.Envelope.Validate(stored.Content) != nil {
		return nil, errors.New("INVALID: stored reference mismatch")
	}
	return append([]byte(nil), stored.Content...), nil
}
