package strategy

import (
	"fmt"
	"strings"
)

// Review represents a high‑level audit of a code change in isolation.
// It aggregates artifact transforms such as original card, revised card
// and optional metadata. The design is intentionally lightweight so it
// can be embedded into other tooling without heavy dependencies.
//
// The struct is immutable once constructed. All fields are exported to keep
// the test harness simple; callers may construct or modify values directly.
//
// The Review is deliberately simple: it does not perform deep diffing or
// any network calls. It merely formats data for the caller to present.
// This satisfies the objective of a “repair review” that communicates the
// state of a candidate to reviewers.
//
// The name originates from the KIL planning documents and reflects the
// responsibility of a KIL repair review process.

type Review struct {
	OriginalCard        string
	RevisedCard         string
	WorktreeSummary     map[string]string
	UnresolvedRisks     []string
	SuggestedRecipients []string
}

// NewReview constructs a Review from the supplied values. The function
// performs minimal validation: non‑empty cards are required. It returns
// an error if either card is empty, allowing callers to surface the
// problem early.
func NewReview(orig, rev string, summary map[string]string, risks, recipients []string) (*Review, error) {
	if strings.TrimSpace(orig) == "" {
		return nil, fmt.Errorf("original card is empty")
	}
	if strings.TrimSpace(rev) == "" {
		return nil, fmt.Errorf("revised card is empty")
	}
	if summary == nil {
		summary = map[string]string{}
	}
	return &Review{OriginalCard: orig, RevisedCard: rev, WorktreeSummary: summary, UnresolvedRisks: risks, SuggestedRecipients: recipients}, nil
}

// Summary returns a multi‑line human friendly depiction of the review.
func (r *Review) Summary() string {
	var sb strings.Builder
	sb.WriteString("Original Card:\n")
	sb.WriteString(r.OriginalCard)
	sb.WriteString("\n\nRevised Card:\n")
	sb.WriteString(r.RevisedCard)
	if len(r.WorktreeSummary) > 0 {
		sb.WriteString("\n\nWorktree Summary:")
		for k, v := range r.WorktreeSummary {
			sb.WriteString(fmt.Sprintf("\n%s: %s", k, v))
		}
	}
	if len(r.UnresolvedRisks) > 0 {
		sb.WriteString("\n\nUnresolved Risks:")
		for _, opt := range r.UnresolvedRisks {
			sb.WriteString(fmt.Sprintf("\n- %s", opt))
		}
	}
	if len(r.SuggestedRecipients) > 0 {
		sb.WriteString("\n\nSuggested Recipients:")
		for _, p := range r.SuggestedRecipients {
			sb.WriteString(fmt.Sprintf("\n- %s", p))
		}
	}
	return sb.String()
}

// CountRisks returns the total number of unresolved risks in the review.
func (r *Review) CountRisks() int { return len(r.UnresolvedRisks) }

// CountSuggestions returns the number of suggested recipients.
func (r *Review) CountSuggestions() int { return len(r.SuggestedRecipients) }
