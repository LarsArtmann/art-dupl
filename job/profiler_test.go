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
	// A collection makes the GC counters non-zero.
	runtime.GC()

	// The printer writes to the real error stream; a file stands in for it
	// for the length of this test, which does not run in parallel.
	file := filepath.Join(t.TempDir(), "profile.txt")
	capture, err := os.Create(file)
	if err != nil {
		t.Fatalf("failed to create the capture file: %v", err)
	}

	saved := os.Stderr
	os.Stderr = capture
	PrintProfileResult(ProfileResult{Duration: 1500 * time.Millisecond})
	os.Stderr = saved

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

	// Megabytes stay below a terabyte, and the pauses are milliseconds.
	measures := []struct {
		label     string
		atLeast   float64
		below     float64
	}{
		{"Current Allocation:", 0, 1e6},
		{"Total Allocated:", 1, 1e6},
		{"System Memory:", 1, 1e6},
		{"Total Pause Time:", 0, 1e6},
		{"Avg Pause/Cycle:", 0, 1e6},
	}

	values := make(map[string]float64, len(measures))
	for _, measure := range measures {
		start := strings.Index(report, measure.label)
		if start < 0 {
			t.Errorf("the report lacks %q:\n%s", measure.label, report)

			continue
		}

		var value float64
		_, err = fmt.Sscanf(report[start+len(measure.label):], "%f", &value)
		if err != nil {
			t.Fatalf("no number after %q: %v", measure.label, err)
		}

		if value < measure.atLeast || value >= measure.below {
			t.Errorf("%s got %g, want at least %g and below %g", measure.label, value, measure.atLeast, measure.below)
		}

		values[measure.label] = value
	}

	if values["Avg Pause/Cycle:"] > values["Total Pause Time:"] {
		t.Errorf(
			"the average pause %g exceeds the total %g",
			values["Avg Pause/Cycle:"],
			values["Total Pause Time:"],
		)
	}
}
