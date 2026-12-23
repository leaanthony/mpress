// Package buildcpu bounds CPU-intensive work without changing the host's scheduler.
package buildcpu

import (
	"os"
	"path"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// Limit respects both the process affinity at startup and any lower Go limit.
// Go rounds fractional cgroup quotas up and normally sets a floor of two,
// even in a one-CPU CI container. Check visible Linux quotas as well.
func Limit() int {
	n := min(runtime.NumCPU(), runtime.GOMAXPROCS(0))
	if runtime.GOOS != "linux" || n <= 1 {
		return n
	}
	groups, _ := os.ReadFile("/proc/self/cgroup")
	return quotaLimit(n, string(groups), os.ReadFile)
}

func quotaLimit(n int, groups string, read func(string) ([]byte, error)) int {
	check := func(root, group string, v2 bool) {
		// A container may expose only the root of its own cgroup namespace.
		for dir := path.Clean("/" + group); ; dir = path.Dir(dir) {
			base := path.Join(root, dir)
			var fields []string
			if v2 {
				data, _ := read(path.Join(base, "cpu.max"))
				fields = strings.Fields(string(data))
			} else {
				q, _ := read(path.Join(base, "cpu.cfs_quota_us"))
				p, _ := read(path.Join(base, "cpu.cfs_period_us"))
				fields = []string{strings.TrimSpace(string(q)), strings.TrimSpace(string(p))}
			}
			if len(fields) == 2 {
				q, _ := strconv.Atoi(fields[0])
				p, _ := strconv.Atoi(fields[1])
				if q > 0 && p > 0 {
					n = min(n, max(1, q/p))
				}
			}
			if dir == "/" || n == 1 {
				break
			}
		}
	}
	for line := range strings.Lines(groups) {
		parts := strings.SplitN(strings.TrimSpace(line), ":", 3)
		if len(parts) != 3 {
			continue
		}
		if parts[1] == "" {
			check("/sys/fs/cgroup", parts[2], true)
		}
		if strings.Contains(","+parts[1]+",", ",cpu,") {
			check("/sys/fs/cgroup/cpu", parts[2], false)
			check("/sys/fs/cgroup/cpu,cpuacct", parts[2], false)
		}
	}
	return n
}

// For distributes independent indices across at most workers, including
// the caller. A single worker needs neither goroutines nor synchronization.
func For(count, workers int, run func(int)) {
	workers = min(count, workers)
	if workers <= 1 {
		for i := range count {
			run(i)
		}
		return
	}
	var next atomic.Int64
	work := func() {
		for {
			i := int(next.Add(1) - 1)
			if i >= count {
				return
			}
			run(i)
		}
	}
	var wg sync.WaitGroup
	for range workers - 1 {
		wg.Go(work)
	}
	work()
	wg.Wait()
}
