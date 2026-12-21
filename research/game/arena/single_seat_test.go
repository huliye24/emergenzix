package arena

import "testing"

func generateSeats(n int) []Seat {
    // generate n-1 rival seats, plus one ours
    seats := make([]Seat, 0, n)
    for i := 0; i < n-1; i++ {
        seats = append(seats, Seat{ID: "Rival" + string(rune('A'+i)), Type: SeatRival})
    }
    seats = append(seats, Seat{ID: "Our", Type: SeatOur, StrategyFamily: "family", Code: "code", WeightDigest: "digest"})
    return seats
}

func TestValidateValid(t *testing.T) {
    tests := []int{2, 5, 9}
    for _, n := range tests {
        a := Arena{Seats: generateSeats(n)}
        if err := a.Validate(); err != nil {
            t.Errorf("valid arena with %d seats failed validation: %v", n, err)
        }
    }
}

func TestValidateInvalid(t *testing.T) {
    // duplicate OUR seats
    a := Arena{Seats: []Seat{{ID: "Our1", Type: SeatOur, StrategyFamily: "fam", Code: "code", WeightDigest: "dig"}, {ID: "Our2", Type: SeatOur, StrategyFamily: "fam", Code: "code", WeightDigest: "dig"}}}
    if err := a.Validate(); err == nil {
        t.Error("duplicate OUR seats should fail validation")
    }
    // missing OUR
    a = Arena{Seats: []Seat{{ID: "R1", Type: SeatRival}}}
    if err := a.Validate(); err == nil {
        t.Error("arena missing OUR should fail validation")
    }
    // rival seat with strategy data
    a = Arena{Seats: []Seat{{ID: "R1", Type: SeatRival, StrategyFamily: "fam"}}}
    if err := a.Validate(); err == nil {
        t.Error("rival seat with strategy should fail validation")
    }
}

