package historical

import "sort"

const (
	KRAAOAC314SideBuy  = "BUY"
	KRAAOAC314SideSell = "SELL"
)

type KRAAOAC314EventType string

const (
	KRAAOAC314EventTrade KRAAOAC314EventType = "TRADE"
)

// KRAAOAC314Event models a raw execution record.
type KRAAOAC314Event struct {
	ExecutionID string
	OrderID     string
	Side        string
	Qty         int64
	Price       float64
	Timestamp   int64
	Venue       string
	Instrument  string
	Multiplier  float64
	Type        KRAAOAC314EventType
}

// KRAAOAC314Episode represents a continuous position interval for an instrument.
type KRAAOAC314Episode struct {
	StartTime  int64
	EndTime    int64
	Position   int64
	EntryPrice float64
	ExitPrice  float64
	PnL        float64
	Censored   bool
}

// KRAAOAC314Audit reconstructs position episodes from raw events.
type KRAAOAC314Audit struct {
	events []KRAAOAC314Event
}

// NewKRAAOAC314Audit creates a new audit instance.
func NewKRAAOAC314Audit(events []KRAAOAC314Event) *KRAAOAC314Audit {
	return &KRAAOAC314Audit{events: events}
}

func kraaoac314Sign(v int64) int64 {
	if v > 0 {
		return 1
	}
	if v < 0 {
		return -1
	}
	return 0
}

// Process reconstructs episodes per instrument.
func (a *KRAAOAC314Audit) Process() map[string][]KRAAOAC314Episode {
	sort.Slice(a.events, func(i, j int) bool { return a.events[i].Timestamp < a.events[j].Timestamp })
	episodes := make(map[string][]KRAAOAC314Episode)
	positions := make(map[string]int64)

	for _, e := range a.events {
		inst := e.Instrument
		pos := positions[inst]
		sideSign := int64(1)
		if e.Side == KRAAOAC314SideSell {
			sideSign = -1
		}
		delta := sideSign * e.Qty
		newPos := pos + delta

		if pos == 0 && newPos != 0 {
			ep := KRAAOAC314Episode{StartTime: e.Timestamp, EntryPrice: e.Price, Position: newPos}
			episodes[inst] = append(episodes[inst], ep)
		} else if pos != 0 && newPos == 0 {
			idx := len(episodes[inst]) - 1
			ep := episodes[inst][idx]
			ep.EndTime = e.Timestamp
			ep.ExitPrice = e.Price
			ep.PnL = 0
			episodes[inst][idx] = ep
		} else if pos != 0 && newPos != 0 && sideSign != kraaoac314Sign(pos) {
			// reverse direction: close previous episode and start new
			idx := len(episodes[inst]) - 1
			ep := episodes[inst][idx]
			ep.EndTime = e.Timestamp
			ep.ExitPrice = e.Price
			ep.Censored = true
			episodes[inst][idx] = ep
			// new episode starts with full magnitude of the current trade
			newEpisodePos := sideSign * e.Qty
			newEp := KRAAOAC314Episode{StartTime: e.Timestamp, EntryPrice: e.Price, Position: newEpisodePos}
			episodes[inst] = append(episodes[inst], newEp)
		} else if pos != 0 && newPos != 0 {
			idx := len(episodes[inst]) - 1
			ep := episodes[inst][idx]
			ep.Position = newPos
			episodes[inst][idx] = ep
		}
		positions[inst] = newPos
	}
	return episodes
}
