package historical

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"sort"
	"strings"
	"sync"
)

// KILDNEDN10 is an in-memory synthetic evidence contract, not an actual store.
// Authority public keys and scopes are frozen caller inputs; this contract
// checks signed evidence binding but cannot authenticate real-world reviewers,
// ownership, rights, source quality, or authorize actual training/retrieval.
const (
	KILDNEDN10GradeS           = 'S'
	KILDNEDN10GradeA           = 'A'
	KILDNEDN10GradeB           = 'B'
	KILDNEDN10GradeC           = 'C'
	KILDNEDN10GradeD           = 'D'
	KILDNEDN10ReasonLabel      = "LABEL_ERROR"
	KILDNEDN10ReasonProcessing = "PROCESSING_ERROR"
	KILDNEDN10ReasonDuplicate  = "DUPLICATE"
	KILDNEDN10ReasonFalse      = "FALSE_REPORT"
	KILDNEDN10ReasonAccusation = "UNRESOLVED_ACCUSATION"
	KILDNEDN10ReasonUnknown    = "UNKNOWN_PROVENANCE"
	KILDNEDN10ReasonPermanent  = "PERMANENT_UNVERIFIED_SOURCE"
	KILDNEDN10ReasonNegative   = "VALID_NEGATIVE"
	KILDNEDN10ReasonCorrection = "CORRECTION"
	KILDNEDN10StateQuarantine  = "HOLD_QUARANTINE"
	KILDNEDN10StateRetained    = "HOLD_RETAINED"
	KILDNEDN10StateResearch    = "RESEARCH_NEGATIVE"
	KILDNEDN10StateReleased    = "REVIEWED_RELEASE"
	KILDNEDN10ReviewerRole     = "INDEPENDENT_QUALITY_REVIEWER"
	KILDNEDN10Approval         = "QUALITY_VALIDATED"
	KILDNEDN10MaxRecords       = 1024
	KILDNEDN10MaxAuthorities   = 32
	KILDNEDN10MaxRefs          = 64
	KILDNEDN10MaxVersion       = 1000000
)

// A record binds immutable source identity, content/label digest, scope and
// detection evidence. Corrected content/label gets a new digest and version.
type KILDNEDN10Record struct {
	KILDNEDN10ID, KILDNEDN10SourceID, KILDNEDN10ContentSHA256 string
	KILDNEDN10Version                                         int
	KILDNEDN10Grade                                           rune
	KILDNEDN10Reason, KILDNEDN10CanonicalID                   string
	KILDNEDN10Evidence, KILDNEDN10Tasks, KILDNEDN10Corpora    []string
}

// KILDNEDN10Authority permits only independent review of its frozen scope.
type KILDNEDN10Authority struct {
	KILDNEDN10ReviewerID, KILDNEDN10SourceID, KILDNEDN10Role string
	KILDNEDN10PublicKey                                      ed25519.PublicKey
	KILDNEDN10Tasks, KILDNEDN10Corpora                       []string
}

// The authorizing reviewer signs the domain-separated canonical payload,
// binding old/new record hashes (including versions, source, scope, grade),
// the independently produced evidence identity/digest, and exact verdict.
type KILDNEDN10Receipt struct {
	KILDNEDN10ReviewerID, KILDNEDN10OldHash, KILDNEDN10NewHash        string
	KILDNEDN10EvidenceID, KILDNEDN10EvidenceSHA256, KILDNEDN10Verdict string
	KILDNEDN10Signature                                               []byte
}

type KILDNEDN10Entry struct {
	KILDNEDN10Record                                     KILDNEDN10Record
	KILDNEDN10Hash, KILDNEDN10State, KILDNEDN10PriorHash string
	KILDNEDN10Receipt                                    *KILDNEDN10Receipt
	// These flags are current eligibility at lookup time, not historical
	// approval or real permission. Record, hash, prior hash and signed
	// receipt remain historical evidence; re-read before every use.
	KILDNEDN10TrainEligible, KILDNEDN10TrustedRetrieval bool
}

type kildnedn10Key struct {
	kildnedn10ID      string
	kildnedn10Version int
}

type KILDNEDN10ReviewQueue struct {
	kildnedn10Mu          sync.RWMutex
	kildnedn10Items       map[kildnedn10Key]KILDNEDN10Entry
	kildnedn10Latest      map[string]int
	kildnedn10Authorities map[string]KILDNEDN10Authority
	// Separate monotonic revocation from immutable release evidence.
	kildnedn10Revoked map[kildnedn10Key]bool
}

func kildnedn10Token(s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' || c == ':' || c == '/') {
			return false
		}
	}
	return true
}

func kildnedn10Digest(s string) bool {
	if len(s) != 64 || s != strings.ToLower(s) {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func kildnedn10Refs(s []string) ([]string, error) {
	if len(s) == 0 || len(s) > KILDNEDN10MaxRefs {
		return nil, errors.New("INVALID: empty or excessive references")
	}
	out := append([]string(nil), s...)
	for _, x := range out {
		if !kildnedn10Token(x) {
			return nil, errors.New("INVALID: reference")
		}
	}
	sort.Strings(out)
	for i := 1; i < len(out); i++ {
		if out[i] == out[i-1] {
			return nil, errors.New("INVALID: duplicate reference")
		}
	}
	return out, nil
}
func kildnedn10Same(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
func kildnedn10Subset(need, allowed []string) bool {
	for _, x := range need {
		i := sort.SearchStrings(allowed, x)
		if i == len(allowed) || allowed[i] != x {
			return false
		}
	}
	return true
}
func kildnedn10CopyRecord(r KILDNEDN10Record) KILDNEDN10Record {
	r.KILDNEDN10Evidence = append([]string(nil), r.KILDNEDN10Evidence...)
	r.KILDNEDN10Tasks = append([]string(nil), r.KILDNEDN10Tasks...)
	r.KILDNEDN10Corpora = append([]string(nil), r.KILDNEDN10Corpora...)
	return r
}
func kildnedn10CopyEntry(e KILDNEDN10Entry) KILDNEDN10Entry {
	e.KILDNEDN10Record = kildnedn10CopyRecord(e.KILDNEDN10Record)
	if e.KILDNEDN10Receipt != nil {
		r := *e.KILDNEDN10Receipt
		r.KILDNEDN10Signature = append([]byte(nil), r.KILDNEDN10Signature...)
		e.KILDNEDN10Receipt = &r
	}
	return e
}

func KILDNEDN10IsValidGrade(g rune) bool {
	return g == 'S' || g == 'A' || g == 'B' || g == 'C' || g == 'D'
}
func kildnedn10Correctable(reason string) bool {
	switch reason {
	case KILDNEDN10ReasonLabel, KILDNEDN10ReasonProcessing, KILDNEDN10ReasonDuplicate, KILDNEDN10ReasonFalse, KILDNEDN10ReasonAccusation:
		return true
	}
	return false
}

// Constructors normalize set ordering and own all slices. Invalid metadata
// never yields a partial record. Empty identities are UNKNOWN, not accepted.
func KILDNEDN10NewRecord(r KILDNEDN10Record) (KILDNEDN10Record, error) {
	var z KILDNEDN10Record
	if !kildnedn10Token(r.KILDNEDN10ID) || !kildnedn10Token(r.KILDNEDN10SourceID) || !kildnedn10Digest(r.KILDNEDN10ContentSHA256) || r.KILDNEDN10Version <= 0 || r.KILDNEDN10Version > KILDNEDN10MaxVersion || !KILDNEDN10IsValidGrade(r.KILDNEDN10Grade) {
		return z, errors.New("INVALID: record identity/version/content/grade")
	}
	switch r.KILDNEDN10Grade {
	case KILDNEDN10GradeD:
		if !kildnedn10Correctable(r.KILDNEDN10Reason) && r.KILDNEDN10Reason != KILDNEDN10ReasonUnknown && r.KILDNEDN10Reason != KILDNEDN10ReasonPermanent {
			return z, errors.New("INVALID: quarantine reason")
		}
	case KILDNEDN10GradeB:
		if r.KILDNEDN10Reason != KILDNEDN10ReasonCorrection && r.KILDNEDN10Reason != KILDNEDN10ReasonNegative {
			return z, errors.New("INVALID: research reason")
		}
	default:
		if r.KILDNEDN10Reason != KILDNEDN10ReasonCorrection {
			return z, errors.New("INVALID: corrected record reason")
		}
	}
	if r.KILDNEDN10Reason == KILDNEDN10ReasonDuplicate {
		if !kildnedn10Token(r.KILDNEDN10CanonicalID) || r.KILDNEDN10CanonicalID == r.KILDNEDN10ID {
			return z, errors.New("INVALID: duplicate canonical identity")
		}
	} else if r.KILDNEDN10CanonicalID != "" {
		return z, errors.New("INVALID: unexpected canonical identity")
	}
	var err error
	if r.KILDNEDN10Evidence, err = kildnedn10Refs(r.KILDNEDN10Evidence); err != nil {
		return z, err
	}
	if r.KILDNEDN10Tasks, err = kildnedn10Refs(r.KILDNEDN10Tasks); err != nil {
		return z, err
	}
	if r.KILDNEDN10Corpora, err = kildnedn10Refs(r.KILDNEDN10Corpora); err != nil {
		return z, err
	}
	return r, nil
}

// Canonical hash encodes all metadata, including version, scope and evidence,
// with sorted sets; JSON framing prevents field concatenation ambiguities.
func KILDNEDN10RecordHash(r KILDNEDN10Record) (string, error) {
	r, err := KILDNEDN10NewRecord(r)
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(r)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(append([]byte("KILDNEDN10/record/v1\x00"), b...))
	return hex.EncodeToString(h[:]), nil
}

func KILDNEDN10ReceiptPayload(r KILDNEDN10Receipt) ([]byte, error) {
	if !kildnedn10Token(r.KILDNEDN10ReviewerID) || !kildnedn10Token(r.KILDNEDN10EvidenceID) || !kildnedn10Digest(r.KILDNEDN10OldHash) || !kildnedn10Digest(r.KILDNEDN10NewHash) || !kildnedn10Digest(r.KILDNEDN10EvidenceSHA256) || r.KILDNEDN10Verdict != KILDNEDN10Approval {
		return nil, errors.New("INVALID: receipt fields")
	}
	// The signature is not part of the signed payload.
	r.KILDNEDN10Signature = nil
	b, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	return append([]byte("KILDNEDN10/review/v1\x00"), b...), nil
}

// Only public reviewer-key metadata is checked here. Signature operations
// themselves remain solely with crypto/ed25519. The standard library accepts
// a 32-byte public-key slice as a type; the frozen synthetic trust roster
// additionally requires a canonical, nonidentity point in the prime-order
// group generated by Ed25519's base point. The bounded exact arithmetic below
// performs *membership validation only*, on public data, not signing or
// secret-key arithmetic. Cf. RFC 8032 sections 5.1.1 and 5.1.3.
type kildnedn10Point struct {
	kildnedn10X, kildnedn10Y *big.Int
}

func kildnedn10ModProduct(a, b, p *big.Int) *big.Int {
	return new(big.Int).Mod(new(big.Int).Mul(a, b), p)
}

// Complete affine Edwards addition on decoded curve points. Nil on an
// undefined inverse; even an unexpected algebraic failure holds the key.
func kildnedn10PointAdd(a, b kildnedn10Point, p, d *big.Int) (kildnedn10Point, bool) {
	xx := kildnedn10ModProduct(a.kildnedn10X, b.kildnedn10X, p)
	yy := kildnedn10ModProduct(a.kildnedn10Y, b.kildnedn10Y, p)
	cross := kildnedn10ModProduct(d, kildnedn10ModProduct(xx, yy, p), p)
	one := big.NewInt(1)
	dx := new(big.Int).ModInverse(new(big.Int).Add(one, cross), p)
	dy := new(big.Int).ModInverse(new(big.Int).Sub(one, cross), p)
	if dx == nil || dy == nil {
		return kildnedn10Point{}, false
	}
	x := new(big.Int).Add(kildnedn10ModProduct(a.kildnedn10X, b.kildnedn10Y, p),
		kildnedn10ModProduct(a.kildnedn10Y, b.kildnedn10X, p))
	y := new(big.Int).Add(yy, xx)
	return kildnedn10Point{kildnedn10ModProduct(x, dx, p), kildnedn10ModProduct(y, dy, p)}, true
}

func kildnedn10Identity(a kildnedn10Point) bool {
	return a.kildnedn10X.Sign() == 0 && a.kildnedn10Y.Cmp(big.NewInt(1)) == 0
}

func kildnedn10ValidPublicKey(key ed25519.PublicKey) bool {
	if len(key) != ed25519.PublicKeySize {
		return false
	}
	// Decode the fixed-size canonical compressed public point without
	// mutating the caller's key.
	p := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 255), big.NewInt(19))
	dInv := new(big.Int).ModInverse(big.NewInt(121666), p)
	if dInv == nil {
		return false
	}
	d := kildnedn10ModProduct(big.NewInt(-121665), dInv, p)
	var encoded [ed25519.PublicKeySize]byte
	for i := range encoded {
		encoded[len(encoded)-1-i] = key[i]
	}
	sign := uint(encoded[0] >> 7)
	encoded[0] &= 0x7f
	y := new(big.Int).SetBytes(encoded[:])
	if y.Cmp(p) >= 0 {
		return false
	}
	yy := kildnedn10ModProduct(y, y, p)
	den := new(big.Int).Add(kildnedn10ModProduct(d, yy, p), big.NewInt(1))
	inv := new(big.Int).ModInverse(den, p)
	if inv == nil {
		return false
	}
	x2 := kildnedn10ModProduct(new(big.Int).Sub(yy, big.NewInt(1)), inv, p)
	x := new(big.Int).ModSqrt(x2, p)
	if x == nil || (x.Sign() == 0 && sign != 0) {
		return false
	}
	if x.Bit(0) != sign {
		x = new(big.Int).Sub(p, x)
	}
	point := kildnedn10Point{x, y}
	if kildnedn10Identity(point) {
		return false
	}
	// The prime subgroup order is fixed. Exactly the finite bit length of
	// this public constant bounds the additions; input cannot enlarge it.
	tail, ok := new(big.Int).SetString("27742317777372353535851937790883648493", 10)
	if !ok {
		return false
	}
	order := new(big.Int).Add(new(big.Int).Lsh(big.NewInt(1), 252), tail)
	acc := kildnedn10Point{big.NewInt(0), big.NewInt(1)}
	for i := order.BitLen() - 1; i >= 0; i-- {
		acc, ok = kildnedn10PointAdd(acc, acc, p, d)
		if !ok {
			return false
		}
		if order.Bit(i) != 0 {
			acc, ok = kildnedn10PointAdd(acc, point, p, d)
			if !ok {
				return false
			}
		}
	}
	return kildnedn10Identity(acc)
}

func KILDNEDN10NewReviewQueue(auth []KILDNEDN10Authority) (*KILDNEDN10ReviewQueue, error) {
	if len(auth) > KILDNEDN10MaxAuthorities {
		return nil, errors.New("INVALID: authority budget")
	}
	q := &KILDNEDN10ReviewQueue{kildnedn10Items: make(map[kildnedn10Key]KILDNEDN10Entry), kildnedn10Latest: make(map[string]int), kildnedn10Authorities: make(map[string]KILDNEDN10Authority), kildnedn10Revoked: make(map[kildnedn10Key]bool)}
	seenKeys := make(map[string]bool, len(auth))
	for _, a := range auth {
		if !kildnedn10Token(a.KILDNEDN10ReviewerID) || !kildnedn10Token(a.KILDNEDN10SourceID) || a.KILDNEDN10Role != KILDNEDN10ReviewerRole || !kildnedn10ValidPublicKey(a.KILDNEDN10PublicKey) {
			return nil, errors.New("INVALID: authority identity/key/role")
		}
		if _, ok := q.kildnedn10Authorities[a.KILDNEDN10ReviewerID]; ok || seenKeys[string(a.KILDNEDN10PublicKey)] {
			return nil, errors.New("INVALID: duplicate authority identity or key")
		}
		seenKeys[string(a.KILDNEDN10PublicKey)] = true
		var err error
		if a.KILDNEDN10Tasks, err = kildnedn10Refs(a.KILDNEDN10Tasks); err != nil {
			return nil, err
		}
		if a.KILDNEDN10Corpora, err = kildnedn10Refs(a.KILDNEDN10Corpora); err != nil {
			return nil, err
		}
		a.KILDNEDN10PublicKey = append(ed25519.PublicKey(nil), a.KILDNEDN10PublicKey...)
		q.kildnedn10Authorities[a.KILDNEDN10ReviewerID] = a
	}
	return q, nil
}

// Add records the first quarantine or a valid negative outcome, or appends
// renewed D detection for the exact latest released/research content. It
// never adds an eligible record. Renewed detection must be the next version
// with unchanged record/source/digest/scope; old signed release evidence is
// retained and current eligibility is revoked separately.
func (q *KILDNEDN10ReviewQueue) KILDNEDN10Add(r KILDNEDN10Record) error {
	if q == nil {
		return errors.New("INVALID: nil queue")
	}
	r, err := KILDNEDN10NewRecord(r)
	if err != nil {
		return err
	}
	h, err := KILDNEDN10RecordHash(r)
	if err != nil {
		return err
	}
	state := KILDNEDN10StateQuarantine
	if r.KILDNEDN10Grade != KILDNEDN10GradeD {
		if r.KILDNEDN10Grade != KILDNEDN10GradeB || r.KILDNEDN10Reason != KILDNEDN10ReasonNegative {
			return errors.New("HOLD: independent release required")
		}
		state = KILDNEDN10StateResearch
	}
	q.kildnedn10Mu.Lock()
	defer q.kildnedn10Mu.Unlock()
	if q.kildnedn10Items == nil || q.kildnedn10Latest == nil || q.kildnedn10Revoked == nil || len(q.kildnedn10Items) >= KILDNEDN10MaxRecords {
		return errors.New("INVALID: queue not initialized or capacity reached")
	}
	priorHash := ""
	if v, exists := q.kildnedn10Latest[r.KILDNEDN10ID]; exists {
		prior, ok := q.kildnedn10Items[kildnedn10Key{r.KILDNEDN10ID, v}]
		if !ok || state != KILDNEDN10StateQuarantine ||
			(prior.KILDNEDN10State != KILDNEDN10StateReleased && prior.KILDNEDN10State != KILDNEDN10StateResearch) ||
			r.KILDNEDN10Version != v+1 ||
			r.KILDNEDN10SourceID != prior.KILDNEDN10Record.KILDNEDN10SourceID ||
			r.KILDNEDN10ContentSHA256 != prior.KILDNEDN10Record.KILDNEDN10ContentSHA256 ||
			!kildnedn10Same(r.KILDNEDN10Tasks, prior.KILDNEDN10Record.KILDNEDN10Tasks) ||
			!kildnedn10Same(r.KILDNEDN10Corpora, prior.KILDNEDN10Record.KILDNEDN10Corpora) {
			return errors.New("INVALID: renewed detection identity/version/content/scope mismatch")
		}
		priorHash = prior.KILDNEDN10Hash
	}
	if r.KILDNEDN10Reason == KILDNEDN10ReasonDuplicate {
		v, ok := q.kildnedn10Latest[r.KILDNEDN10CanonicalID]
		canonical := q.kildnedn10Items[kildnedn10Key{r.KILDNEDN10CanonicalID, v}].KILDNEDN10Record
		if !ok || canonical.KILDNEDN10ContentSHA256 != r.KILDNEDN10ContentSHA256 || canonical.KILDNEDN10Reason == KILDNEDN10ReasonDuplicate {
			return errors.New("HOLD: canonical record not established")
		}
	}
	if state == KILDNEDN10StateResearch {
		for _, e := range q.kildnedn10Items {
			if e.KILDNEDN10Record.KILDNEDN10ContentSHA256 == r.KILDNEDN10ContentSHA256 {
				return errors.New("HOLD: duplicate or quarantined content")
			}
		}
	}
	// All validation is complete before mutation. Contamination evidence
	// sharing a digest, including a newly discovered duplicate, holds
	// current qualification conservatively across known record identities.
	// A later correction of another identity cannot restore an old release.
	// The original signed entry remains intact; revocation is monotonic.
	if state == KILDNEDN10StateQuarantine {
		for k, entry := range q.kildnedn10Items {
			if entry.KILDNEDN10Record.KILDNEDN10ContentSHA256 == r.KILDNEDN10ContentSHA256 &&
				entry.KILDNEDN10State == KILDNEDN10StateReleased {
				q.kildnedn10Revoked[k] = true
			}
		}
	}
	q.kildnedn10Items[kildnedn10Key{r.KILDNEDN10ID, r.KILDNEDN10Version}] = KILDNEDN10Entry{KILDNEDN10Record: r, KILDNEDN10Hash: h, KILDNEDN10State: state, KILDNEDN10PriorHash: priorHash}
	q.kildnedn10Latest[r.KILDNEDN10ID] = r.KILDNEDN10Version
	return nil
}

// Caller holds the read or write lock. Never expose old positive flags as
// current admission. Stop qualifying when evidence capacity/version space
// is exhausted: future contamination cannot then be safely recorded.
// Returning a snapshot is not a durable authorization.
func (q *KILDNEDN10ReviewQueue) kildnedn10CurrentEntry(k kildnedn10Key, e KILDNEDN10Entry) KILDNEDN10Entry {
	out := kildnedn10CopyEntry(e)
	if q.kildnedn10Revoked == nil || q.kildnedn10Latest[k.kildnedn10ID] != k.kildnedn10Version ||
		q.kildnedn10Revoked[k] || len(q.kildnedn10Items) >= KILDNEDN10MaxRecords ||
		k.kildnedn10Version >= KILDNEDN10MaxVersion ||
		e.KILDNEDN10State != KILDNEDN10StateReleased || e.KILDNEDN10Record.KILDNEDN10Grade != KILDNEDN10GradeA ||
		e.KILDNEDN10Receipt == nil {
		out.KILDNEDN10TrainEligible = false
		out.KILDNEDN10TrustedRetrieval = false
	}
	return out
}

func (q *KILDNEDN10ReviewQueue) KILDNEDN10Get(id string, version int) (KILDNEDN10Entry, bool) {
	if q == nil || !kildnedn10Token(id) {
		return KILDNEDN10Entry{}, false
	}
	q.kildnedn10Mu.RLock()
	defer q.kildnedn10Mu.RUnlock()
	key := kildnedn10Key{id, version}
	e, ok := q.kildnedn10Items[key]
	if !ok {
		return KILDNEDN10Entry{}, false
	}
	return q.kildnedn10CurrentEntry(key, e), true
}

// Resolve atomically adds one reviewed next version and marks the old D
// entry retained, never deleting or changing its original record/digest.
// D->S is not a release path; gold-standard promotion needs separate gates.
func (q *KILDNEDN10ReviewQueue) KILDNEDN10Resolve(id string, version int, next KILDNEDN10Record, receipt KILDNEDN10Receipt) error {
	if q == nil || !kildnedn10Token(id) {
		return errors.New("INVALID: queue or identity")
	}
	next, err := KILDNEDN10NewRecord(next)
	if err != nil {
		return err
	}
	nh, err := KILDNEDN10RecordHash(next)
	if err != nil {
		return err
	}
	if next.KILDNEDN10Grade != KILDNEDN10GradeA && next.KILDNEDN10Grade != KILDNEDN10GradeB && next.KILDNEDN10Grade != KILDNEDN10GradeC {
		return errors.New("HOLD: no automatic D to S or D")
	}
	if next.KILDNEDN10Reason != KILDNEDN10ReasonCorrection {
		return errors.New("INVALID: release requires correction")
	}
	payload, err := KILDNEDN10ReceiptPayload(receipt)
	if err != nil {
		return err
	}
	if len(receipt.KILDNEDN10Signature) != ed25519.SignatureSize {
		return errors.New("HOLD: independent signature absent")
	}
	receipt.KILDNEDN10Signature = append([]byte(nil), receipt.KILDNEDN10Signature...)
	q.kildnedn10Mu.Lock()
	defer q.kildnedn10Mu.Unlock()
	oldKey := kildnedn10Key{id, version}
	old, ok := q.kildnedn10Items[oldKey]
	if !ok || old.KILDNEDN10State != KILDNEDN10StateQuarantine || q.kildnedn10Latest[id] != version {
		return errors.New("HOLD: stale, absent or already resolved quarantine")
	}
	prev := old.KILDNEDN10Record
	if !kildnedn10Correctable(prev.KILDNEDN10Reason) {
		return errors.New("HOLD: source provenance unresolved")
	}
	if next.KILDNEDN10ID != id || next.KILDNEDN10Version != version+1 || next.KILDNEDN10SourceID != prev.KILDNEDN10SourceID || !kildnedn10Same(next.KILDNEDN10Tasks, prev.KILDNEDN10Tasks) || !kildnedn10Same(next.KILDNEDN10Corpora, prev.KILDNEDN10Corpora) {
		return errors.New("INVALID: correction identity/version/scope mismatch")
	}
	if next.KILDNEDN10ContentSHA256 == prev.KILDNEDN10ContentSHA256 && prev.KILDNEDN10Reason != KILDNEDN10ReasonAccusation {
		return errors.New("HOLD: corrected content or label digest missing")
	}
	if receipt.KILDNEDN10OldHash != old.KILDNEDN10Hash || receipt.KILDNEDN10NewHash != nh {
		return errors.New("HOLD: receipt does not bind exact evidence")
	}
	a, ok := q.kildnedn10Authorities[receipt.KILDNEDN10ReviewerID]
	if !ok || a.KILDNEDN10SourceID == prev.KILDNEDN10SourceID || !kildnedn10Subset(prev.KILDNEDN10Tasks, a.KILDNEDN10Tasks) || !kildnedn10Subset(prev.KILDNEDN10Corpora, a.KILDNEDN10Corpora) || !ed25519.Verify(a.KILDNEDN10PublicKey, payload, receipt.KILDNEDN10Signature) {
		return errors.New("HOLD: unauthorized/non-independent quality receipt")
	}
	for _, ev := range prev.KILDNEDN10Evidence {
		if ev == receipt.KILDNEDN10EvidenceID {
			return errors.New("HOLD: review reuses detection evidence")
		}
	}
	if len(q.kildnedn10Items) >= KILDNEDN10MaxRecords {
		return errors.New("INVALID: queue capacity reached")
	}
	for k, e := range q.kildnedn10Items {
		// A renewed review must have new independent evidence, not a
		// newly signed assertion reusing the superseded review evidence.
		if k.kildnedn10ID == id && e.KILDNEDN10Receipt != nil &&
			(e.KILDNEDN10Receipt.KILDNEDN10EvidenceID == receipt.KILDNEDN10EvidenceID ||
				e.KILDNEDN10Receipt.KILDNEDN10EvidenceSHA256 == receipt.KILDNEDN10EvidenceSHA256) {
			return errors.New("HOLD: previous independent review evidence reused")
		}
		if k == oldKey || e.KILDNEDN10Record.KILDNEDN10ContentSHA256 != next.KILDNEDN10ContentSHA256 {
			continue
		}
		// Clearing an accusation may requalify unchanged content in this
		// same record lineage, but only by a newly signed version. Never
		// clear cross-record contamination or resurrect a revoked version.
		if k.kildnedn10ID == id && prev.KILDNEDN10Reason == KILDNEDN10ReasonAccusation &&
			next.KILDNEDN10ContentSHA256 == prev.KILDNEDN10ContentSHA256 {
			continue
		}
		return errors.New("HOLD: duplicate or quarantined content")
	}
	nextKey := kildnedn10Key{id, next.KILDNEDN10Version}
	if _, exists := q.kildnedn10Items[nextKey]; exists {
		return errors.New("INVALID: version already exists")
	}
	old.KILDNEDN10State = KILDNEDN10StateRetained
	q.kildnedn10Items[oldKey] = old
	eligible := next.KILDNEDN10Grade == KILDNEDN10GradeA
	q.kildnedn10Items[nextKey] = KILDNEDN10Entry{KILDNEDN10Record: next, KILDNEDN10Hash: nh, KILDNEDN10State: KILDNEDN10StateReleased, KILDNEDN10PriorHash: old.KILDNEDN10Hash, KILDNEDN10Receipt: &receipt, KILDNEDN10TrainEligible: eligible, KILDNEDN10TrustedRetrieval: eligible}
	q.kildnedn10Latest[id] = next.KILDNEDN10Version
	return nil
}

// History snapshots by sorted version; no alias ever reaches stored evidence.
// Historical record/hash/state/receipt are preserved. Eligibility flags are
// current projections, just as with Get, not permission carried by history.
func (q *KILDNEDN10ReviewQueue) KILDNEDN10History(id string) ([]KILDNEDN10Entry, error) {
	if q == nil || !kildnedn10Token(id) {
		return nil, errors.New("INVALID: queue or identity")
	}
	q.kildnedn10Mu.RLock()
	defer q.kildnedn10Mu.RUnlock()
	var out []KILDNEDN10Entry
	for k, e := range q.kildnedn10Items {
		if k.kildnedn10ID == id {
			out = append(out, q.kildnedn10CurrentEntry(k, e))
		}
	}
	if len(out) == 0 {
		return nil, errors.New("UNKNOWN: record history")
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].KILDNEDN10Record.KILDNEDN10Version < out[j].KILDNEDN10Record.KILDNEDN10Version
	})
	return out, nil
}
