package historical

import (
	"bytes"
	"encoding/json"
	"errors"
	"time"
)

// HistRequestV1 defines a strict request for historical simulation replay.
// The fields are required and validated on both struct creation and JSON
// unmarshalling. Unmarshalling rejects unknown fields and validates the
// logical consistency of the request.
//
// All numeric fields are expressed in units appropriate for the
// domain: time.Time for timestamps, float64 for monetary amounts and
// risk values, and int64 for compact cut‑off bounds.

type HistRequestV1 struct {
	RequestID string `json:"request_id"`
	Source    string `json:"source"`
	Purpose   string `json:"purpose"`
	// Single coin contract identifier, e.g. "BTCUSD"
	Contract string `json:"contract"`
	// UTC half‑open interval [Start, End)
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
	// Data visibility cutoff, expressed as unix seconds from epoch.
	// Must be <= End.
	DataCutoff      int64   `json:"data_cutoff"`
	StrategyVersion string  `json:"strategy_version"`
	EngineVersion   string  `json:"engine_version"`
	Fee             float64 `json:"fee"`
	Risk            float64 `json:"risk"`
	Seed            string  `json:"seed"`
	Budget          float64 `json:"budget"`
	// InputSummaries holds abstract summaries of each input set used.
	InputSummaries map[string]string `json:"input_summaries"`
}

// rawHistRequestV1 is an intermediate representation used for JSON unmarshalling
// to avoid recursive calls to HistRequestV1.UnmarshalJSON.
// It contains the same fields but has no methods, so the standard library
// will unmarshal directly into it.
type rawHistRequestV1 struct {
	RequestID       string            `json:"request_id"`
	Source          string            `json:"source"`
	Purpose         string            `json:"purpose"`
	Contract        string            `json:"contract"`
	Start           time.Time         `json:"start"`
	End             time.Time         `json:"end"`
	DataCutoff      int64             `json:"data_cutoff"`
	StrategyVersion string            `json:"strategy_version"`
	EngineVersion   string            `json:"engine_version"`
	Fee             float64           `json:"fee"`
	Risk            float64           `json:"risk"`
	Seed            string            `json:"seed"`
	Budget          float64           `json:"budget"`
	InputSummaries  map[string]string `json:"input_summaries"`
}

// Validate checks that the request satisfies the invariant rules
// required by the history replay contract.
func (h *HistRequestV1) Validate() error {
	if h.RequestID == "" {
		return errors.New("request_id cannot be empty")
	}
	if h.Source == "" {
		return errors.New("source cannot be empty")
	}
	if h.Purpose == "" {
		return errors.New("purpose cannot be empty")
	}
	if h.Contract == "" {
		return errors.New("contract cannot be empty")
	}
	if h.StrategyVersion == "" || h.EngineVersion == "" {
		return errors.New("strategy and engine versions must be specified")
	}
	if !h.Start.Before(h.End) {
		return errors.New("start must be strictly before end")
	}
	if h.DataCutoff > h.End.Unix() {
		return errors.New("data_cutoff must not exceed end timestamp")
	}
	if h.Fee < 0 {
		return errors.New("fee cannot be negative")
	}
	if h.Risk < 0 {
		return errors.New("risk cannot be negative")
	}
	if h.Budget < 0 {
		return errors.New("budget cannot be negative")
	}
	return nil
}

// UnmarshalJSON implements strict JSON unmarshaling: unknown fields are
// rejected and the resulting struct is validated.
func (h *HistRequestV1) UnmarshalJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var raw rawHistRequestV1
	if err := dec.Decode(&raw); err != nil {
		return err
	}
	// Copy decoded fields into the target struct
	h.RequestID = raw.RequestID
	h.Source = raw.Source
	h.Purpose = raw.Purpose
	h.Contract = raw.Contract
	h.Start = raw.Start
	h.End = raw.End
	h.DataCutoff = raw.DataCutoff
	h.StrategyVersion = raw.StrategyVersion
	h.EngineVersion = raw.EngineVersion
	h.Fee = raw.Fee
	h.Risk = raw.Risk
	h.Seed = raw.Seed
	h.Budget = raw.Budget
	h.InputSummaries = raw.InputSummaries

	return h.Validate()
}

// MarshalJSON delegates to the standard library after validation.
func (h *HistRequestV1) MarshalJSON() ([]byte, error) {
	if err := h.Validate(); err != nil {
		return nil, err
	}
	type histRequestV1Alias HistRequestV1
	return json.Marshal((*histRequestV1Alias)(h))
}
