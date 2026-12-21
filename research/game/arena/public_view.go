// Package arena provides a view of rival market data for game simulation.
// It exposes only anonymized public information while filtering events
// based on decision ticks.
package arena

import "sort"

// RawEvent represents a synthetic tape event coming from the simulator.
// All fields are provided, but the public view will only expose a subset.
// It is exported so that tests can construct it directly.
type RawEvent struct {
    OccurredTick          int
    DeliveredTick         int
    DecisionTick          int
    Price                 float64
    VolumeSignedPublic    int64
    Depth                 string
    TraderID              string
    PrivatePosition       int
    HiddenPolicy          string
    PriorFills            []string
}

// RivalEvent is the public-facing event that only contains anonymized
// data suitable for rivals. It exposes only the price, signed public
// volume, depth information and the trader’s own prior fills.
type RivalEvent struct {
    Price                 float64
    VolumeSignedPublic    int64
    Depth                 string
    PriorFills            []string
}

// BuildRivalView filters the supplied events based on the decision tick
// and returns a slice of RivalEvent sorted first by DeliveredTick and
// then by OccurredTick. The function copies visible data to ensure that
// subsequent mutation of the original events does not affect the output.
func BuildRivalView(events []RawEvent, decisionTick int) []RivalEvent {
    // Step 1: filter events.
    filtered := make([]RawEvent, 0, len(events))
    for _, e := range events {
        if e.DeliveredTick <= decisionTick && e.OccurredTick <= decisionTick {
            filtered = append(filtered, e)
        }
    }

    // Step 2: stable sort by DeliveredTick then OccurredTick.
    sort.SliceStable(filtered, func(i, j int) bool {
        if filtered[i].DeliveredTick != filtered[j].DeliveredTick {
            return filtered[i].DeliveredTick < filtered[j].DeliveredTick
        }
        return filtered[i].OccurredTick < filtered[j].OccurredTick
    })

    // Step 3: copy into public structure.
    out := make([]RivalEvent, 0, len(filtered))
    for _, e := range filtered {
        // Deep copy PriorFills slice.
        pfCopy := make([]string, len(e.PriorFills))
        copy(pfCopy, e.PriorFills)
        out = append(out, RivalEvent{
            Price:              e.Price,
            VolumeSignedPublic: e.VolumeSignedPublic,
            Depth:              e.Depth,
            PriorFills:         pfCopy,
        })
    }
    return out
}
