package historical

import (
	"math"
	"sort"
)

type HistPressureDay struct {
	Day, Samples, Expected           int
	CoreHours, HostHours, SlotHours  float64
	WaitSeconds                      []int
	Deferred, GrowthBytes, FreeBytes int64
	PaperDelayMS, InferenceDelayMS   int
}
type HistPressureSummary struct {
	Verdict                          string
	CoreHours, HostHours, SlotHours  float64
	P95, ImpactedDays                int
	Deferred, GrowthBytes, FreeBytes int64
}

func HistMigrationPressure(days []HistPressureDay) (s HistPressureSummary) {
	s.Verdict = "insufficient"
	var waits []int
	for i, d := range days {
		if i > 0 && d.Day != days[i-1].Day+1 || d.Expected <= 0 || d.Samples > d.Expected || float64(d.Samples)/float64(d.Expected) < .9 || len(d.WaitSeconds) == 0 || d.CoreHours < 0 || d.HostHours < d.CoreHours || d.SlotHours < 0 || d.SlotHours > 24 || d.FreeBytes <= 0 || math.IsNaN(d.CoreHours+d.HostHours+d.SlotHours) || math.IsInf(d.HostHours, 0) {
			return s
		}
		s.CoreHours += d.CoreHours
		s.HostHours += d.HostHours
		s.SlotHours += d.SlotHours
		s.GrowthBytes += d.GrowthBytes
		s.FreeBytes = d.FreeBytes
		s.Deferred += d.Deferred
		sorted := append([]int(nil), d.WaitSeconds...)
		sort.Ints(sorted)
		if sorted[0] < 0 {
			return s
		}
		waits = append(waits, sorted...)
		if sorted[(len(sorted)*95-1)/100] > 900 || d.PaperDelayMS > 5000 || d.InferenceDelayMS > 30000 || d.SlotHours > 20 {
			s.ImpactedDays++
		}
	}
	if len(days) < 3 {
		return s
	}
	sort.Ints(waits)
	s.P95 = waits[(len(waits)*95-1)/100]
	s.Verdict = "stay"
	if s.ImpactedDays >= 2 {
		s.Verdict = "evaluate"
	}
	return s
}
