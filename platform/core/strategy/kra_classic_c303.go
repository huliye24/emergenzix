package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const C303MaxEvents = 256

type C303Expected struct {
	ID, Source, IndependentSource string
	EventAt                       int64
}
type C303Plan struct {
	Scope, Dataset, Version, Instrument, Venue, Unit, Split string
	FrozenAt, Cutoff                                        int64
	Events                                                  []C303Expected
}
type C303Receipt struct {
	ID, PlanSHA, Source, IndependentSource, PublicationSHA, VerificationSHA string
	EventAt, PublishedAt, AvailableAt, VerifiedAt, VerificationAvailableAt  int64
	Known, Corroborated                                                     bool
}
type C303Flag struct {
	ID, Source, IndependentSource, PublicationSHA, VerificationSHA, Status                         string
	EventAt, PublishedAt, AvailableAt, PublicationAvailableAt, VerifiedAt, VerificationAvailableAt int64
}
type C303Report struct {
	PlanSHA, Status, EconomicStatus                                string
	Expected, Due, Known, Unknown, NotDue, Flagged, Uncorroborated int
	Flags                                                          []C303Flag
	ActualVerified, TradingPermitted                               bool
}

func c303token(s string) bool {
	return s != "" && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func c303sha(s string) bool {
	if len(s) != 64 || s == strings.Repeat("0", 64) || strings.ToLower(s) != s {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func C303PlanSHA(p C303Plan) string {
	if p.Scope != "SYNTHETIC_ENGINEERING" || p.Unit != "UTC_UNIX_MS" || p.Split != "SYNTHETIC_DEV" || !c303token(p.Dataset) || !c303token(p.Version) || !c303token(p.Instrument) || !c303token(p.Venue) || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || len(p.Events) < 1 || len(p.Events) > C303MaxEvents {
		return ""
	}
	prev := p.FrozenAt
	seen := map[string]bool{}
	for _, x := range p.Events {
		if !c303token(x.ID) || !c303token(x.Source) || !c303token(x.IndependentSource) || x.Source == x.IndependentSource || seen[x.ID] || x.EventAt <= prev {
			return ""
		}
		prev = x.EventAt
		seen[x.ID] = true
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("C303-plan-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// C303PublicationSHA and C303VerificationSHA bind structured caller assertions,
// not real publication bytes or authenticated source receipts.
func C303PublicationSHA(x C303Receipt) string {
	if !x.Known || !c303token(x.ID) || !c303token(x.Source) || !c303sha(x.PlanSHA) || x.EventAt <= 0 || x.PublishedAt < x.EventAt || x.AvailableAt < x.PublishedAt {
		return ""
	}
	b, e := json.Marshal(struct {
		ID, PlanSHA, Source               string
		EventAt, PublishedAt, AvailableAt int64
		Known                             bool
	}{x.ID, x.PlanSHA, x.Source, x.EventAt, x.PublishedAt, x.AvailableAt, x.Known})
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("C303-publication-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func C303VerificationSHA(x C303Receipt) string {
	if !x.Corroborated || !c303token(x.IndependentSource) || x.IndependentSource == x.Source || !c303sha(x.PublicationSHA) || x.PublicationSHA != C303PublicationSHA(x) || x.VerifiedAt < x.PublishedAt || x.VerificationAvailableAt < x.VerifiedAt {
		return ""
	}
	b, e := json.Marshal(struct {
		PublicationSHA, PlanSHA, ID, Source, IndependentSource string
		EventAt, VerifiedAt, VerificationAvailableAt           int64
		Corroborated                                           bool
	}{x.PublicationSHA, x.PlanSHA, x.ID, x.Source, x.IndependentSource, x.EventAt, x.VerifiedAt, x.VerificationAvailableAt, x.Corroborated})
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("C303-verification-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// Audit records a synthetic public-event risk flag only. Distinct caller source
// identities and content digests do not authenticate a publication or person.
// UNKNOWN means no corroborated receipt at cutoff, not absence of promotion.
func C303Audit(p C303Plan, obs []C303Receipt) (C303Report, error) {
	var z C303Report
	bad := func() (C303Report, error) { return z, fmt.Errorf("invalid C303 synthetic publication evidence") }
	sha := C303PlanSHA(p)
	if sha == "" || len(obs) > 2*C303MaxEvents {
		return bad()
	}
	expected := map[string]C303Expected{}
	for _, x := range p.Events {
		expected[x.ID] = x
	}
	by := map[string]C303Receipt{}
	proof := map[string]bool{}
	for _, x := range obs {
		if x.AvailableAt > p.Cutoff || (!x.Known && x.AvailableAt == 0 && x.EventAt > p.Cutoff) {
			continue
		}
		// Ignore verification payload before its actual arrival; publication is a separate visible record.
		if x.VerificationAvailableAt > p.Cutoff {
			x.Corroborated = false
			x.VerifiedAt = 0
			x.VerificationAvailableAt = 0
			x.VerificationSHA = ""
			x.IndependentSource = ""
		}
		if !c303token(x.ID) {
			return bad()
		}
		w, ok := expected[x.ID]
		if !ok || x.EventAt != w.EventAt || x.EventAt > p.Cutoff || x.PlanSHA != sha || x.Source != w.Source {
			return bad()
		}
		if !x.Known {
			if x.PublishedAt != 0 || x.AvailableAt != 0 || x.Corroborated || x.VerifiedAt != 0 || x.VerificationAvailableAt != 0 || x.PublicationSHA != "" || x.VerificationSHA != "" || x.IndependentSource != "" {
				return bad()
			}
			continue
		}
		if x.PublishedAt < x.EventAt || x.AvailableAt < x.PublishedAt || !c303sha(x.PublicationSHA) || x.PublicationSHA != C303PublicationSHA(x) || proof[x.PublicationSHA] {
			return bad()
		}
		if _, ok := by[x.ID]; ok {
			return bad()
		}
		proof[x.PublicationSHA] = true
		if x.Corroborated {
			if x.IndependentSource != w.IndependentSource || x.VerifiedAt < x.PublishedAt || x.VerificationAvailableAt < x.VerifiedAt || !c303sha(x.VerificationSHA) || x.VerificationSHA != C303VerificationSHA(x) || proof[x.VerificationSHA] {
				return bad()
			}
			proof[x.VerificationSHA] = true
		} else if x.IndependentSource != "" || x.VerifiedAt != 0 || x.VerificationAvailableAt != 0 || x.VerificationSHA != "" {
			return bad()
		}
		by[x.ID] = x
	}
	r := C303Report{PlanSHA: sha, Status: "SYNTHETIC_RISK_FLAGS_ONLY", EconomicStatus: "UNKNOWN_NO_EXECUTION", Expected: len(p.Events)}
	for _, w := range p.Events {
		f := C303Flag{ID: w.ID, EventAt: w.EventAt, Status: "NOT_DUE"}
		if w.EventAt > p.Cutoff {
			r.NotDue++
		} else {
			r.Due++
			x, ok := by[w.ID]
			if !ok {
				r.Unknown++
				f.Status = "UNKNOWN_MISSING_PUBLICATION"
			} else {
				r.Known++
				f.Source = x.Source
				f.PublishedAt = x.PublishedAt
				f.AvailableAt = x.AvailableAt
				f.PublicationAvailableAt = x.AvailableAt
				f.PublicationSHA = x.PublicationSHA
				if !x.Corroborated {
					r.Uncorroborated++
					f.Status = "UNKNOWN_UNCORROBORATED_PUBLICATION"
				} else {
					r.Flagged++
					f.Status = "CALLER_CORROBORATED_SYNTHETIC_RISK_EVENT"
					f.IndependentSource = x.IndependentSource
					f.VerificationSHA = x.VerificationSHA
					f.VerifiedAt = x.VerifiedAt
					f.VerificationAvailableAt = x.VerificationAvailableAt
					if x.VerificationAvailableAt > f.AvailableAt {
						f.AvailableAt = x.VerificationAvailableAt
					}
				}
			}
		}
		r.Flags = append(r.Flags, f)
	}
	return r, nil
}
