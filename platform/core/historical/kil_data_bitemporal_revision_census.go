package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const KILDA04MaxRevisions = 8192
const KILDA04MaxField = 256

// Event intervals are half-open. Observation inside an unfinished interval
// is allowed as an observation, not a claim of a completed candle.
type KILDA04Revision struct {
	Source, Instrument, Field                     string
	EventStart, EventEnd, ObservedAt, AvailableAt time.Time
	ContentID, Predecessor, Reason                string
}
type KILDA04SeriesKey struct {
	Source, Instrument, Field string
	EventStart, EventEnd      time.Time
}
type KILDA04RevisionCensus struct {
	series map[KILDA04SeriesKey][]KILDA04Revision
	count  int
}

func KILDA04Field(s string) bool {
	return len(s) > 0 && len(s) <= KILDA04MaxField && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func KILDA04UTC(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Year() >= 1970 && t.Year() <= 9999
}
func KILDA04KeyValid(k KILDA04SeriesKey) bool {
	return KILDA04Field(k.Source) && KILDA04Field(k.Instrument) && KILDA04Field(k.Field) && !strings.EqualFold(k.Source, "unknown") && !strings.EqualFold(k.Instrument, "unknown") && !strings.EqualFold(k.Field, "unknown") && KILDA04UTC(k.EventStart) && KILDA04UTC(k.EventEnd) && k.EventStart.Before(k.EventEnd)
}
func KILDA04Key(r KILDA04Revision) KILDA04SeriesKey {
	return KILDA04SeriesKey{r.Source, r.Instrument, r.Field, r.EventStart, r.EventEnd}
}
func KILDA04SeriesID(k KILDA04SeriesKey) string {
	if !KILDA04KeyValid(k) {
		return ""
	}
	raw, e := json.Marshal(k)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
}
func KILDA04RevisionValid(r KILDA04Revision) bool {
	return KILDA04KeyValid(KILDA04Key(r)) && KILDA04UTC(r.ObservedAt) && KILDA04UTC(r.AvailableAt) && !r.ObservedAt.Before(r.EventStart) && !r.AvailableAt.Before(r.ObservedAt) && KILDA04Field(r.ContentID) && KILDA04Field(r.Reason) && (r.Predecessor == "" || KILDA04Field(r.Predecessor)) && r.Predecessor != r.ContentID
}

// NewCensus validates a complete caller-frozen history once; malformed or
// conflicting receipts invalidate this snapshot, never a partially valid ledger.
// Input ordering does not imply chronology; exact observed/predecessor order does.
func NewKILDA04RevisionCensus(revs []KILDA04Revision) (*KILDA04RevisionCensus, error) {
	if len(revs) == 0 {
		return nil, errors.New("UNKNOWN: no revisions")
	}
	if len(revs) > KILDA04MaxRevisions {
		return nil, errors.New("INVALID: revision work budget")
	}
	series := map[KILDA04SeriesKey][]KILDA04Revision{}
	ids := map[string]bool{}
	for _, r := range revs {
		if !KILDA04RevisionValid(r) || ids[r.ContentID] {
			return nil, errors.New("INVALID: malformed or duplicate revision")
		}
		ids[r.ContentID] = true
		k := KILDA04Key(r)
		series[k] = append(series[k], r)
	}
	for _, list := range series {
		sort.Slice(list, func(i, j int) bool {
			if !list[i].ObservedAt.Equal(list[j].ObservedAt) {
				return list[i].ObservedAt.Before(list[j].ObservedAt)
			}
			return list[i].ContentID < list[j].ContentID
		})
		for i, r := range list {
			if i == 0 {
				if r.Predecessor != "" {
					return nil, errors.New("INVALID: missing initial predecessor")
				}
				continue
			}
			prev := list[i-1]
			if !r.ObservedAt.After(prev.ObservedAt) || r.AvailableAt.Before(prev.AvailableAt) || r.Predecessor != prev.ContentID {
				return nil, errors.New("INVALID: nonmonotonic or wrong predecessor")
			}
		}
	}
	return &KILDA04RevisionCensus{series: series, count: len(revs)}, nil
}
func (c *KILDA04RevisionCensus) Timeline() []KILDA04Revision {
	if c == nil {
		return nil
	}
	out := make([]KILDA04Revision, 0, c.count)
	for _, list := range c.series {
		out = append(out, list...)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].AvailableAt.Equal(out[j].AvailableAt) {
			return out[i].AvailableAt.Before(out[j].AvailableAt)
		}
		// Globally unique ContentID deterministic tie break for presentation only.
		return out[i].ContentID < out[j].ContentID
	})
	return out
}

// EligibleVersionProofFor is exact to a source, instrument, field and event
// interval. If several revisions become known at the same latest cutoff,
// no arbitrary winner is emitted; later distinct availability may supersede.
func (c *KILDA04RevisionCensus) KILDA04EligibleVersionProofFor(key KILDA04SeriesKey, cutoff time.Time) (*KILDA04Revision, error) {
	if c == nil || !KILDA04KeyValid(key) || !KILDA04UTC(cutoff) {
		return nil, errors.New("INVALID: exact UTC key/cutoff required")
	}
	list := c.series[key]
	i := sort.Search(len(list), func(i int) bool { return list[i].AvailableAt.After(cutoff) })
	if i == 0 {
		return nil, errors.New("UNKNOWN: no revision available")
	}
	if i > 1 && list[i-1].AvailableAt.Equal(list[i-2].AvailableAt) {
		return nil, errors.New("UNKNOWN: conflicting latest availability")
	}
	v := list[i-1]
	return &v, nil
}

// Legacy global query is safe only with exactly one series. Never choose
// an unrelated field/source/interval just because it arrived more recently.
func (c *KILDA04RevisionCensus) EligibleVersionProof(cutoff time.Time) (*KILDA04Revision, error) {
	if c == nil || len(c.series) != 1 {
		return nil, errors.New("UNKNOWN: exact series key required")
	}
	for k := range c.series {
		return c.KILDA04EligibleVersionProofFor(k, cutoff)
	}
	return nil, errors.New("UNKNOWN: no series")
}
func (c *KILDA04RevisionCensus) KILDA04Series(key KILDA04SeriesKey) []KILDA04Revision {
	if c == nil || !KILDA04KeyValid(key) {
		return nil
	}
	return append([]KILDA04Revision(nil), c.series[key]...)
}

// Series takes the unambiguous canonical key digest from KILDA04SeriesID.
func (c *KILDA04RevisionCensus) Series(key string) []KILDA04Revision {
	if c == nil || key == "" {
		return nil
	}
	for k := range c.series {
		if KILDA04SeriesID(k) == key {
			return c.KILDA04Series(k)
		}
	}
	return nil
}
func KILDA04NewRevision(src, inst, field string, evStart, evEnd, obs, avail time.Time, cid, pred, reason string) KILDA04Revision {
	return KILDA04Revision{Source: src, Instrument: inst, Field: field, EventStart: evStart, EventEnd: evEnd, ObservedAt: obs, AvailableAt: avail, ContentID: cid, Predecessor: pred, Reason: reason}
}
