package httpapi

import (
	"net/http"
	"runtime"
	"testing"
)

// heapAfterGC returns the live heap in whole megabytes after a forced GC.
func heapAfterGC() uint64 {
	runtime.GC()
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.HeapAlloc
}

// TestDashboardSoakRequestsKeepHeapBounded hits the dashboard endpoint 5,000
// times and asserts that the live heap after GC stays under 40 MB. It is the
// regression test for the memory-growth fix described in docs/PHASE_6.md.
func TestDashboardSoakRequestsKeepHeapBounded(t *testing.T) {
	if testing.Short() {
		t.Skip("soak test skipped in -short mode")
	}
	env := newTestEnv(t)
	team := env.addTeam("Development")
	env.addUser("admin", testAdminPass, "admin", nil)
	env.addUser("member", testMemberPass, "member", &team.ID)
	cookie, _ := env.login("admin", testAdminPass)

	before := heapAfterGC()
	const requests = 5000
	for i := 0; i < requests; i++ {
		rr := env.do(http.MethodGet, "/api/v1/dashboard", nil, cookie, "")
		if rr.Code != http.StatusOK {
			t.Fatalf("request %d: status %d body %s", i, rr.Code, rr.Body.String())
		}
	}
	after := heapAfterGC()
	t.Logf("heap before: %.1f MB, after %d dashboard requests: %.1f MB",
		float64(before)/(1<<20), requests, float64(after)/(1<<20))

	const limit = 40 << 20
	if after > limit {
		t.Fatalf("heap after %d dashboard requests is %.1f MB, want <= 40 MB",
			requests, float64(after)/(1<<20))
	}
}
