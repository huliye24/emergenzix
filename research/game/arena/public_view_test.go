package arena

import "testing"

func TestBuildRivalView(t *testing.T) {
    baseEvents := []RawEvent{
        {
            OccurredTick:       1,
            DeliveredTick:      1,
            DecisionTick:       2,
            Price:              100.5,
            VolumeSignedPublic: 10,
            Depth:              "1x",
            TraderID:           "traderA",
            PrivatePosition:    5,
            HiddenPolicy:       "policyA",
            PriorFills:         []string{"fill1"},
        },
        {
            OccurredTick:       2,
            DeliveredTick:      2,
            DecisionTick:       2,
            Price:              101.0,
            VolumeSignedPublic: 20,
            Depth:              "2x",
            TraderID:           "traderB",
            PrivatePosition:    3,
            HiddenPolicy:       "policyB",
            PriorFills:         []string{"fill2", "fill3"},
        },
        // Late event – should be filtered out
        {
            OccurredTick:       3,
            DeliveredTick:      3,
            DecisionTick:       2,
            Price:              102.0,
            VolumeSignedPublic: 30,
            Depth:              "3x",
            TraderID:           "traderC",
            PrivatePosition:    1,
            HiddenPolicy:       "policyC",
            PriorFills:         []string{"fill4"},
        },
    }

    // Boundary test – include event with DeliveredTick == DecisionTick
    view := BuildRivalView(baseEvents, 2)
    if len(view) != 2 {
        t.Fatalf("expected 2 events in view, got %d", len(view))
    }
    if view[0].Price != 100.5 || view[1].Price != 101.0 {
        t.Fatalf("unexpected order or prices: %+v", view)
    }

    // Test that mutation of original events does not affect view
    baseEvents[0].TraderID = "hacked"
    baseEvents[0].PrivatePosition = 999
    baseEvents[0].PriorFills[0] = "malicious"

    // View should remain unchanged
    if view[0].PriorFills[0] != "fill1" {
        t.Fatalf("view was affected by mutation of original event, got %+v", view[0].PriorFills)
    }

    // Test shuffled input order
    shuffled := []RawEvent{baseEvents[1], baseEvents[0]}
    viewShuffled := BuildRivalView(shuffled, 2)
    if viewShuffled[0].Price != 100.5 || viewShuffled[1].Price != 101.0 {
        t.Fatalf("shuffled input did not produce stable output order, got: %+v", viewShuffled)
    }
}
