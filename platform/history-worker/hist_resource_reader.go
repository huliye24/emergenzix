package main

import (
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/historical"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// The fixed offline job runs under a dedicated CPU and memory capped systemd
// unit. Require those limits and reject high machine load or memory pressure.
func histCapacity(mem, pressure, cpu, limit string) bool {
	var quota, period int64
	var avg float64
	if _, e := fmt.Sscanf(cpu, "%d %d", &quota, &period); e != nil || quota <= 0 || period < quota {
		return false
	}
	budget, e := strconv.ParseInt(strings.TrimSpace(limit), 10, 64)
	if e != nil || budget < 384<<20 || budget > 1<<30 {
		return false
	}
	if _, e := fmt.Sscanf(pressure, "some avg10=%f", &avg); e != nil || !(avg >= 0 && avg < 10) {
		return false
	}
	for _, line := range strings.Split(mem, "\n") {
		var free int64
		if _, e := fmt.Sscanf(line, "MemAvailable: %d kB", &free); e == nil {
			return free >= 1048576
		}
	}
	return false
}
func histAdmit() bool {
	start := time.Now()
	read := func(path string) string {
		b, e := os.ReadFile(path)
		if e != nil {
			return ""
		}
		return string(b)
	}
	cg := strings.TrimSpace(read("/proc/self/cgroup"))
	if cg != "0::/system.slice/ksl-khs-dispatch.service" {
		return false
	}
	dir := filepath.Join("/sys/fs/cgroup", strings.TrimPrefix(cg, "0::"))
	return histCapacity(read("/proc/meminfo"), read("/proc/pressure/io"), read(dir+"/cpu.max"), read(dir+"/memory.max")) && time.Since(start) < time.Second
}

type histResourceSample struct {
	TimeSec, PaperSec, InferenceSec int64
	Idle, Wait, Total, FreeBytes    uint64
	Limits                          historical.HistCPUEnvelope
}

func histResourceInterval(read func() (histResourceSample, error), before histResourceSample, now int64, plan historical.HistCPUEnvelope) (idle, iowait float64, allow bool) {
	x, e := read()
	fresh := func(t int64) bool { return t > 0 && t <= now && now-t <= 90 }
	if e != nil || !fresh(before.TimeSec) || !fresh(x.TimeSec) || x.TimeSec <= before.TimeSec || !fresh(x.PaperSec) || !fresh(x.InferenceSec) || !plan.Matches(x.Limits) || x.Total <= before.Total || x.Idle < before.Idle || x.Wait < before.Wait {
		return 0, 0, false
	}
	total := x.Total - before.Total
	free := x.Idle - before.Idle
	io := x.Wait - before.Wait
	if free > total || io > total-free {
		return 0, 0, false
	}
	idle = float64(free) / float64(total)
	iowait = float64(io) / float64(total)
	return idle, iowait, idle >= .5 && iowait < .1 && x.FreeBytes > uint64(plan.MemoryMax)
}
