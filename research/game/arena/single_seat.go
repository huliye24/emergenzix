package arena

import (
    "errors"
    "fmt"
    "os"
    "os/exec"
    "strings"
)

// SeatType represents the type of a seat in the arena.
type SeatType string

const (
    SeatOur   SeatType = "OUR"
    SeatRival SeatType = "RIVAL"
)

// Seat represents a participant seat with optional strategy metadata.
// Only the OUR seat is allowed to reference strategy family, code, or weight digest.
// The fields StrategyFamily, Code, and WeightDigest are empty strings for RIVAL seats.
// The ID field must be unique across all seats.
// All IDs are trimmed of whitespace.
// Aliases are considered duplicate IDs.
// "Official", "Feed", and "Scorer" seats are not represented here; they are simply not counted.
type Seat struct {
    ID             string
    Type           SeatType
    StrategyFamily string
    Code           string
    WeightDigest   string
}

// Arena represents a game arena with multiple seats.
// The seats slice must contain at least two seats, one of which must be OUR.
// The remaining seats must be RIVAL.
// No duplicate IDs or duplicated OUR seats are allowed.
// Ban duplicate strategy data for non-OUR seats.
// Ban empty IDs.
// Ban empty strategy fields for the OUR seat.
type Arena struct {
    Seats []Seat
}

// Validate checks that the arena configuration satisfies the rules described in the task.
func (a *Arena) Validate() error {
    if len(a.Seats) < 2 {
        return errors.New("arena must have at least two seats")
    }
    idSet := make(map[string]struct{})
    ourCount := 0
    for i, s := range a.Seats {
        id := strings.TrimSpace(s.ID)
        if id == "" {
            return fmt.Errorf("seat %d has empty ID", i)
        }
        if _, exists := idSet[id]; exists {
            return fmt.Errorf("duplicate seat ID %q", id)
        }
        idSet[id] = struct{}{}
        switch s.Type {
        case SeatOur:
            ourCount++
            if s.StrategyFamily == "" || s.Code == "" || s.WeightDigest == "" {
                return fmt.Errorf("OUR seat %q must reference strategy family, code, and weight digest", id)
            }
        case SeatRival:
            if s.StrategyFamily != "" || s.Code != "" || s.WeightDigest != "" {
                return fmt.Errorf("rival seat %q should not have strategy data", id)
            }
        default:
            return fmt.Errorf("seat %q has unknown type %q", id, s.Type)
        }
    }
    if ourCount != 1 {
        return fmt.Errorf("arena must have exactly one OUR seat, found %d", ourCount)
    }
    return nil
}

// RunTest is a helper that executes a Go test binary with the provided arguments.
// This is intended for use by the KTB harness.
func RunTest(args ...string) (string, error) {
    cmd := exec.Command("go", args...)
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    if err := cmd.Run(); err != nil {
        return "", err
    }
    return "", nil
}
