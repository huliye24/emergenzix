package historical

type HistHostReadiness struct {
	Target, Build                                          string
	DiskFree, MemoryFree, ClockSkewMS                      int64
	Isolated, ReadOnly, Atomic, Cgroup, RebuiltAndCompared bool
}

func (h HistHostReadiness) Ready(b HistBundle) bool {
	if b.Validate() != nil || h.Target != b.Target || !histBundleHash.MatchString(h.Build) || h.ClockSkewMS < -500 || h.ClockSkewMS > 500 || h.MemoryFree < 1<<30 || !h.Isolated || !h.ReadOnly || !h.Atomic || !h.Cgroup {
		return false
	}
	budget := h.DiskFree
	for _, c := range b.Chunks {
		if budget < c.Bytes || c.Kind == "binary" && h.Build != c.Hash && !h.RebuiltAndCompared {
			return false
		}
		budget -= c.Bytes
	}
	return budget >= 1<<30
}
