package main

// Review material only. The enqueue edge is separate from persistent state.
type HistWakeTemplate struct{ Service, Path, Timer string }

func HistWakeUnits() HistWakeTemplate {
	return HistWakeTemplate{
		Service: `[Service]
Type=oneshot
User=ksl-history
ExecStart=/opt/ksl-history/bin/emx-history dispatch-once
WorkingDirectory=/data/kairos-lab/history/state/kil-dispatch-v1
ProtectSystem=strict
ProtectHome=yes
PrivateNetwork=yes
NoNewPrivileges=yes
PrivateDevices=yes
PrivateTmp=yes
UMask=0077
ReadOnlyPaths=/data/kairos-lab/history/inputs
ReadWritePaths=/data/kairos-lab/history/state/kil-dispatch-v1
CPUQuota=100%
CPUWeight=25
IOWeight=25
Environment=GOMAXPROCS=1
MemoryHigh=512M
MemoryMax=768M
TasksMax=64
TimeoutStartSec=60s
`,
		Path: `[Path]
PathChanged=/data/kairos-lab/history/state/kil-dispatch-v1/wake
Unit=ksl-khs-dispatch.service
`,
		Timer: `[Timer]
OnActiveSec=60s
AccuracySec=5s
Unit=ksl-khs-dispatch.service
`}
}

// Re-arm only while a pending request has a bounded deadline.
func HistWakeAt(pending bool, now, next int64) int64 {
	if !pending || now <= 0 {
		return 0
	}
	if next <= now {
		return now
	}
	if next-now > 60 {
		return now + 60
	}
	return next
}
