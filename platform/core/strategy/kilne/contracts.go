package kilne

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const NodeContractSchemaVersion = "kilne-node-contract.v0"

type NodeName string

const (
	NodeKHS   NodeName = "KHS"
	NodeKRA   NodeName = "KRA"
	NodePaper NodeName = "Paper"
	NodeKTB   NodeName = "KTB"
)

func validNode(n NodeName) bool {
	return n == NodeKHS || n == NodeKRA || n == NodePaper || n == NodeKTB
}

// NodeRequest binds one frozen candidate trial to one independent evidence node.
type NodeRequest struct {
	SchemaVersion    string    `json:"schema_version"`
	RequestID        string    `json:"request_id"`
	Node             NodeName  `json:"node"`
	GenomeSHA256     string    `json:"genome_sha256"`
	TrialID          string    `json:"trial_id"`
	DataHash         string    `json:"data_hash"`
	CostRiskVersion  string    `json:"cost_risk_version"`
	DecisionCutoff   int64     `json:"decision_cutoff"`
	TestedTree       string    `json:"tested_tree"`
	EvaluatorVersion string    `json:"evaluator_version"`
	BaselineID       string    `json:"baseline_id"`
	Seed             int64     `json:"seed"`
	Split            SplitName `json:"split"`
}

func (r NodeRequest) Binding() (TrialBinding, error) {
	b := TrialBinding{
		GenomeSHA256: r.GenomeSHA256, DataVersion: r.DataHash, Split: r.Split,
		CostRiskVersion: r.CostRiskVersion, BaselineID: r.BaselineID, Seed: r.Seed,
		CodeTree: r.TestedTree, EvaluatorVersion: r.EvaluatorVersion,
	}
	if err := b.Validate(); err != nil {
		return TrialBinding{}, err
	}
	id, err := TrialIDFor(b)
	if err != nil {
		return TrialBinding{}, err
	}
	if id != r.TrialID {
		return TrialBinding{}, errors.New("trial_id does not match bound fields")
	}
	return b, nil
}

func (r NodeRequest) Validate() error {
	if r.SchemaVersion != NodeContractSchemaVersion {
		return fmt.Errorf("unsupported node request schema %q", r.SchemaVersion)
	}
	if strings.TrimSpace(r.RequestID) == "" {
		return errors.New("request_id is required")
	}
	if !validNode(r.Node) {
		return fmt.Errorf("invalid node %q", r.Node)
	}
	if r.DecisionCutoff <= 0 {
		return errors.New("decision_cutoff must be > 0")
	}
	if !isHex64(r.DataHash) {
		return errors.New("data_hash must be 64 hex")
	}
	if _, err := r.Binding(); err != nil {
		return err
	}
	return nil
}

type NodeOutcome string

const (
	NodeOutcomePass   NodeOutcome = "pass"
	NodeOutcomeHold   NodeOutcome = "hold"
	NodeOutcomeReject NodeOutcome = "reject"
	NodeOutcomeError  NodeOutcome = "error"
)

func validNodeOutcome(o NodeOutcome) bool {
	return o == NodeOutcomePass || o == NodeOutcomeHold || o == NodeOutcomeReject || o == NodeOutcomeError
}

// NodeReceipt is issued by an evidence node. KTB receipts must be independent;
// KIL/other nodes cannot forge or alter that independence flag.
type NodeReceipt struct {
	SchemaVersion    string       `json:"schema_version"`
	ReceiptID        string       `json:"receipt_id"`
	RequestID        string       `json:"request_id"`
	Node             NodeName     `json:"node"`
	GenomeSHA256     string       `json:"genome_sha256"`
	TrialID          string       `json:"trial_id"`
	DataHash         string       `json:"data_hash"`
	CostRiskVersion  string       `json:"cost_risk_version"`
	DecisionCutoff   int64        `json:"decision_cutoff"`
	TestedTree       string       `json:"tested_tree"`
	EvaluatorVersion string       `json:"evaluator_version"`
	BaselineID       string       `json:"baseline_id"`
	Seed             int64        `json:"seed"`
	Split            SplitName    `json:"split"`
	Result           TrialResult  `json:"result"`
	ResultHash       string       `json:"result_hash"`
	Outcome          NodeOutcome  `json:"outcome"`
	FailureClass     FailureClass `json:"failure_class,omitempty"`
	FailureReason    string       `json:"failure_reason,omitempty"`
	EvidenceSource   string       `json:"evidence_source"`
	Independent      bool         `json:"independent"`
	ReceivedAt       int64        `json:"received_at"`
}

func (rec NodeReceipt) Validate() error {
	if rec.SchemaVersion != NodeContractSchemaVersion {
		return fmt.Errorf("unsupported node receipt schema %q", rec.SchemaVersion)
	}
	if strings.TrimSpace(rec.ReceiptID) == "" || strings.TrimSpace(rec.RequestID) == "" {
		return errors.New("receipt_id and request_id are required")
	}
	if !validNode(rec.Node) || !validNodeOutcome(rec.Outcome) || !validFailureClass(rec.FailureClass) {
		return errors.New("invalid node/outcome/failure class")
	}
	if rec.ReceivedAt <= 0 || strings.TrimSpace(rec.EvidenceSource) == "" {
		return errors.New("receipt requires received_at and evidence_source")
	}
	if rec.Node == NodeKTB && !rec.Independent {
		return errors.New("KTB receipt must be independent")
	}
	if rec.Node != NodeKTB && rec.Independent {
		return errors.New("only KTB receipts may claim independent acceptance")
	}
	if err := rec.Result.Validate(); err != nil {
		return err
	}
	if rec.Result.TrialID != rec.TrialID || rec.Result.GenomeSHA256 != rec.GenomeSHA256 {
		return errors.New("receipt result identity mismatch")
	}
	rh, err := rec.Result.Hash()
	if err != nil {
		return err
	}
	if rec.ResultHash != rh {
		return errors.New("receipt result_hash mismatch")
	}
	if rec.Outcome == NodeOutcomePass {
		if rec.Result.Status != TrialStatusEvaluated || rec.FailureClass != FailureNone || rec.FailureReason != "" {
			return errors.New("pass receipt requires evaluated result without failure")
		}
	} else {
		if rec.FailureClass == FailureNone || strings.TrimSpace(rec.FailureReason) == "" {
			return errors.New("non-pass receipt requires failure class and reason")
		}
	}
	return nil
}

func sameIdentity(candidate NodeRequest, rec NodeReceipt) bool {
	// RequestID and Node are deliberately excluded: each independent node has
	// its own request ID. The frozen candidate identity must still match.
	return candidate.GenomeSHA256 == rec.GenomeSHA256 && candidate.TrialID == rec.TrialID &&
		candidate.DataHash == rec.DataHash && candidate.CostRiskVersion == rec.CostRiskVersion &&
		candidate.DecisionCutoff == rec.DecisionCutoff && candidate.TestedTree == rec.TestedTree &&
		candidate.EvaluatorVersion == rec.EvaluatorVersion && candidate.BaselineID == rec.BaselineID &&
		candidate.Seed == rec.Seed && candidate.Split == rec.Split
}

type GateDecision string

const (
	GatePass   GateDecision = "PASS"
	GateHold   GateDecision = "HOLD"
	GateReject GateDecision = "REJECT"
)

type GateResult struct {
	Decision GateDecision `json:"decision"`
	Reasons  []string     `json:"reasons,omitempty"`
	Required []NodeName   `json:"required"`
}

// EvaluateGate checks receipts from required independent nodes. Identity or
// version mismatch is HOLD; explicit rejection/error is REJECT; missing or
// hold is HOLD; only all required passes yields PASS (still not live authority).
func EvaluateGate(req NodeRequest, receipts []NodeReceipt, required []NodeName) (GateResult, error) {
	if err := req.Validate(); err != nil {
		return GateResult{}, err
	}
	if len(required) == 0 {
		return GateResult{}, errors.New("at least one required node is required")
	}
	reqSeen := map[NodeName]bool{}
	for _, n := range required {
		if !validNode(n) {
			return GateResult{}, fmt.Errorf("invalid required node %q", n)
		}
		if reqSeen[n] {
			return GateResult{}, fmt.Errorf("duplicate required node %s", n)
		}
		reqSeen[n] = true
	}
	byNode := map[NodeName]NodeReceipt{}
	for _, rec := range receipts {
		if _, ok := byNode[rec.Node]; ok {
			return GateResult{}, fmt.Errorf("duplicate receipt for node %s", rec.Node)
		}
		byNode[rec.Node] = rec
	}
	result := GateResult{Required: append([]NodeName(nil), required...)}
	rejectReasons := []string{}
	holdReasons := []string{}
	for _, n := range required {
		rec, ok := byNode[n]
		if !ok {
			holdReasons = append(holdReasons, "missing receipt from "+string(n))
			continue
		}
		if err := rec.Validate(); err != nil {
			holdReasons = append(holdReasons, string(n)+" invalid receipt: "+err.Error())
			continue
		}
		if !sameIdentity(req, rec) {
			holdReasons = append(holdReasons, string(n)+" receipt version/identity mismatch")
			continue
		}
		switch rec.Outcome {
		case NodeOutcomePass:
			// accepted
		case NodeOutcomeHold:
			holdReasons = append(holdReasons, string(n)+" holds: "+rec.FailureReason)
		case NodeOutcomeReject, NodeOutcomeError:
			rejectReasons = append(rejectReasons, string(n)+" "+string(rec.Outcome)+": "+rec.FailureReason)
		}
	}
	if len(rejectReasons) > 0 {
		result.Decision = GateReject
		result.Reasons = rejectReasons
		return result, nil
	}
	if len(holdReasons) > 0 {
		result.Decision = GateHold
		result.Reasons = holdReasons
		return result, nil
	}
	result.Decision = GatePass
	return result, nil
}

type PaperAccountContract struct {
	SchemaVersion   string  `json:"schema_version"`
	ContractID      string  `json:"contract_id"`
	AccountID       string  `json:"account_id"`
	TrialID         string  `json:"trial_id"`
	GenomeSHA256    string  `json:"genome_sha256"`
	DataHash        string  `json:"data_hash"`
	CostRiskVersion string  `json:"cost_risk_version"`
	DecisionCutoff  int64   `json:"decision_cutoff"`
	TestedTree      string  `json:"tested_tree"`
	InitialEquity   float64 `json:"initial_equity"`
	Isolated        bool    `json:"isolated"`
	ForwardOnly     bool    `json:"forward_only"`
	Backfill        bool    `json:"backfill"`
	SharedLedger    bool    `json:"shared_ledger"`
	LiveKeys        bool    `json:"live_keys"`
	LiveOrders      bool    `json:"live_orders"`
	Deployed        bool    `json:"deployed"`
	AccountCreated  bool    `json:"account_created"`
}

// NewPaperAccountContract builds an offline-only Paper account contract. It
// never creates a real account or deployment.
func NewPaperAccountContract(req NodeRequest, accountID string) (PaperAccountContract, error) {
	if err := req.Validate(); err != nil {
		return PaperAccountContract{}, err
	}
	if req.Node != NodePaper {
		return PaperAccountContract{}, errors.New("paper contract requires a Paper node request")
	}
	if strings.TrimSpace(accountID) == "" {
		return PaperAccountContract{}, errors.New("account_id is required")
	}
	c := PaperAccountContract{
		SchemaVersion: NodeContractSchemaVersion,
		ContractID:    "paper-contract-" + req.TrialID,
		AccountID:     accountID, TrialID: req.TrialID, GenomeSHA256: req.GenomeSHA256,
		DataHash: req.DataHash, CostRiskVersion: req.CostRiskVersion,
		DecisionCutoff: req.DecisionCutoff, TestedTree: req.TestedTree,
		InitialEquity: 1000, Isolated: true, ForwardOnly: true,
	}
	if err := c.Validate(); err != nil {
		return PaperAccountContract{}, err
	}
	return c, nil
}

func (c PaperAccountContract) Validate() error {
	if c.SchemaVersion != NodeContractSchemaVersion || strings.TrimSpace(c.ContractID) == "" ||
		strings.TrimSpace(c.AccountID) == "" || !isHex64(c.GenomeSHA256) || !isHex64(c.DataHash) ||
		!isHex64(c.CostRiskVersion) || c.DecisionCutoff <= 0 ||
		!(len(c.TestedTree) == 40 || len(c.TestedTree) == 64) || !isHex(c.TestedTree) {
		return errors.New("invalid paper contract identity")
	}
	if c.InitialEquity <= 0 || !c.Isolated || !c.ForwardOnly {
		return errors.New("paper account must be isolated, forward-only with positive equity")
	}
	if c.Backfill || c.SharedLedger || c.LiveKeys || c.LiveOrders || c.Deployed || c.AccountCreated {
		return errors.New("paper contract must not backfill/share ledger/use live keys/orders/deploy/create accounts")
	}
	return nil
}

func (c PaperAccountContract) Hash() (string, error) {
	if err := c.Validate(); err != nil {
		return "", err
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

type FeedbackRecord struct {
	FeedbackID     string       `json:"feedback_id"`
	ReceiptID      string       `json:"receipt_id"`
	Node           NodeName     `json:"node"`
	TrialID        string       `json:"trial_id"`
	GenomeSHA256   string       `json:"genome_sha256"`
	FailureClass   FailureClass `json:"failure_class,omitempty"`
	FailureReason  string       `json:"failure_reason,omitempty"`
	EvidenceSource string       `json:"evidence_source"`
	Independent    bool         `json:"independent"`
}

// FeedbackFromReceipt classifies one independent receipt for the evolution
// loop. It never grants promotion or live authority.
func FeedbackFromReceipt(rec NodeReceipt) (FeedbackRecord, error) {
	if err := rec.Validate(); err != nil {
		return FeedbackRecord{}, err
	}
	return FeedbackRecord{
		FeedbackID: "fb-" + rec.ReceiptID, ReceiptID: rec.ReceiptID, Node: rec.Node,
		TrialID: rec.TrialID, GenomeSHA256: rec.GenomeSHA256,
		FailureClass: rec.FailureClass, FailureReason: rec.FailureReason,
		EvidenceSource: rec.EvidenceSource, Independent: rec.Independent,
	}, nil
}
