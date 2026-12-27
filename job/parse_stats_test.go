package job

import (
	"runtime"
	"testing"

	"github.com/LarsArtmann/art-dupl/internal/testutil"
	"github.com/LarsArtmann/art-dupl/syntax/golang"
)

// Survivors of the mutation run of 2026-12-22 asked for these tests: a count
// that only one file contributed to, a unit conversion nobody read, a
// boundary that would turn one worker into many, and a sentinel whose value
// nothing pinned.

const statsTestSecondFile = `package main

// one comment line
func main() {
	println("hello")
	println("world")
}
`

func TestParseStatsSumTheLinesOfEveryFile(t *testing.T) {
	setup := testutil.NewTestFileSetup(t)

	err := setup.CreateTestFile("first.go", testContentSimple)
	if err != nil {
		t.Fatalf("failed to create the first file: %v", err)
	}

	err = setup.CreateTestFile("second.go", statsTestSecondFile)
	if err != nil {
		t.Fatalf("failed to create the second file: %v", err)
	}

	first := countLines([]byte(testContentSimple))
	second := countLines([]byte(statsTestSecondFile))

	if first == second {
		t.Fatalf("fixture: the two files must differ in length, both have %d lines", first)
	}

	wantLines := first + second
	files := func() chan string {
		fchan := make(chan string, 2)
		fchan <- setup.GetFilePath("first.go")

		fchan <- setup.GetFilePath("second.go")

		close(fchan)

		return fchan
	}
	assertCounts := func(t *testing.T, stats ParseStatsMixin) {
		t.Helper()

		if stats.FilesCount != 2 || stats.LinesCount != wantLines {
			t.Errorf(
				"two files of %d and %d lines: got %d files and %d lines",
				first,
				second,
				stats.FilesCount,
				stats.LinesCount,
			)
		}
	}

	t.Run("sequential", func(t *testing.T) {
		schan, statsChan := Parse(t.Context(), files(), golang.DetectionModeSemantic, 0, nil)

		for range schan {
		}

		assertCounts(t, (<-statsChan).ParseStatsMixin)
	})

	t.Run("parallel", func(t *testing.T) {
		schan, statsChan := ParseParallel(t.Context(), files(), 2, golang.DetectionModeSemantic, 0, nil)

		for range schan {
		}

		assertCounts(t, (<-statsChan).ParseStatsMixin)
	})

	t.Run("incremental", func(t *testing.T) {
		parser := NewIncrementalParser(setup.TmpDir+"/cache", false, golang.DetectionModeSemantic, 0, 0, 0)
		schan, statsChan := parser.ParseIncremental(t.Context(), files())

		for range schan {
		}

		assertCounts(t, (<-statsChan).ParseStatsMixin)
	})

	t.Run("incremental and parallel", func(t *testing.T) {
		parser := NewIncrementalParser(setup.TmpDir+"/cache", false, golang.DetectionModeSemantic, 0, 0, 0)
		schan, statsChan := parser.ParseIncrementalParallel(t.Context(), files(), 2)

		for range schan {
		}

		assertCounts(t, (<-statsChan).ParseStatsMixin)
	})
}

func TestIncrementalParserPrunesTheCacheOnlyWithALimit(t *testing.T) {
	setup := testutil.NewTestFileSetup(t)

	err := setup.CreateTestFile("first.go", testContentSimple)
	if err != nil {
		t.Fatalf("failed to create the first file: %v", err)
	}

	err = setup.CreateTestFile("second.go", statsTestSecondFile)
	if err != nil {
		t.Fatalf("failed to create the second file: %v", err)
	}

	t.Run("limit of one entry", func(t *testing.T) {
		parser := NewIncrementalParser(setup.TmpDir+"/limited", false, golang.DetectionModeSemantic, 0, 1, 0)
		schan, _ := parser.ParseIncrementalParallel(t.Context(), twoFiles(setup), 2)

		for range schan {
		}

		if got := parser.cache.Stats().Size; got != 1 {
			t.Errorf("two files and a limit of one entry: the cache holds %d entries", got)
		}
	})

	t.Run("no limit", func(t *testing.T) {
		parser := NewIncrementalParser(setup.TmpDir+"/unlimited", false, golang.DetectionModeSemantic, 0, 0, 0)
		schan, _ := parser.ParseIncrementalParallel(t.Context(), twoFiles(setup), 2)

		for range schan {
		}

		if got := parser.cache.Stats().Size; got != 2 {
			t.Errorf("two files and no limit: the cache holds %d entries", got)
		}
	})
}

func twoFiles(setup *testutil.TestFileSetup) chan string {
	fchan := make(chan string, 2)
	fchan <- setup.GetFilePath("first.go")

	fchan <- setup.GetFilePath("second.go")

	close(fchan)

	return fchan
}

func TestSetTypeAwareDataPicksTheCacheKeyTag(t *testing.T) {
	// The tag keeps the cache keys of the two hash dispositions apart.
	tests := []struct {
		eraseHash bool
		want      string
	}{
		{false, "ta"},
		{true, "sg"},
	}

	for _, tt := range tests {
		parser := NewIncrementalParser(t.TempDir(), false, golang.DetectionModeSemantic, 0, 0, 0)
		if parser.typeAwareTag != "" {
			t.Fatalf("a new parser carries no tag, got %q", parser.typeAwareTag)
		}

		parser.SetTypeAwareData(golang.TypeAwareData{"a.go": {EraseHash: tt.eraseHash}})

		if got := parser.typeAwareTag; got != tt.want {
			t.Errorf("erase hash %t tags the cache key %q, got %q", tt.eraseHash, tt.want, got)
		}
	}
}

func TestProfileFromConvertsTheUnitsOfTheRuntime(t *testing.T) {
	snapshot := runtime.MemStats{
		TotalAlloc:   5 * 1024 * 1024,
		Sys:          128 * 1024 * 1024,
		PauseTotalNs: 2500000,
		NumGC:        7,
	}

	result := profileFrom(snapshot)

	cases := []struct {
		name string
		got  float64
		want float64
	}{
		{"TotalAllocMB", result.TotalAllocMB, 5},
		{"SysMB", result.SysMB, 128},
		{"PauseTotalMS", result.PauseTotalMS, 2.5},
	}

	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: got %g, want %g", c.name, c.got, c.want)
		}
	}

	if result.NumGC != snapshot.NumGC {
		t.Errorf("NumGC: got %d, want %d", result.NumGC, snapshot.NumGC)
	}
}

func TestNormalizeWorkerCountKeepsOneWorkerSequential(t *testing.T) {
	if runtime.GOMAXPROCS(0) < 2 {
		t.Skip("one CPU: a request for one worker and the default are the same")
	}

	if got := normalizeWorkerCount(1); got != 1 {
		t.Errorf("one worker means sequential: got %d", got)
	}
}

func TestBadNodeTypeIsOutsideTheNodeTypeRange(t *testing.T) {
	if BadNodeType >= 0 {
		t.Errorf("the bad-node sentinel must not be a real node type: %d", BadNodeType)
	}
}
