package historical

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
)

type HistExperimentAttempt struct {
	Request, Attempt, Worker, Build string
	Generation                      uint64
}

func (a HistExperimentAttempt) Valid() bool {
	return a.Generation > 0 && a.Request != "" && a.Attempt != "" && a.Worker != "" && a.Build != ""
}
func (a HistExperimentAttempt) Reusable(b HistExperimentAttempt) bool {
	return a.Valid() && b.Valid() && a.Build == b.Build
}
func HistExperimentKey(r HistRequestV1) (string, error) {
	if err := r.Validate(); err != nil {
		return "", err
	}
	for _, name := range []string{"market", "policy", "costs"} {
		if strings.TrimSpace(r.InputSummaries[name]) == "" {
			return "", fmt.Errorf("missing %s", name)
		}
	}
	if r.DataCutoff <= 0 || r.DataCutoff < r.Start.Unix() || r.Seed == "" {
		return "", fmt.Errorf("invalid cutoff or seed")
	}
	// Normalize business identity independently of dispatch and compute budget.
	r.RequestID = "logical"
	r.Source = "research"
	r.Budget = 0
	r.Start = r.Start.UTC()
	r.End = r.End.UTC()
	raw, e := json.Marshal(r)
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", sha256.Sum256(raw)), nil
}
