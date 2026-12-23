package buildcpu

import (
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
)

func TestVisibleCPUQuotas(t *testing.T) {
	for _, tc := range []struct {
		name, groups string
		limits       map[string]string
		want         int
	}{
		{"root", "0::/\n", map[string]string{"cpu.max": "100000 100000\n"}, 1},
		{"less than one", "0::/ci", map[string]string{"ci/cpu.max": "50000 100000"}, 1},
		{"parent", "0::/ci/job", map[string]string{"ci/job/cpu.max": "max 100000", "ci/cpu.max": "100000 100000"}, 1},
		{"v1", "3:cpu,cpuacct:/build", map[string]string{"cpu/build/cpu.cfs_quota_us": "100000\n", "cpu/build/cpu.cfs_period_us": "100000"}, 1},
		{"two", "0::/job", map[string]string{"job/cpu.max": "200000 100000"}, 2},
		{"no increase", "0::/", map[string]string{"cpu.max": "6400000 100000"}, 8},
		{"missing", "0::/", nil, 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := quotaLimit(8, tc.groups, func(path string) ([]byte, error) {
				rel, _ := filepath.Rel("/sys/fs/cgroup", path)
				if val, ok := tc.limits[filepath.ToSlash(rel)]; ok {
					return []byte(val), nil
				}
				return nil, os.ErrNotExist
			})
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestSerialAndBoundedWork(t *testing.T) {
	old := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(old)
	if Limit() != 1 {
		t.Fatal("ignored GOMAXPROCS")
	}
	var order int
	For(15, Limit(), func(i int) {
		if i != order {
			t.Fatalf("item %d before %d", i, order)
		}
		order++
	})
	if order != 15 {
		t.Fatal(order)
	}
	for _, n := range []int{0, 1, 2, 57} {
		counts := make([]atomic.Int32, n)
		For(n, 4, func(i int) { counts[i].Add(1) })
		for i := range counts {
			if counts[i].Load() != 1 {
				t.Fatalf("item %d not run once", i)
			}
		}
	}
}
