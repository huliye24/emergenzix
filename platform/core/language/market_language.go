package language

import (
	"encoding/json"
	"errors"
	"time"
)

// Direction represents a trading direction.
type Direction string

const (
	DirBuy   Direction = "buy"
	DirSell  Direction = "sell"
	DirShort Direction = "short"
	DirCover Direction = "cover"
)

// IsValid checks if the direction is one of known values.
func (d Direction) IsValid() bool {
	switch d {
	case DirBuy, DirSell, DirShort, DirCover:
		return true
	}
	return false
}

// Status represents the processing status of a language term.
type Status string

const (
	StatPending  Status = "pending"
	StatApproved Status = "approved"
	StatRejected Status = "rejected"
)

// IsValid checks if the status is one of known values.
func (s Status) IsValid() bool {
	switch s {
	case StatPending, StatApproved, StatRejected:
		return true
	}
	return false
}

// MarketLanguageTerm defines a single term in a language event.
type MarketLanguageTerm struct {
	Symbol       string    `json:"symbol"`
	Direction    Direction `json:"direction"`
	Cycle        string    `json:"cycle"`
	BarClose     time.Time `json:"bar_close"`
	AvailableAt  time.Time `json:"available_at"`
	Reference    string    `json:"reference"`
	EvidenceHash string    `json:"evidence_hash"`
	Status       Status    `json:"status"`
}

// MarketLanguageEvent groups terms under a versioned event.
type MarketLanguageEvent struct {
	Version int                  `json:"version"`
	Terms   []MarketLanguageTerm `json:"terms"`
}

// Validate verifies the integrity of a MarketLanguageEvent.
func (e *MarketLanguageEvent) Validate() error {
	if e == nil {
		return errors.New("event is nil")
	}
	if e.Version != 1 {
		return errors.New("unknown version")
	}
	if len(e.Terms) == 0 {
		return errors.New("terms missing")
	}
	firstSymbol := e.Terms[0].Symbol
	for _, t := range e.Terms {
		if t.Symbol == "" {
			return errors.New("term symbol missing")
		}
		if t.Symbol != firstSymbol {
			return errors.New("mixed symbols in terms")
		}
		if !t.Direction.IsValid() {
			return errors.New("invalid direction")
		}
		if !t.Status.IsValid() {
			return errors.New("invalid status")
		}
		if t.BarClose.IsZero() {
			return errors.New("missing bar_close")
		}
		if t.AvailableAt.IsZero() {
			return errors.New("missing available_at")
		}
		if t.EvidenceHash == "" {
			return errors.New("evidence_hash missing")
		}
	}
	return nil
}

// MarshalJSON implements custom JSON marshaling for the event.
func (e MarketLanguageEvent) MarshalJSON() ([]byte, error) {
	type Alias MarketLanguageEvent
	return json.Marshal((*Alias)(&e))
}

// UnmarshalJSON implements custom JSON unmarshaling for the event.
func (e *MarketLanguageEvent) UnmarshalJSON(data []byte) error {
	type Alias MarketLanguageEvent
	if err := json.Unmarshal(data, (*Alias)(e)); err != nil {
		return err
	}
	return nil
}
