package historical

import (
    "errors"
    "sort"
)

// CensorReason represents the reason an episode was censored.
type CensorReason int

const (
    // Administrative censoring by system boundary.
    CensorAdministrative CensorReason = iota
    // Censoring due to competing events that may be informative.
    CensorCompeting
    // Unknown or other censoring reason.
    CensorUnknown
)

// Observation represents an episode.
type Observation struct {
    ID       string
    Duration uint64 // non‑negative duration in arbitrary units
    Event    bool   // true if first fill observed
    Censor   CensorReason
}

// KMResult holds the Kaplan‑Meier product‑limit estimate.
type KMResult struct {
    Times    []uint64
    AtRisk   []int
    Events   []int
    Censored []int
    Survival []float64
    // Median is the first time where survival <= 0.5; nil if never reached.
    Median *uint64
    // Flags for inferential issues.
    Invalid bool // malformed IDs or other input errors
    Unknown bool // censoring not administrative
}

// ComputeKM computes the product‑limit estimate over the supplied observations.
// maxN limits the number of observations to consider; if exceeded it returns an error.
func ComputeKM(observations []Observation, maxN int) (KMResult, error) {
    result := KMResult{}
    if len(observations) > maxN {
        return result, errors.New("number of observations exceeds allowable maximum")
    }
    // Validate unique IDs and flag non‑administrative censoring.
    seen := make(map[string]struct{}, len(observations))
    for _, o := range observations {
        if o.ID == "" {
            result.Invalid = true
            return result, errors.New("empty episode ID")
        }
        if _, ok := seen[o.ID]; ok {
            result.Invalid = true
            return result, errors.New("duplicate episode ID")
        }
        seen[o.ID] = struct{}{}
        if o.Censor != CensorAdministrative {
            result.Unknown = true
        }
    }

    // Group observations by duration.
    type bucket struct {
        Events   int
        Censored int
        Total    int
    }
    buckets := make(map[uint64]*bucket)
    for _, o := range observations {
        b, _ := buckets[o.Duration]
        if b == nil {
            b = &bucket{}
            buckets[o.Duration] = b
        }
        b.Total++
        if o.Event {
            b.Events++
        } else {
            b.Censored++
        }
    }

    // Sorted unique durations.
    times := make([]uint64, 0, len(buckets))
    for t := range buckets {
        times = append(times, t)
    }
    sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })

    // Compute survival curve.
    nRisk := len(observations)
    for _, t := range times {
        b := buckets[t]
        result.Times = append(result.Times, t)
        result.AtRisk = append(result.AtRisk, nRisk)
        result.Events = append(result.Events, b.Events)
        result.Censored = append(result.Censored, b.Censored)

        // Events at this duration are processed before censored observations
        // are removed, so the risk set includes same-time censored rows.
        sf := 1.0
        if nRisk > 0 {
            sf -= float64(b.Events) / float64(nRisk)
        }
        lastSurv := 1.0
        if len(result.Survival) != 0 {
            lastSurv = result.Survival[len(result.Survival)-1]
        }
        result.Survival = append(result.Survival, lastSurv*sf)

        // Update risk set after this time.
        nRisk -= b.Total
    }

    // Determine median time.
    for i, surv := range result.Survival {
        if surv <= 0.5 {
            t := result.Times[i]
            result.Median = &t
            break
        }
    }

    return result, nil
}

