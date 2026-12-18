package core

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const EventSchemaVersion = "runtime.event.v1"

// Event is an immutable audit/event record. Hash is the SHA-256 of the
// canonical JSON representation with Hash omitted; PrevHash chains events.
type Event struct {
	SchemaVersion string          `json:"schema_version"`
	Sequence      uint64          `json:"sequence"`
	ID            string          `json:"id"`
	Type          string          `json:"type"`
	OccurredAt    string          `json:"occurred_at"`
	Producer      string          `json:"producer"`
	CorrelationID string          `json:"correlation_id,omitempty"`
	Payload       json.RawMessage `json:"payload"`
	PrevHash      string          `json:"prev_hash"`
	Hash          string          `json:"hash"`
}

type AppendInput struct {
	ID            string
	Type          string
	OccurredAt    time.Time
	Producer      string
	CorrelationID string
	Payload       json.RawMessage
}

// Log is an append-only JSONL event log. It fails closed on any corrupt or
// non-contiguous existing record. It is intended for a single writer process;
// cross-process mutual exclusion must be supplied by the task lease layer.
type Log struct {
	path     string
	mu       sync.Mutex
	sequence uint64
	lastHash string
	ids      map[string]bool
}

func Open(path string) (*Log, error) {
	if path == "" {
		return nil, errors.New("empty event log path")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	l := &Log{path: path, ids: map[string]bool{}}
	events, err := readEvents(path)
	if err != nil {
		return nil, err
	}
	var prev string
	for i, ev := range events {
		if ev.SchemaVersion != EventSchemaVersion {
			return nil, fmt.Errorf("event %d unsupported schema %q", i, ev.SchemaVersion)
		}
		if ev.Sequence != uint64(i+1) {
			return nil, fmt.Errorf("event %d bad sequence %d", i, ev.Sequence)
		}
		if ev.PrevHash != prev {
			return nil, fmt.Errorf("event %d broken hash chain", i)
		}
		if ev.Hash != computeHash(ev) {
			return nil, fmt.Errorf("event %d hash mismatch", i)
		}
		if ev.ID == "" || l.ids[ev.ID] {
			return nil, fmt.Errorf("event %d invalid or duplicate id", i)
		}
		l.ids[ev.ID] = true
		l.sequence = ev.Sequence
		l.lastHash = ev.Hash
		prev = ev.Hash
	}
	return l, nil
}

func (l *Log) Append(in AppendInput) (Event, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if in.Type == "" || in.Producer == "" {
		return Event{}, errors.New("type and producer are required")
	}
	if len(in.Payload) == 0 {
		in.Payload = json.RawMessage(`{}`)
	}
	if !json.Valid(in.Payload) {
		return Event{}, errors.New("payload is not valid JSON")
	}
	if in.ID == "" {
		id, err := newID()
		if err != nil {
			return Event{}, err
		}
		in.ID = id
	}
	if l.ids[in.ID] {
		return Event{}, fmt.Errorf("duplicate event id %q", in.ID)
	}
	at := in.OccurredAt
	if at.IsZero() {
		at = time.Now().UTC()
	}
	ev := Event{
		SchemaVersion: EventSchemaVersion,
		Sequence:      l.sequence + 1,
		ID:            in.ID,
		Type:          in.Type,
		OccurredAt:    at.UTC().Format(time.RFC3339Nano),
		Producer:      in.Producer,
		CorrelationID: in.CorrelationID,
		Payload:       in.Payload,
		PrevHash:      l.lastHash,
	}
	ev.Hash = computeHash(ev)
	line, err := json.Marshal(ev)
	if err != nil {
		return Event{}, err
	}
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return Event{}, err
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		return Event{}, err
	}
	if err := f.Sync(); err != nil {
		return Event{}, err
	}
	l.sequence = ev.Sequence
	l.lastHash = ev.Hash
	l.ids[ev.ID] = true
	return ev, nil
}

func (l *Log) ReadAll() ([]Event, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return readEvents(l.path)
}

func (l *Log) LastHash() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.lastHash
}

func (l *Log) Sequence() uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.sequence
}

func readEvents(path string) ([]Event, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Event
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var ev Event
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			return nil, fmt.Errorf("event line %d: %w", i+1, err)
		}
		out = append(out, ev)
	}
	return out, nil
}

func computeHash(ev Event) string {
	copyEv := ev
	copyEv.Hash = ""
	payload, _ := json.Marshal(copyEv)
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
