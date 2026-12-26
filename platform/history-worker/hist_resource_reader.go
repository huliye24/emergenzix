package main

import (
	"fmt"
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
	if !strings.HasPrefix(cg, "0::/system.slice/ksl-khs-dispatch.service") {
		return false
	}
	dir := filepath.Join("/sys/fs/cgroup", strings.TrimPrefix(cg, "0::"))
	return histCapacity(read("/proc/meminfo"), read("/proc/pressure/io"), read(dir+"/cpu.max"), read(dir+"/memory.max")) && time.Since(start) < time.Second
}
