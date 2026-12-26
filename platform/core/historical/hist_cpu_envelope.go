package historical

// Measured enforcement is required in addition to a CPU concurrency hint.
type HistCPUEnvelope struct {
	Quota, Period, MemoryMax, MemoryHigh                    int64
	CPUWeight, IOWeight, TasksMax, TimeoutSec, Slots, Procs int
	PrivateDevices, PrivateNetwork, ChildrenBound           bool
}

func (p HistCPUEnvelope) Valid() bool {
	return p.Period > 0 && p.Period <= 1000000 && p.Quota > 0 && p.Quota <= 4*p.Period && p.MemoryMax > 0 && p.MemoryMax <= 16<<30 && p.MemoryHigh > 0 && p.MemoryHigh <= p.MemoryMax && p.CPUWeight > 0 && p.CPUWeight <= 100 && p.IOWeight > 0 && p.IOWeight <= 100 && p.TasksMax > 0 && p.TasksMax <= 256 && p.TimeoutSec > 0 && p.TimeoutSec <= 900 && p.Slots == 1 && p.Procs > 0 && p.Procs <= 4 && p.PrivateDevices && p.PrivateNetwork && p.ChildrenBound
}
func (plan HistCPUEnvelope) Matches(m HistCPUEnvelope) bool {
	return plan.Valid() && m.Valid() && m.Quota*plan.Period <= plan.Quota*m.Period && m.MemoryMax <= plan.MemoryMax && m.MemoryHigh <= plan.MemoryHigh && m.CPUWeight <= plan.CPUWeight && m.IOWeight <= plan.IOWeight && m.TimeoutSec <= plan.TimeoutSec && m.Procs <= plan.Procs && m.TasksMax <= plan.TasksMax
}
