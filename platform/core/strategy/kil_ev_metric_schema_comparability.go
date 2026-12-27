package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
)

const (
	KILEV09StatusComparable   = "COMPARABLE"
	KILEV09StatusIncompatible = "INCOMPATIBLE"
	KILEV09StatusUnknown      = "UNKNOWN"
)

type KILEV09Metric struct {
	ID                  string
	SchemaVersion       string
	Scope               string // cross_section / time_series
	ICKind              string // ic / rank_ic
	ICIRConvention      string
	Horizon             string
	Frequency           string
	Support             int
	Weighting           string
	GrossNet            string
	MDDDenominator      string
	TurnoverConvention  string
	SharpeAnnualization string
	RiskFreeConvention  string
	DataID              string
	WorldID             string
	SplitID             string
	CohortID            string
	CostID              string
	Receipt             string
	Value               float64
	Known               bool
	BaselineKnown       bool
}

type KILEV09Comparison struct {
	Status       string
	AllowedDelta float64
	HasDelta     bool
	Reasons      []string
	SchemaDigest string
}

func KILEV09SchemaDigest(m KILEV09Metric) string {
	canonical := []string{m.SchemaVersion, m.Scope, m.ICKind, m.ICIRConvention, m.Horizon,
		m.Frequency, fmt.Sprint(m.Support), m.Weighting, m.GrossNet, m.MDDDenominator,
		m.TurnoverConvention, m.SharpeAnnualization, m.RiskFreeConvention, m.DataID,
		m.WorldID, m.SplitID, m.CohortID, m.CostID}
	body, _ := json.Marshal(canonical)
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

func KILEV09Compare(a, b KILEV09Metric) (KILEV09Comparison, error) {
	out := KILEV09Comparison{Status: KILEV09StatusUnknown, SchemaDigest: KILEV09SchemaDigest(a)}
	if err := KILEV09Validate(a); err != nil {
		return out, err
	}
	if err := KILEV09Validate(b); err != nil {
		return out, err
	}
	if !a.Known || !b.Known || a.Support <= 0 || b.Support <= 0 || a.Receipt == "" || b.Receipt == "" {
		out.Reasons = append(out.Reasons, "missing_knownness_support_or_receipt")
		return out, nil
	}
	fieldsA := []string{a.SchemaVersion, a.Scope, a.ICKind, a.ICIRConvention, a.Horizon,
		a.Frequency, a.Weighting, a.GrossNet, a.MDDDenominator, a.TurnoverConvention,
		a.SharpeAnnualization, a.RiskFreeConvention, a.DataID, a.WorldID, a.SplitID, a.CohortID, a.CostID}
	fieldsB := []string{b.SchemaVersion, b.Scope, b.ICKind, b.ICIRConvention, b.Horizon,
		b.Frequency, b.Weighting, b.GrossNet, b.MDDDenominator, b.TurnoverConvention,
		b.SharpeAnnualization, b.RiskFreeConvention, b.DataID, b.WorldID, b.SplitID, b.CohortID, b.CostID}
	names := []string{"schema", "scope", "ic_kind", "icir", "horizon", "frequency", "weighting",
		"gross_net", "mdd", "turnover", "sharpe_annualization", "risk_free", "data", "world", "split", "cohort", "cost"}
	for i := range fieldsA {
		if fieldsA[i] != fieldsB[i] {
			out.Reasons = append(out.Reasons, "mismatch:"+names[i])
		}
	}
	if a.ID != "" && b.ID != "" && a.ID != b.ID {
		out.Reasons = append(out.Reasons, "mismatch:metric_id")
	}
	if a.Support != b.Support {
		out.Reasons = append(out.Reasons, "mismatch:support")
	}
	if len(out.Reasons) > 0 {
		out.Status = KILEV09StatusIncompatible
		return out, nil
	}
	out.Status = KILEV09StatusComparable
	out.AllowedDelta = b.Value - a.Value
	out.HasDelta = true
	return out, nil
}

func KILEV09Validate(m KILEV09Metric) error {
	if m.SchemaVersion == "" || m.Scope == "" || m.ICKind == "" || m.ICIRConvention == "" ||
		m.Horizon == "" || m.Frequency == "" || m.Weighting == "" || m.GrossNet == "" ||
		m.MDDDenominator == "" || m.TurnoverConvention == "" || m.SharpeAnnualization == "" ||
		m.RiskFreeConvention == "" || m.DataID == "" || m.WorldID == "" || m.SplitID == "" ||
		m.CohortID == "" || m.CostID == "" || m.Support < 0 {
		return errors.New("incomplete metric schema")
	}
	return nil
}
