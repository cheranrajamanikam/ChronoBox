package sandbox

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// CgroupMemoryStats represents parsed Linux cgroup v2 memory telemetry.
type CgroupMemoryStats struct {
	CurrentBytes uint64  `json:"current_bytes"`
	PeakBytes    uint64  `json:"peak_bytes"`
	LimitBytes   uint64  `json:"limit_bytes"`
	Unlimited    bool    `json:"unlimited"`
	CurrentMB    float64 `json:"current_mb"`
	PeakMB       float64 `json:"peak_mb"`
	LimitMB      float64 `json:"limit_mb"`
	OOMEvents    int     `json:"oom_events"`
	OOMKills     int     `json:"oom_kills"`
	HighEvents   int     `json:"high_events"`
	MaxEvents    int     `json:"max_events"`
}

// ReadCgroupV2Memory parses memory.current, memory.max, memory.peak, and memory.events from cgroupDir.
func ReadCgroupV2Memory(cgroupDir string) (CgroupMemoryStats, error) {
	var stats CgroupMemoryStats

	cur, err := readUintFile(filepath.Join(cgroupDir, "memory.current"))
	if err != nil {
		return stats, fmt.Errorf("read memory.current: %w", err)
	}
	stats.CurrentBytes = cur
	stats.CurrentMB = bytesToMB(cur)

	if peak, err := readUintFile(filepath.Join(cgroupDir, "memory.peak")); err == nil {
		stats.PeakBytes = peak
		stats.PeakMB = bytesToMB(peak)
	} else {
		stats.PeakBytes = cur
		stats.PeakMB = stats.CurrentMB
	}

	if maxRaw, err := os.ReadFile(filepath.Join(cgroupDir, "memory.max")); err == nil {
		s := strings.TrimSpace(string(maxRaw))
		if s == "max" {
			stats.Unlimited = true
		} else if lim, err := strconv.ParseUint(s, 10, 64); err == nil {
			stats.LimitBytes = lim
			stats.LimitMB = bytesToMB(lim)
		}
	}

	if evRaw, err := os.ReadFile(filepath.Join(cgroupDir, "memory.events")); err == nil {
		for _, line := range strings.Split(string(evRaw), "\n") {
			fields := strings.Fields(line)
			if len(fields) != 2 {
				continue
			}
			val, err := strconv.Atoi(fields[1])
			if err != nil {
				continue
			}
			switch fields[0] {
			case "oom":
				stats.OOMEvents = val
			case "oom_kill":
				stats.OOMKills = val
			case "high":
				stats.HighEvents = val
			case "max":
				stats.MaxEvents = val
			}
		}
	}

	return stats, nil
}

func readUintFile(path string) (uint64, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
}

func bytesToMB(b uint64) float64 {
	return round2(float64(b) / (1024 * 1024))
}
