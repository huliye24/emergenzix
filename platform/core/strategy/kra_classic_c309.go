package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

const C309MaxCases = 256
const C309MaxReceipts = 2048

type C309Case struct {
	ID, ContentSHA, AuthoritySHA string
	FirstEventAt                 int64
}
type C309Plan struct {
	Scope, DatasetSHA, VersionSHA, RuleSHA string
	FrozenAt, Cutoff                       int64
	Cases                                  []C309Case
}
type C309Receipt struct {
	ID, PlanSHA, CaseID, ContentSHA, ArtifactSHA, SourceSHA, Kind, ReceiptSHA string
	EventAt, AvailableAt                                                      int64
}
type C309Pin struct {
	ReceiptID, ReceiptSHA, CheckerSHA string
	CheckedAt                         int64
}
type C309CaseReport struct {
	ID, Classification                                                    string
	Received, Unverified                                                  int
	Confirmed, Deleted, ImpersonationEvidence, Rumor, UnverifiedMarketing bool
	LastConfirmationAt, LastDeletionAt                                    int64
}
type C309Report struct {
	PlanSHA, Status                                                          string
	Expected, ReceivedCases, MissingCases, UnsupportedCases, VisibleReceipts int
	Cases                                                                    []C309CaseReport
	ActualVerified, IndependentAlpha, TradingPermitted                       bool
}

func c309SHA(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func c309Hash(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(append([]byte("C309-synthetic-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func C309PlanSHA(p C309Plan) string {
	if p.Scope != "SYNTHETIC_EVIDENCE_ONLY" || !c309SHA(p.DatasetSHA) || !c309SHA(p.VersionSHA) || !c309SHA(p.RuleSHA) || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || len(p.Cases) < 1 || len(p.Cases) > C309MaxCases {
		return ""
	}
	seen := map[string]bool{}
	for _, c := range p.Cases {
		if !c309SHA(c.ID) || !c309SHA(c.ContentSHA) || !c309SHA(c.AuthoritySHA) || seen[c.ID] || c.FirstEventAt <= p.FrozenAt || c.FirstEventAt > p.Cutoff {
			return ""
		}
		seen[c.ID] = true
	}
	p.Cases = append([]C309Case(nil), p.Cases...)
	sort.Slice(p.Cases, func(i, j int) bool { return p.Cases[i].ID < p.Cases[j].ID })
	return c309Hash(p)
}
func C309ReceiptSHA(r C309Receipt) string {
	for _, v := range []string{r.ID, r.PlanSHA, r.CaseID, r.ContentSHA, r.ArtifactSHA, r.SourceSHA} {
		if !c309SHA(v) {
			return ""
		}
	}
	if r.EventAt <= 0 || r.AvailableAt < r.EventAt {
		return ""
	}
	switch r.Kind {
	case "OFFICIAL_CONFIRMATION", "DELETION", "IMPERSONATION_EVIDENCE", "RUMOR", "MARKETING":
	default:
		return ""
	}
	r.ReceiptSHA = ""
	return c309Hash(r)
}

// Source and checker are opaque synthetic fixture IDs, not actual people or
// accounts. Pinned statements are structural assertions, not authentication.
// Deletion does not prove falsehood; impersonation is evidence category,
// not an accusation, and no category establishes actual market evidence.
func C309Audit(p C309Plan, receipts []C309Receipt, pins []C309Pin) (C309Report, error) {
	bad := func() (C309Report, error) { return C309Report{}, fmt.Errorf("INVALID synthetic social evidence") }
	h := C309PlanSHA(p)
	if h == "" || len(receipts) > C309MaxReceipts || len(pins) > C309MaxReceipts {
		return bad()
	}
	byCase := map[string]C309Case{}
	outCase := map[string]*C309CaseReport{}
	for _, c := range p.Cases {
		byCase[c.ID] = c
		outCase[c.ID] = &C309CaseReport{ID: c.ID, Classification: "UNKNOWN"}
	}
	pm := map[string]C309Pin{}
	for _, x := range pins {
		if x.CheckedAt > p.Cutoff {
			continue
		}
		if !c309SHA(x.ReceiptID) || !c309SHA(x.ReceiptSHA) || !c309SHA(x.CheckerSHA) || x.CheckedAt <= 0 {
			return bad()
		}
		if _, ok := pm[x.ReceiptID]; ok {
			return bad()
		}
		pm[x.ReceiptID] = x
	}
	seen := map[string]bool{}
	artifacts := map[string]bool{}
	out := C309Report{PlanSHA: h, Status: "SYNTHETIC_EVIDENCE_ONLY", Expected: len(p.Cases)}
	for _, r := range receipts {
		if r.AvailableAt > p.Cutoff {
			continue
		}
		if !c309SHA(r.ReceiptSHA) || C309ReceiptSHA(r) != r.ReceiptSHA || r.PlanSHA != h || seen[r.ID] || artifacts[r.ArtifactSHA] {
			return bad()
		}
		c, ok := byCase[r.CaseID]
		if !ok || r.ContentSHA != c.ContentSHA || r.EventAt < c.FirstEventAt {
			return bad()
		}
		seen[r.ID] = true
		artifacts[r.ArtifactSHA] = true
		q := outCase[r.CaseID]
		q.Received++
		out.VisibleReceipts++
		pin, pinned := pm[r.ID]
		if pinned {
			if pin.ReceiptSHA != r.ReceiptSHA || pin.CheckedAt < r.AvailableAt || pin.CheckerSHA == r.SourceSHA || pin.CheckerSHA == c.AuthoritySHA {
				return bad()
			}
			delete(pm, r.ID)
		}
		switch r.Kind {
		case "OFFICIAL_CONFIRMATION", "DELETION":
			if r.SourceSHA != c.AuthoritySHA || !pinned {
				q.Unverified++
				continue
			}
			if r.Kind == "OFFICIAL_CONFIRMATION" {
				q.Confirmed = true
				if r.EventAt > q.LastConfirmationAt {
					q.LastConfirmationAt = r.EventAt
				}
			} else {
				q.Deleted = true
				if r.EventAt > q.LastDeletionAt {
					q.LastDeletionAt = r.EventAt
				}
			}
		case "IMPERSONATION_EVIDENCE":
			if !pinned || r.SourceSHA == c.AuthoritySHA {
				q.Unverified++
				continue
			}
			q.ImpersonationEvidence = true
		case "RUMOR":
			q.Rumor = true
			q.Unverified++
		case "MARKETING":
			q.UnverifiedMarketing = true
			q.Unverified++
		}
	}
	if len(pm) != 0 {
		return bad()
	}
	for _, q := range outCase {
		if q.Received == 0 {
			out.MissingCases++
		} else {
			out.ReceivedCases++
		}
		switch {
		case q.Confirmed && q.ImpersonationEvidence:
			q.Classification = "CONFLICTING_SYNTHETIC_ASSERTIONS"
		case q.ImpersonationEvidence:
			q.Classification = "SYNTHETIC_IMPERSONATION_EVIDENCE"
		case q.Confirmed && q.Deleted:
			if q.LastDeletionAt > q.LastConfirmationAt {
				q.Classification = "SYNTHETIC_CONFIRMED_THEN_DELETED"
			} else {
				q.Classification = "SYNTHETIC_DELETION_AND_CONFIRMATION"
			}
		case q.Deleted:
			q.Classification = "SYNTHETIC_DELETION_ONLY"
		case q.Confirmed:
			q.Classification = "SYNTHETIC_OFFICIAL_CONFIRMATION"
		case q.Rumor && q.UnverifiedMarketing:
			q.Classification = "RUMOR_AND_UNVERIFIED_MARKETING"
		case q.Rumor:
			q.Classification = "RUMOR_ONLY"
		case q.UnverifiedMarketing:
			q.Classification = "UNVERIFIED_MARKETING"
		default:
			if q.Received > 0 {
				q.Classification = "UNSUPPORTED_OR_UNVERIFIED"
				out.UnsupportedCases++
			}
		}
		out.Cases = append(out.Cases, *q)
	}
	sort.Slice(out.Cases, func(i, j int) bool { return out.Cases[i].ID < out.Cases[j].ID })
	return out, nil
}
