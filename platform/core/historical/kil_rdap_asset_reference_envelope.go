package historical

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"
)

// KILRDAPRD01Prefix is the naming prefix for KIL RDAP assets.
const KILRDAPRD01Prefix = "KILRDAPRD01"

// AllowUse flags for allowed usage of the asset.
const (
	KILRDAPRD01AllowUseDA03Receipt uint32 = 1 << iota
)

// KILRDAPRD01Grade represents evidence quality. Positive is the default.
type KILRDAPRD01Grade int

// KILRDAPRD01GradePositive indicates positive, valid evidence.
const KILRDAPRD01GradePositive KILRDAPRD01Grade = 1

// KILRDAPRD01AssetReferenceEnvelope represents a model‑independent reference
// to an external research asset.
// The envelope contains the external location, a semantic revision,
// a content hash (SHA‑256), and access metadata.
// It does not perform any I/O.
//
// The envelope is immutable after creation.
// It must be validated against the original content on consumption.
//
// The envelope fields are exported for deterministic hashing and
// equality comparison.

type KILRDAPRD01AssetReferenceEnvelope struct {
	URL               string
	Revision          string
	KILRDAPRD01Digest string
	KILRDAPRD01Grade  KILRDAPRD01Grade
	AllowUse          uint32
	Cutoff            time.Time
}

// NewKILRDAPRD01AssetReferenceEnvelope constructs a new envelope.
// It calculates the digest from content and records the provided metadata.
func NewKILRDAPRD01AssetReferenceEnvelope(url, rev string, content []byte, grade KILRDAPRD01Grade, allowUse uint32, cutoff time.Time) (*KILRDAPRD01AssetReferenceEnvelope, error) {
	if url == "" {
		return nil, errors.New("url must not be empty")
	}
	sum := sha256.Sum256(content)
	return &KILRDAPRD01AssetReferenceEnvelope{
		URL:               url,
		Revision:          rev,
		KILRDAPRD01Digest: hex.EncodeToString(sum[:]),
		KILRDAPRD01Grade:  grade,
		AllowUse:          allowUse,
		Cutoff:            cutoff,
	}, nil
}

// Validate compares the stored digest with the digest of the supplied content.
// It returns an error if the digests differ.
func (e *KILRDAPRD01AssetReferenceEnvelope) Validate(content []byte) error {
	sum := sha256.Sum256(content)
	if hex.EncodeToString(sum[:]) != e.KILRDAPRD01Digest {
		return errors.New("content digest mismatch")
	}
	return nil
}

// Equal reports whether two envelopes reference the same immutable artifact.
func (e *KILRDAPRD01AssetReferenceEnvelope) Equal(other *KILRDAPRD01AssetReferenceEnvelope) bool {
	if e == nil || other == nil {
		return false
	}
	return e.URL == other.URL && e.Revision == other.Revision && e.KILRDAPRD01Digest == other.KILRDAPRD01Digest
}

// InMemoryKILRDAPRD01Resolver provides a simple in‑memory mapping of
// envelopes to the raw content they refer to.
// It is useful for testing and for contexts where no persistent store is
// required.

type InMemoryKILRDAPRD01Resolver struct {
	store map[string][]byte
}

// NewInMemoryKILRDAPRD01Resolver creates an empty resolver.
func NewInMemoryKILRDAPRD01Resolver() *InMemoryKILRDAPRD01Resolver {
	return &InMemoryKILRDAPRD01Resolver{store: make(map[string][]byte)}
}

// Add registers the content for a given envelope. Subsequent Resolve
// calls will return this content.
func (r *InMemoryKILRDAPRD01Resolver) Add(env *KILRDAPRD01AssetReferenceEnvelope, content []byte) {
	if env == nil {
		return
	}
	r.store[env.KILRDAPRD01Digest] = content
}

// Resolve retrieves the content associated with an envelope.
func (r *InMemoryKILRDAPRD01Resolver) Resolve(ctx context.Context, env *KILRDAPRD01AssetReferenceEnvelope) ([]byte, error) {
	if env == nil {
		return nil, errors.New("nil envelope")
	}
	content, ok := r.store[env.KILRDAPRD01Digest]
	if !ok {
		return nil, errors.New("reference not found")
	}
	return content, nil
}
