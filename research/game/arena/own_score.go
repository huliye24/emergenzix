package arena

import (
    "errors"
    "math/big"
)

// OwnScore provides utilities to compute a seat's realised integer score.
// The package uses the "OwnScore" prefix for exported symbols.
// It intentionally contains only pure functions with no external dependencies.
// The Score function calculates the integer reward for a closed round‑trip
// position using the formula:
//
//   reward = lots * (exitTick - entryTick) - (entryFee + exitFee)
//
// The following edge cases cause an error:
//   - Open position (exitTick == 0)
//   - Negative fees
//   - Zero cash‑flow position (reward == 0)
//   - Integer overflow during calculation.
// Positive rewards represent gains; negative rewards represent losses.

type OwnScore struct{}

// NewOwnScore returns a new instance.
func NewOwnScore() *OwnScore { return &OwnScore{} }

// Score computes the realised score for a closed round‑trip.
// All inputs are int64.
func (o *OwnScore) Score(entryTick, exitTick, lots, entryFee, exitFee int64) (int64, error) {
    if exitTick == 0 {
        return 0, errors.New("open position: exit tick not set")
    }
    if entryFee < 0 || exitFee < 0 {
        return 0, errors.New("invalid negative fee")
    }
    diff := exitTick - entryTick
    prod, ok := safeMulInt64(lots, diff)
    if !ok {
        return 0, errors.New("overflow during multiplication")
    }
    feeSum, ok := safeAddInt64(entryFee, exitFee)
    if !ok {
        return 0, errors.New("overflow during fee addition")
    }
    reward, ok := safeSubInt64(prod, feeSum)
    if !ok {
        return 0, errors.New("overflow during reward calculation")
    }
    if reward == 0 {
        return 0, errors.New("zero cash flow position not allowed")
    }
    return reward, nil
}

func safeAddInt64(a, b int64) (int64, bool) {
    res := new(big.Int).Add(big.NewInt(a), big.NewInt(b))
    return res.Int64(), res.IsInt64()
}

func safeSubInt64(a, b int64) (int64, bool) {
    res := new(big.Int).Sub(big.NewInt(a), big.NewInt(b))
    return res.Int64(), res.IsInt64()
}

func safeMulInt64(a, b int64) (int64, bool) {
    res := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
    return res.Int64(), res.IsInt64()
}
