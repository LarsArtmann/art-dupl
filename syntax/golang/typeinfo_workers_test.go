package golang

import (
	"context"
	"errors"
	"go/ast"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

// writeTypeLoadModules builds one tiny Go module per name under root and
// returns their files.
func writeTypeLoadModules(t *testing.T, root string, names []string) []string {
	t.Helper()

	files := make([]string, 0, len(names))
	for _, name := range names {
		dir := filepath.Join(root, name)
		writeFile(t, filepath.Join(dir, "go.mod"), "module "+name+"\n\ngo 1.27\n")

		path := filepath.Join(dir, name+".go")
		writeFile(t, path, "package "+name+"\n\nfunc Value() int { count := 1; return count }\n")
		files = append(files, path)
	}

	return files
}

// stubModuleLoad replaces the per-module load for one test and restores it
// when the test ends. A test that uses it must not run in parallel.
func stubModuleLoad(
	t *testing.T,
	stub func(ctx context.Context, moduleDir string, files []string, eraseHash bool, result TypeAwareData) error,
) {
	t.Helper()

	previous := loadModuleFunc
	loadModuleFunc = stub

	t.Cleanup(func() { loadModuleFunc = previous })
}

// typeOfFirstIdent returns the type the type checker gave the first identifier
// with the given name in the loaded file.
func typeOfFirstIdent(pre *PreloadedAST, name string) string {
	found := ""

	ast.Inspect(pre.File, func(node ast.Node) bool {
		if found != "" {
			return false
		}

		if ident, ok := node.(*ast.Ident); ok && ident.Name == name {
			found = identTypeString(pre.TypeInfo, ident)

			return false
		}

		return true
	})

	return found
}

// TestLoadTypeAwareDataWithOptions_FailingModuleCancelsSiblings pins the
// first-error semantics of the parallel path: the failing module's error is
// the one returned, and a sibling still loading sees its context cancelled.
func TestLoadTypeAwareDataWithOptions_FailingModuleCancelsSiblings(t *testing.T) {
	errBroken := errors.New("broken module")
	siblingStarted := make(chan struct{})
	siblingOutcome := make(chan error, 1)

	stubModuleLoad(t, func(ctx context.Context, moduleDir string, _ []string, _ bool, _ TypeAwareData) error {
		switch filepath.Base(moduleDir) {
		case "broken":
			<-siblingStarted

			return errBroken
		case "slow":
			close(siblingStarted)
			<-ctx.Done()

			siblingOutcome <- ctx.Err()

			return ctx.Err()
		}

		return nil
	})

	files := writeTypeLoadModules(t, t.TempDir(), []string{"broken", "slow"})

	typeData, err := LoadTypeAwareDataWithOptions(context.Background(), files, TypeLoadOptions{Workers: 2})
	if !errors.Is(err, errBroken) {
		t.Fatalf("error = %v, want the broken module's error", err)
	}

	if typeData != nil {
		t.Errorf("expected no result beside the error, got %d files", len(typeData))
	}

	select {
	case siblingErr := <-siblingOutcome:
		if !errors.Is(siblingErr, context.Canceled) {
			t.Errorf("the sibling load ended with %v, want context.Canceled", siblingErr)
		}
	case <-time.After(5 * time.Second):
		t.Error("the sibling load was never cancelled")
	}
}

// TestLoadTypeAwareDataWithOptions_WorkersLoadTheSameData pins the contract
// the worker count must not change: four workers and one worker load the same
// type information for the same files.
func TestLoadTypeAwareDataWithOptions_WorkersLoadTheSameData(t *testing.T) {
	t.Parallel()

	files := writeTypeLoadModules(t, t.TempDir(), []string{"alpha", "bravo", "charlie", "delta", "echo"})

	one, err := LoadTypeAwareDataWithOptions(context.Background(), files, TypeLoadOptions{Workers: 1})
	if err != nil {
		t.Fatalf("one worker: %v", err)
	}

	four, err := LoadTypeAwareDataWithOptions(context.Background(), files, TypeLoadOptions{Workers: 4})
	if err != nil {
		t.Fatalf("four workers: %v", err)
	}

	if len(one) != len(files) || len(four) != len(files) {
		t.Fatalf("loaded %d files with one worker and %d with four, want %d each", len(one), len(four), len(files))
	}

	for _, file := range files {
		single, ok := one[file]
		if !ok {
			t.Errorf("one worker did not load %s", file)

			continue
		}

		parallel, ok := four[file]
		if !ok {
			t.Errorf("four workers did not load %s", file)

			continue
		}

		if single.PkgPath != parallel.PkgPath {
			t.Errorf("%s: package path %q with one worker and %q with four", file, single.PkgPath, parallel.PkgPath)

			continue
		}

		if single.EraseHash != parallel.EraseHash {
			t.Errorf("%s: EraseHash %t with one worker and %t with four", file, single.EraseHash, parallel.EraseHash)
		}

		singleType := typeOfFirstIdent(single, "count")
		parallelType := typeOfFirstIdent(parallel, "count")

		if singleType == "" || singleType != parallelType {
			t.Errorf("%s: type of count is %q with one worker and %q with four, want the same non-empty type",
				file, singleType, parallelType)
		}
	}
}

// TestLoadTypeAwareDataWithOptions_ReportsStaySortedWithWorkers pins that the
// observer still reports in sorted module-root order when the modules finish
// in the opposite order.
func TestLoadTypeAwareDataWithOptions_ReportsStaySortedWithWorkers(t *testing.T) {
	names := []string{"alpha", "bravo", "charlie"}
	files := writeTypeLoadModules(t, t.TempDir(), names)

	stubModuleLoad(t, func(
		ctx context.Context,
		moduleDir string,
		files []string,
		eraseHash bool,
		result TypeAwareData,
	) error {
		position := slices.Index(names, filepath.Base(moduleDir))

		select {
		case <-time.After(time.Duration(len(names)-position) * 20 * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
		}

		result[files[0]] = &PreloadedAST{EraseHash: eraseHash}

		return nil
	})

	var got []string

	_, err := LoadTypeAwareDataWithOptions(context.Background(), files, TypeLoadOptions{
		Workers: len(names),
		Observer: func(report TypeLoadReport) {
			got = append(got, filepath.Base(report.ModuleDir))
		},
	})
	if err != nil {
		t.Fatalf("LoadTypeAwareDataWithOptions failed: %v", err)
	}

	if !slices.Equal(got, names) {
		t.Errorf("report order = %v, want %v", got, names)
	}
}

// TestLoadTypeAwareDataWithOptions_BoundsModulesInFlight pins the bound: no
// more than Workers modules load at once, and the bound is reached.
func TestLoadTypeAwareDataWithOptions_BoundsModulesInFlight(t *testing.T) {
	const workers = 2

	var inFlight, peak atomic.Int32

	release := make(chan struct{})

	stubModuleLoad(t, func(ctx context.Context, _ string, files []string, _ bool, result TypeAwareData) error {
		current := inFlight.Add(1)
		defer inFlight.Add(-1)

		for {
			highest := peak.Load()
			if current <= highest || peak.CompareAndSwap(highest, current) {
				break
			}
		}

		select {
		case <-release:
		case <-ctx.Done():
			return ctx.Err()
		}

		result[files[0]] = &PreloadedAST{}

		return nil
	})

	files := writeTypeLoadModules(t, t.TempDir(), []string{"m1", "m2", "m3", "m4", "m5", "m6"})

	done := make(chan error, 1)

	go func() {
		_, err := LoadTypeAwareDataWithOptions(context.Background(), files, TypeLoadOptions{Workers: workers})
		done <- err
	}()

	deadline := time.After(10 * time.Second)

	for peak.Load() < workers {
		select {
		case <-deadline:
			t.Fatal("the worker bound was never reached")
		case <-time.After(time.Millisecond):
		}
	}

	close(release)

	if err := <-done; err != nil {
		t.Fatalf("LoadTypeAwareDataWithOptions failed: %v", err)
	}

	if got := peak.Load(); got != workers {
		t.Errorf("peak modules in flight = %d, want %d", got, workers)
	}
}

// TestLoadTypeAwareDataWithOptions_CanceledContextMidLoadReturnsCanceled pins
// the cancellation path of the parallel load: a context cancelled while the
// modules are loading ends the load with context.Canceled and no result.
func TestLoadTypeAwareDataWithOptions_CanceledContextMidLoadReturnsCanceled(t *testing.T) {
	started := make(chan struct{}, 2)

	stubModuleLoad(t, func(ctx context.Context, _ string, _ []string, _ bool, _ TypeAwareData) error {
		started <- struct{}{}

		<-ctx.Done()

		return ctx.Err()
	})

	files := writeTypeLoadModules(t, t.TempDir(), []string{"one", "two"})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)

	go func() {
		_, err := LoadTypeAwareDataWithOptions(ctx, files, TypeLoadOptions{Workers: 2})
		done <- err
	}()

	<-started
	<-started

	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("error = %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the load did not end after the context was cancelled")
	}
}
