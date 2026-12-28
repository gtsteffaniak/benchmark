package hostinfo

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
)

// Snapshot captures host resources for published reports.
type Snapshot struct {
	CPUModel           string  `json:"cpu_model,omitempty"`
	CPUCores           int     `json:"cpu_cores,omitempty"`
	RAMGiB             float64 `json:"ram_gib,omitempty"`
	OS                 string  `json:"os,omitempty"`
	Kernel             string  `json:"kernel,omitempty"`
	ContainerCPUs      int     `json:"container_cpus,omitempty"`
	ContainerMemoryGiB float64 `json:"container_memory_gib,omitempty"`
	NetworkIsolated    bool    `json:"network_isolated,omitempty"`
}

func Collect() Snapshot {
	s := Snapshot{
		CPUCores: runtime.NumCPU(),
		OS:       runtime.GOOS,
		Kernel:   strings.TrimSpace(readFirstLine("/proc/version")),
	}
	s.CPUModel = strings.TrimSpace(readCPUModel())
	if mib := readMemTotalMiB(); mib > 0 {
		s.RAMGiB = float64(mib) / 1024.0
	}
	if cpus := cgroupLimit("/sys/fs/cgroup/cpu.max", "cpu"); cpus > 0 {
		s.ContainerCPUs = cpus
	} else if cpus := cgroupLimit("/sys/fs/cgroup/cpu/cpu.cfs_quota_us", "cfs"); cpus > 0 {
		s.ContainerCPUs = cpus
	}
	if gib := cgroupMemoryGiB(); gib > 0 {
		s.ContainerMemoryGiB = gib
	}
	s.NetworkIsolated = guessNetworkNone()
	return s
}

func readFirstLine(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	line, _, _ := strings.Cut(string(b), "\n")
	return line
}

func readCPUModel() string {
	f, err := os.Open("/proc/cpuinfo")
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "model name") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return ""
}

func readMemTotalMiB() int {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "MemTotal:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				kib, _ := strconv.Atoi(fields[1])
				return kib / 1024
			}
		}
	}
	return 0
}

func cgroupLimit(path, kind string) int {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	text := strings.TrimSpace(string(b))
	if kind == "cpu" {
		parts := strings.Fields(text)
		if len(parts) < 2 || parts[0] == "max" {
			return 0
		}
		quota, _ := strconv.ParseFloat(parts[0], 64)
		period, _ := strconv.ParseFloat(parts[1], 64)
		if period <= 0 {
			return 0
		}
		return int((quota / period) + 0.5)
	}
	if kind == "cfs" {
		quota, err := strconv.Atoi(text)
		if err != nil || quota <= 0 {
			return 0
		}
		return int(float64(quota)/100000.0 + 0.5)
	}
	return 0
}

func cgroupMemoryGiB() float64 {
	paths := []string{
		"/sys/fs/cgroup/memory.max",
		"/sys/fs/cgroup/memory/memory.limit_in_bytes",
	}
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		text := strings.TrimSpace(string(b))
		if text == "max" || text == "" {
			continue
		}
		lim, err := strconv.ParseInt(text, 10, 64)
		if err != nil || lim <= 0 {
			continue
		}
		return float64(lim) / (1024 * 1024 * 1024)
	}
	return 0
}

func guessNetworkNone() bool {
	for _, env := range []string{"BENCH_NETWORK_NONE", "BENCH_CONTAINER_NETWORK"} {
		if v := strings.ToLower(os.Getenv(env)); v == "1" || v == "true" || v == "none" {
			return true
		}
	}
	return false
}

func (s Snapshot) String() string {
	var b bytes.Buffer
	_, _ = fmt.Fprintf(&b, "%d cores", s.CPUCores)
	if s.ContainerCPUs > 0 {
		_, _ = fmt.Fprintf(&b, " (%d cgroup)", s.ContainerCPUs)
	}
	return b.String()
}