package ktb

// Ratios are configured in basis points (10000 = 100%). Equality triggers.
// Sample and host are opaque research IDs. Counts are slots or raw bytes.
type HealthKey struct{ Host, Resource string }
type HealthLimit struct{ Capacity, WarnBP, CriticalBP int64 }
type HealthSample struct {
	Key             HealthKey
	ID              string
	At, Used, Total int64
}
type HealthRollup struct {
	Levels                                      map[HealthKey]string
	Expected, Observed, Warn, Critical, Unknown int
}

func ResourceHealth(limits map[HealthKey]HealthLimit, samples []HealthSample, cutoff, maxAge int64) (HealthRollup, bool) {
	bad := HealthRollup{}
	if cutoff < 0 || maxAge < 0 || len(limits) == 0 || len(limits) > 4096 || len(samples) > len(limits) {
		return bad, false
	}
	out := HealthRollup{Levels: map[HealthKey]string{}, Expected: len(limits)}
	for k, l := range limits {
		if k.Host != "ktb" && k.Host != "worker" || l.Capacity <= 0 || l.WarnBP <= 0 || l.CriticalBP <= l.WarnBP || l.CriticalBP > 10000 {
			return bad, false
		}
		switch k.Resource {
		case "disk", "memory", "gpu", "queue":
		default:
			return bad, false
		}
		out.Levels[k] = "UNKNOWN"
	}
	seen := map[HealthKey]bool{}
	ids := map[string]bool{}
	for _, s := range samples {
		l, ok := limits[s.Key]
		if !ok || seen[s.Key] || s.Used < 0 || s.Total < 0 || s.Used > s.Total || s.ID != "" && ids[s.ID] {
			return bad, false
		}
		seen[s.Key] = true
		ids[s.ID] = true
		if s.ID == "" || s.At <= 0 || s.At > cutoff || cutoff-s.At > maxAge || s.Total != l.Capacity {
			continue
		}
		reached := func(bp int64) bool { return s.Used >= s.Total/10000*bp+(s.Total%10000*bp+9999)/10000 }
		level := "normal"
		if reached(l.CriticalBP) {
			level = "critical"
			out.Critical++
		} else if reached(l.WarnBP) {
			level = "warn"
			out.Warn++
		}
		out.Levels[s.Key] = level
		out.Observed++
	}
	out.Unknown = out.Expected - out.Observed
	return out, true
}
