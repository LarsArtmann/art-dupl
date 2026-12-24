package job

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/LarsArtmann/art-dupl/internal/testutil"
)

func TestProfile(t *testing.T) {
	// Test that Profile() captures metrics without panicking
	result := Profile()

	if result.AllocMB < 0 {
		t.Errorf("AllocMB should be >= 0, got %f", result.AllocMB)
	}

	if result.NumGoroutine < 0 {
		t.Errorf("NumGoroutine should be >= 0, got %d", result.NumGoroutine)
	}
}

func TestStartProfile(t *testing.T) {
	start := StartProfile()

	testutil.AssertFieldValue(t, start.Duration, 0, "Duration")

	// Wait a bit
	time.Sleep(10 * time.Millisecond)

	end := EndProfile(start)

	if end.Duration == 0 {
		t.Errorf("EndProfile should calculate duration, got 0")
	}
}

func TestContextTimeout(t *testing.T) {
	// Test that timeout context works correctly
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()

	select {
	case <-time.After(5 * time.Millisecond):
		// Should complete before timeout
	case <-ctx.Done():
		t.Error("Should not timeout yet")
	}
}

func TestContextTimeoutExpired(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	time.Sleep(50 * time.Millisecond)

	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Errorf("Context should have deadline exceeded error, got %v", ctx.Err())
	}
}

func TestPrintProfileResultReportsTheRuntimeUnits(t *testing.T) {
	// Two collections make the GC counters non-zero and the cycle count
	// above one: with a single cycle, an average that multiplies by the
	// cycle count instead of dividing prints the same number.
	for range 2 {
		runtime.GC()
	}

	// The printer writes to the real error stream; a file stands in for it
	// for the length of this test, which does not run in parallel.
	file := filepath.Join(t.TempDir(), "profile.txt")

	capture, err := os.Create(file)
	if err != nil {
		t.Fatalf("failed to create the capture file: %v", err)
	}

	before := ReadMemStats()

	saved := os.Stderr

	os.Stderr = capture

	PrintProfileResult(ProfileResult{Duration: 1500 * time.Millisecond})

	os.Stderr = saved

	after := ReadMemStats()

	err = capture.Close()
	if err != nil {
		t.Fatalf("failed to close the capture file: %v", err)
	}

	printed, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("failed to read the capture file: %v", err)
	}

	report := string(printed)

	if !strings.Contains(report, "1.5s") {
		t.Errorf("the report lacks the duration:\n%s", report)
	}

	// Every printed number must agree with the runtime's own counters read
	// around the call. Total allocation, system memory and the pause total
	// never decrease, so the two readings bracket the printed value; the
	// current allocation may move by a collection, so it gets a factor.
	const megabyte, milli = 1 << 20, 1e6

	cycles := max(before.NumGC, 1)

	checks := []struct {
		label string
		low   float64
		high  float64
	}{
		{"Total Allocated:", float64(before.TotalAlloc) / megabyte, float64(after.TotalAlloc) / megabyte},
		{"System Memory:", float64(before.Sys) / megabyte, float64(after.Sys) / megabyte},
		{
			"Total Pause Time:",
			float64(before.PauseTotalNs) / milli,
			float64(after.PauseTotalNs) / milli,
		},
		{
			"Avg Pause/Cycle:",
			float64(before.PauseTotalNs) / float64(after.NumGC) / milli,
			float64(after.PauseTotalNs) / float64(cycles) / milli,
		},
		{
			"Current Allocation:",
			float64(min(before.Alloc, after.Alloc)) / megabyte / 4,
			float64(max(before.Alloc, after.Alloc)) / megabyte * 4,
		},
	}

	for _, check := range checks {
		start := strings.Index(report, check.label)
		if start < 0 {
			t.Errorf("the report lacks %q:\n%s", check.label, report)

			continue
		}

		var value float64

		_, err = fmt.Sscanf(report[start+len(check.label):], "%f", &value)
		if err != nil {
			t.Fatalf("no number after %q: %v", check.label, err)
		}

		if value < check.low-0.01 || value > check.high+0.01 {
			t.Errorf("%s the report says %g; the runtime read %g to %g", check.label, value, check.low, check.high)
		}
	}
}
