package ktb

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// State represents the stage of the publish journal.
// Zero value is Unknown.
type KILJournalState int

const (
	Unknown KILJournalState = iota
	Prepared
	CardVisible
	BoardVisible
	Acked
)

// KILPublishJournal represents a staged publish of a card to the KIL board.
// It keeps the operation identifiers, the card identifier, the double digest of the
// card payload, the expected board version, and the current state.  All state
// transitions are validated; invalid transitions return an error.
// The implementation is intentionally stateless outside the struct and is
// confined to the in‑memory lifetime used by tests.
//
// Note: The implementation purposefully does not persist data to
// disk or external storage.  All fields are kept in memory.
//
//  opID          – operation ID binding the transaction.
//  cardNumber    – official card number used for tracking.
//  digest        – hex‑encoded double‑SHA256 of card payload.
//  boardVersion  – expected board version that will appear after
//                  the card is visible.
//  state         – progress within the publish process.
//
// The API mirrors the four-step workflow required.
//
// The digest is calculated during construction and is immutable.
// The card payload is not stored; only its digest is required for later
// comparison during tests.

type KILPublishJournal struct {
	opID         string
	cardNumber   string
	digest       string
	boardVersion int
	state        KILJournalState
}

// NewJournal creates a new publish journal from the supplied data.
// The payload is double‑SHA256 hashed to produce digest.
func NewJournal(opID, cardNumber string, payload []byte, boardVersion int) (*KILPublishJournal, error) {
	if opID == "" {
		return nil, fmt.Errorf("opID is required")
	}
	if cardNumber == "" {
		return nil, fmt.Errorf("cardNumber is required")
	}
	if payload == nil {
		return nil, fmt.Errorf("payload is required")
	}
	if boardVersion <= 0 {
		return nil, fmt.Errorf("boardVersion must be positive")
	}

	h1 := sha256.Sum256(payload)
	h2 := sha256.Sum256(h1[:])
	digest := hex.EncodeToString(h2[:])

	return &KILPublishJournal{
		opID:         opID,
		cardNumber:   cardNumber,
		digest:       digest,
		boardVersion: boardVersion,
		state:        Unknown,
	}, nil
}

// Prepare marks the journal as prepared.  It must be called before any
// transition to a visible state.
func (j *KILPublishJournal) Prepare() error {
	if j.state != Unknown {
		return fmt.Errorf("prepare can only be called once")
	}
	j.state = Prepared
	return nil
}

// ShowCard transitions the journal from Prepared to CardVisible.
func (j *KILPublishJournal) ShowCard() error {
	if j.state != Prepared {
		return fmt.Errorf("showCard requires state Prepared, got %v", j.state)
	}
	j.state = CardVisible
	return nil
}

// ShowBoard transitions the journal from CardVisible to BoardVisible.
func (j *KILPublishJournal) ShowBoard() error {
	if j.state != CardVisible {
		return fmt.Errorf("showBoard requires state CardVisible, got %v", j.state)
	}
	j.state = BoardVisible
	return nil
}

// Ack transitions the journal from BoardVisible to Acked.
func (j *KILPublishJournal) Ack() error {
	if j.state != BoardVisible {
		return fmt.Errorf("ack requires state BoardVisible, got %v", j.state)
	}
	j.state = Acked
	return nil
}

// State returns the current state of the journal.
func (j *KILPublishJournal) State() KILJournalState {
	return j.state
}

// Digest returns the stored double‑SHA256 digest string.
func (j *KILPublishJournal) Digest() string {
	return j.digest
}

// BoardVersion returns the expected board version.
func (j *KILPublishJournal) BoardVersion() int {
	return j.boardVersion
}

// ID returns the operation ID.
func (j *KILPublishJournal) ID() string {
	return j.opID
}

// CardNumber returns the card number.
func (j *KILPublishJournal) CardNumber() string {
	return j.cardNumber
}
