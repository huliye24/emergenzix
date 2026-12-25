package domain

import (
    "encoding/hex"
    "errors"
    "fmt"
    "strings"
)

// ContractVersion for KSLClosedObservation.
const ContractVersionKslClosedObservation = "ksl-closed-observation.v1"

// KSLClosedObservation is a read‑only snapshot of a closed position.
// It is used by multiple subsystems (feature and paper) to agree on the same
// observation with shared semantics.
//
// The struct is intentionally lightweight and uses only the Go stdlib.
// Validation logic is very defensive to avoid silent data corruption.
// Since there is no mutation, exported fields are not marked with tags –
// callers marshal as needed.
//
// Note: DataHash is a caller-supplied SHA‑256 hash of the provenance
// data; it is not verified here.
//
// Source must be one of: synthetic, historical, paper.
// Label must be a six‑digit binary string representing State.
// Trend values are up/down/range/unknown.
// Side is one of the domain.Side enum values, derived from the collection
// logic.
//
// The validation behaviour matches the intersection of the State logic
// and the trend logic. If both 1‑d and 4‑h trend are "up" the side must be
// Long. If both are "down" the side must be Short. Otherwise the side must
// be Flat.
//
// All timestamps must be > 0 and CloseMs <= AsOfMs.
// DataHash must be a 64‑hex character string.
// ContractVersion must match the constant.
//
// Returns an error describing the first validation failure.
//
// All validation is performed in this method – no external dependencies.
// The implementation purposely avoids allocation beyond string buffers.
//
// Example usage:
//
//     obs := KSLClosedObservation{ /* fields */ }
//     if err := obs.Validate(); err != nil { ... }

// KSLClosedObservation represents a closed position observation.
// It is read‑only after construction.
//
// Deprecated: It is intended for cross‑module communication only.
//
// No comments on field names are intended for brevity.
//
// The struct intentionally contains minimal validation in‐place of
// annotations to keep the interface simple.
//
type KSLClosedObservation struct {
    Instrument        string
    AsOfMs            int64
    CloseMs           int64
    State             int
    Label             string
    Side              Side
    Trend1D           string
    Trend4H           string
    Source            string
    DataHash          string
    ContractVersion   string
}

// AllowedSource is the set of valid sources.
var AllowedSource = map[string]struct{}{
    "synthetic":   {},
    "historical":  {},
    "paper":       {},
}

// allowedTrendValues contains the set of valid trend strings.
var allowedTrendValues = map[string]struct{}{
    "up":     {},
    "down":   {},
    "range":  {},
    "unknown": {},
}

// Validate checks that the observation is well‑formed.
func (o *KSLClosedObservation) Validate() error {
    if o == nil {
        return errors.New("nil observation")
    }
    if strings.TrimSpace(o.Instrument) == "" {
        return errors.New("blank instrument")
    }
    if o.AsOfMs <= 0 || o.CloseMs <= 0 {
        return errors.New("nonpositive timestamps")
    }
    if o.CloseMs > o.AsOfMs {
        return errors.New("close time after asof time")
    }
    if o.State < 0 || o.State > 63 {
        return errors.New("state out of 0..63 bounds")
    }
    // Validate label: must be 6 binary digits and equal to state.
    if len(o.Label) != 6 {
        return errors.New("label must be 6 digits")
    }
    lbl := o.Label
    for _, r := range lbl {
        if r != '0' && r != '1' {
            return errors.New("label must be binary")
        }
    }
    // Convert state to binary string.
    expectedLabel := fmt.Sprintf("%06b", o.State)
    if lbl != expectedLabel {
        return errors.New("label does not match state")
    }
    // Validate side.
    switch o.Side {
    case Flat, Long, Short:
        // ok
    default:
        return errors.New("invalid side")
    }
    // Validate trends.
    if _, ok := allowedTrendValues[o.Trend1D]; !ok {
        return errors.New("invalid Trend1D value")
    }
    if _, ok := allowedTrendValues[o.Trend4H]; !ok {
        return errors.New("invalid Trend4H value")
    }
    // State64 bits 0 and 1 encode whether the 1d/4h trends are up.
    if (o.Label[0] == '1') != (o.Trend1D == "up") {
        return errors.New("label bit 0 does not match Trend1D up bit")
    }
    if (o.Label[1] == '1') != (o.Trend4H == "up") {
        return errors.New("label bit 1 does not match Trend4H up bit")
    }
    // Cross‑check trends against side.
    if o.Trend1D == "up" && o.Trend4H == "up" {
        if o.Side != Long {
            return errors.New("trends up/up require side Long")
        }
    } else if o.Trend1D == "down" && o.Trend4H == "down" {
        if o.Side != Short {
            return errors.New("trends down/down require side Short")
        }
    } else {
        if o.Side != Flat {
            return errors.New("trends not both up or down require side Flat")
        }
    }
    // Validate source against a fixed set; the exported map is informational
    // only and must not be able to widen the accepted source whitelist.
    switch o.Source {
    case "synthetic", "historical", "paper":
    default:
        return errors.New("invalid source")
    }
    // Validate data hash: 64 hex characters.
    if len(o.DataHash) != 64 {
        return errors.New("data hash length != 64")
    }
    if _, err := hex.DecodeString(o.DataHash); err != nil {
        return fmt.Errorf("data hash not hex: %w", err)
    }
    // Validate contract version.
    if o.ContractVersion != ContractVersionKslClosedObservation {
        return errors.New("contract version mismatch")
    }
    return nil
}
