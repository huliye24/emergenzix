package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// GameMasterProposal is an immutable offline AI/research change request.
// It is data only: it cannot write execution state, call a model on the
// decision path or authorize live trading.
type GameMasterProposal struct {
	ID                      string   `json:"id"`
	BaseRevision            int      `json:"base_revision"`
	CurrentRevision         int      `json:"current_revision"`
	EvidenceIDs             []string `json:"evidence_ids"`
	RosterDiff              []string `json:"roster_diff,omitempty"`
	PolicyDiff              []string `json:"policy_diff,omitempty"`
	Thesis                  string   `json:"thesis"`
	Falsifier               string   `json:"falsifier"`
	ChangeMask              []string `json:"change_mask"`
	Budget                  int      `json:"budget"`
	SealedSource            bool     `json:"sealed_source"`
	LiveOrAccountSource     bool     `json:"live_or_account_source"`
	PrivateRivalSource      bool     `json:"private_rival_source"`
	ModelCallOnDecisionPath bool     `json:"model_call_on_decision_path"`
	LiveEligible            bool     `json:"live_eligible"`
	OwnerApproved           bool     `json:"owner_approved"`
}

func (p *GameMasterProposal) Validate() error {
	if p == nil {
		return errors.New("nil proposal")
	}
	if strings.TrimSpace(p.ID) == "" {
		return errors.New("proposal id is required")
	}
	if p.BaseRevision <= 0 || p.CurrentRevision < p.BaseRevision {
		return fmt.Errorf("stale or invalid revision base=%d current=%d", p.BaseRevision, p.CurrentRevision)
	}
	if len(p.EvidenceIDs) == 0 {
		return errors.New("proposal requires evidence ids")
	}
	for _, id := range p.EvidenceIDs {
		if strings.TrimSpace(id) == "" {
			return errors.New("proposal contains an empty evidence id")
		}
	}
	if len(p.RosterDiff) == 0 && len(p.PolicyDiff) == 0 {
		return errors.New("no-op proposal has no roster or policy diff")
	}
	if strings.TrimSpace(p.Thesis) == "" || strings.TrimSpace(p.Falsifier) == "" {
		return errors.New("proposal requires thesis and falsifier")
	}
	if len(p.ChangeMask) == 0 || p.Budget <= 0 {
		return errors.New("proposal requires a legal change mask and positive budget")
	}
	if p.SealedSource || p.LiveOrAccountSource || p.PrivateRivalSource {
		return errors.New("proposal references sealed, live/account or private-rival data")
	}
	if p.ModelCallOnDecisionPath {
		return errors.New("model calls are forbidden on the runtime decision path")
	}
	if p.LiveEligible && !p.OwnerApproved {
		return errors.New("live_eligible proposal requires explicit owner approval")
	}
	return nil
}

func (p *GameMasterProposal) Digest() (string, error) {
	if p == nil {
		return "", errors.New("nil proposal")
	}
	data, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
