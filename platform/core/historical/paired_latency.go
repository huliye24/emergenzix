package historical

import "errors"

// LatencyRow is one row of a paired latency attribution opportunity.
// Outcome is filled, no_fill or skip. no_fill/skip are observed zero
// outcomes: they remain part of the four-row pairing and are never dropped.
type LatencyRow struct {
	PairID  string
	Symbol  string
	Arm     string
	Delay   string
	Outcome string
	NetBP   int64
}

type LatencyDelta struct {
	FastBP  int64
	SlowBP  int64
	DecayBP int64
}

func AttributeLatency(rows []LatencyRow) (LatencyDelta, error) {
	var delta LatencyDelta
	if len(rows) == 0 {
		return delta, errors.New("no latency rows provided")
	}
	var pairID, symbol string
	var values [4]int64
	var presence uint8
	for idx, r := range rows {
		if r.PairID == "" {
			return delta, errors.New("PairID is required")
		}
		if r.Symbol == "" {
			return delta, errors.New("Symbol is required")
		}
		if r.NetBP < -1_000_000 || r.NetBP > 1_000_000 {
			return delta, errors.New("NetBP out of range")
		}
		if r.Outcome != "filled" && r.Outcome != "no_fill" && r.Outcome != "skip" {
			return delta, errors.New("unknown outcome")
		}
		if (r.Outcome == "no_fill" || r.Outcome == "skip") && r.NetBP != 0 {
			return delta, errors.New("no_fill or skip must have NetBP zero")
		}
		if idx == 0 {
			pairID, symbol = r.PairID, r.Symbol
		} else if r.PairID != pairID || r.Symbol != symbol {
			return delta, errors.New("mixed PairID or Symbol")
		}
		key := r.Arm + r.Delay
		var slot uint8
		switch key {
		case "BF":
			slot = 0
		case "BS":
			slot = 1
		case "CF":
			slot = 2
		case "CS":
			slot = 3
		default:
			return delta, errors.New("unknown Arm or Delay combination")
		}
		bit := uint8(1) << slot
		if presence&bit != 0 {
			return delta, errors.New("duplicate Arm+Delay combination")
		}
		// No dropped rows: a no_fill/skip is the observed zero outcome.
		values[slot] = r.NetBP
		presence |= bit
	}
	if presence != 0b1111 {
		return delta, errors.New("exactly four rows required")
	}
	delta.FastBP = values[2] - values[0]
	delta.SlowBP = values[3] - values[1]
	delta.DecayBP = delta.FastBP - delta.SlowBP
	return delta, nil
}
