package ktb

import "strings"

// ResourceHealth classifies caller-supplied frozen, synthetic metadata only.
// Limits use basis points (10,000 = 100%). Equality reaches a threshold.
// Host is a fixed role, not a hostname. "disk", "memory", "gpu", "test_storage"
// use bytes; "queue" uses counts. No runtime metrics or actions are performed.
type HealthKey struct{ Host, Resource string }
type HealthLimit struct{ Capacity, WarnBP, CriticalBP int64 }
type HealthSample struct {
	Key             HealthKey
	ID              string
	At, Used, Total int64
}
type HealthRollup struct {
	Levels                                              map[HealthKey]string
	Reasons                                             map[HealthKey]string
	Expected, Observed, Normal, Warn, Critical, Unknown int
}

func ksl125ResourceValid(k HealthKey) bool {
	switch k.Host {
	case "ktb":
		return k.Resource == "disk" || k.Resource == "memory" || k.Resource == "queue" || k.Resource == "test_storage"
	case "worker":
		return k.Resource == "disk" || k.Resource == "memory" || k.Resource == "gpu" || k.Resource == "queue"
	default:
		return false
	}
}

// Presence only, with bounded opaque ASCII identifiers. Never return sample IDs.
func ksl125OpaqueID(s string) bool {
	if len(s) == 0 || len(s) > 128 || strings.TrimSpace(s) != s {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// Compute ceil(total*bp/10000) without multiplying the full total.
// Preconditions: 0 < total <= MaxInt64 and 0 < bp <= 10000.
func ksl125Threshold(total, bp int64) int64 {
	return (total/10000)*bp + ((total%10000)*bp+9999)/10000
}

func ResourceHealth(limits map[HealthKey]HealthLimit, samples []HealthSample, cutoff, maxAge int64) (HealthRollup, bool) {
	bad := HealthRollup{}
	if cutoff <= 0 || maxAge < 0 || len(limits) == 0 || len(limits) > 4096 || len(samples) > len(limits) {
		return bad, false
	}
	out := HealthRollup{Levels: make(map[HealthKey]string, len(limits)), Reasons: make(map[HealthKey]string, len(limits)), Expected: len(limits)}
	for k, l := range limits {
		if !ksl125ResourceValid(k) || l.Capacity <= 0 || l.WarnBP <= 0 || l.CriticalBP <= l.WarnBP || l.CriticalBP > 10000 {
			return bad, false
		}
		out.Levels[k] = "UNKNOWN"
		out.Reasons[k] = "MISSING_SAMPLE"
	}
	seen := make(map[HealthKey]bool, len(samples))
	ids := make(map[string]bool, len(samples))
	for _, s := range samples {
		l, ok := limits[s.Key]
		if !ok || seen[s.Key] {
			return bad, false
		}
		seen[s.Key] = true
		if strings.TrimSpace(s.ID) == "" {
			out.Reasons[s.Key] = "MISSING_SOURCE"
			continue
		}
		if !ksl125OpaqueID(s.ID) || ids[s.ID] {
			return bad, false
		}
		ids[s.ID] = true
		// Only validate utilization of samples actually available at cutoff.
		if s.At <= 0 {
			out.Reasons[s.Key] = "MISSING_TIME"
			continue
		}
		if s.At > cutoff {
			out.Reasons[s.Key] = "FUTURE"
			continue
		}
		if cutoff-s.At > maxAge {
			out.Reasons[s.Key] = "STALE"
			continue
		}
		if s.Used < 0 || s.Total < 0 || s.Used > s.Total {
			return bad, false
		}
		if s.Total == 0 {
			out.Reasons[s.Key] = "MISSING_CAPACITY"
			continue
		}
		if s.Total != l.Capacity {
			out.Reasons[s.Key] = "CAPACITY_MISMATCH"
			continue
		}
		level := "normal"
		switch {
		case s.Used >= ksl125Threshold(s.Total, l.CriticalBP):
			level = "critical"
			out.Critical++
		case s.Used >= ksl125Threshold(s.Total, l.WarnBP):
			level = "warn"
			out.Warn++
		default:
			out.Normal++
		}
		out.Levels[s.Key] = level
		out.Reasons[s.Key] = "OBSERVED"
		out.Observed++
	}
	out.Unknown = out.Expected - out.Observed
	return out, true
}
