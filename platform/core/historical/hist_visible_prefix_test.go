package historical

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestHistVisiblePrefix(t *testing.T) {
	a := HistObservation{domain.Bar{CloseTime: 1, Close: 2}, 1, 2, true}
	late := HistObservation{domain.Bar{CloseTime: 2}, 2, 6, true}
	snap := late
	snap.Final = false
	snap.Received = 2
	rows := []HistObservation{late, a, snap, a}
	for _, pair := range [][2]int64{{3, 7}, {7, 3}} {
		p, e := HistVisiblePrefix(rows, pair[0], pair[1])
		if e != nil || len(p) != 1 || cap(p) != 1 || p[0] != a.Bar {
			t.Fatal(p, e)
		}
		p[0].Close = 55
		rows[0].Bar.Close = 999
	}
	b := a
	b.Bar.Close = 3
	if _, e := HistVisiblePrefix([]HistObservation{a, b}, 4, 4); e == nil {
		t.Fatal("conflicting")
	}
	b.Received = 0
	if _, e := HistVisiblePrefix([]HistObservation{b}, 4, 4); e == nil {
		t.Fatal("missing")
	}
}
