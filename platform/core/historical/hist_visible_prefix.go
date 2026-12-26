package historical

import (
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"sort"
)

type HistObservation struct {
	Bar                 domain.Bar
	Published, Received int64
	Final               bool
}

// No inference of arrival times from a candle close.
func HistVisiblePrefix(rows []HistObservation, asOf, cutoff int64) ([]domain.Bar, error) {
	limit := asOf
	if cutoff < limit {
		limit = cutoff
	}
	if limit <= 0 {
		return nil, fmt.Errorf("cutoff")
	}
	var v []domain.Bar
	seen := map[int64]domain.Bar{}
	for _, x := range rows {
		b := x.Bar
		if !x.Final || b.CloseTime > limit || x.Published > limit || x.Received > limit {
			continue
		}
		if b.CloseTime <= 0 || x.Published < b.CloseTime || x.Received < x.Published {
			return nil, fmt.Errorf("missing or invalid availability")
		}
		if prev, ok := seen[b.CloseTime]; ok {
			if prev != b {
				return nil, fmt.Errorf("conflict")
			}
			continue
		}
		seen[b.CloseTime] = b
		v = append(v, b)
	}
	sort.Slice(v, func(i, j int) bool { return v[i].CloseTime < v[j].CloseTime })
	return v[:len(v):len(v)], nil
}
