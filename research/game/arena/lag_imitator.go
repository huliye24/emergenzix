package arena

// LagImitator tracks historical signs (labels) for each cue (0-63) and predicts the next sign
// based on the majority of past observations. It requires at least two observations to make a
// prediction; otherwise it abstains. In case of a tie it also abstains.

// Sign represents the label value, either +1 or -1.
const (
    SignPositive = 1
    SignNegative = -1
)

// LagImitator maintains separate counts for each cue.
// It is designed for use in tests and small simulations; no concurrency support.
// The exported prefix is unique (LagImitator) as required.

type LagImitator struct {
    pos [64]int
    neg [64]int
}

// Learn records a sign (+1 or -1) for the given cue index (0-63). Invalid indices or signs are ignored.
func (li *LagImitator) Learn(cue int, sign int) {
    if cue < 0 || cue >= 64 {
        return
    }
    switch sign {
    case SignPositive:
        li.pos[cue]++
    case SignNegative:
        li.neg[cue]++
    default:
        // ignore unexpected sign
    }
}

// Predict returns the predicted sign for the given cue based on majority of past observations.
// The second return value indicates whether a prediction could be made (true) or if it abstains.
func (li *LagImitator) Predict(cue int) (int, bool) {
    if cue < 0 || cue >= 64 {
        return 0, false
    }
    total := li.pos[cue] + li.neg[cue]
    if total < 2 {
        return 0, false
    }
    if li.pos[cue] > li.neg[cue] {
        return SignPositive, true
    }
    if li.neg[cue] > li.pos[cue] {
        return SignNegative, true
    }
    // tie
    return 0, false
}

