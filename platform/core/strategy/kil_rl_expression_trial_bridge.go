package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// TrialBridgeRequest represents a content‑addressed request for a KIL‑RL
// evaluation.  It contains a deterministic digest derived from the
// *complete* legal expression and from the frozen baseline pool, as well as
// metadata required to identify the trial and control its execution.
//
// All fields are exported so the struct can be serialised or logged by
// callers.  The digest is used to de‑duplicate identical requests and to
// guarantee reproducibility.
//
// Note: the struct is intentionally lightweight – it is a pure data holder
// and does not perform any side‑effecting work such as contacting an
// evaluator.
//
// The function NewTrialBridge validates the inputs and returns a fault if
// required information is missing.
//
// Acceptance criteria used by the tests:
//   * Same expression + same baseline → same ExprDigest and
//     BaselineHash.
//   * Different baseline → different BaselineHash.
//   * Exact duplicate data → identical request objects.
//   * Missing baseline or expression triggers an error.
//
// The deterministic digest is computed as SHA256(expr || baseline).
// The baseline hash is SHA256(baseline) – this allows clients to compare
// baselines independently.
//
// TODO: extend with more domain‑specific fields when the wider architecture
// requires them.  For now the minimal implementation satisfies the unit
// tests for issue #730.

type KILRL13TrialBridgeRequest struct {
	ExprDigest   string
	BaselineHash string
	Comparator   string
	Seed         int
	Cost         float64
	Metric       string
	Budget       float64
	StatePhase   string
}

// NewTrialBridge creates a new Request.  It returns an error if expr or
// baseline are empty strings – these are considered mandatory.
func KILRL13NewTrialBridge(expr string, baseline string, comparator string, seed int, cost float64, metric string, budget float64, statePhase string) (*KILRL13TrialBridgeRequest, error) {
	if expr == "" {
		return nil, errors.New("expression is required")
	}
	if baseline == "" {
		return nil, errors.New("baseline is required")
	}

	h := sha256.New()
	h.Write([]byte(expr))
	h.Write([]byte(baseline))
	digest := hex.EncodeToString(h.Sum(nil))

	hb := sha256.New()
	hb.Write([]byte(baseline))
	bhash := hex.EncodeToString(hb.Sum(nil))

	return &KILRL13TrialBridgeRequest{
		ExprDigest:   digest,
		BaselineHash: bhash,
		Comparator:   comparator,
		Seed:         seed,
		Cost:         cost,
		Metric:       metric,
		Budget:       budget,
		StatePhase:   statePhase,
	}, nil
}
