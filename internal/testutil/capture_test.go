package testutil

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

func TestCopyToBufferSurfacesCopyError(t *testing.T) {
	t.Parallel()

	boom := errors.New("read exploded")
	src := &errReader{err: boom, n: 3}
	var dst strings.Builder

	done := make(chan error)
	CopyToBuffer(&dst, src, done)

	copyErr := <-done
	if !errors.Is(copyErr, boom) {
		t.Fatalf("CopyToBuffer error = %v, want %v", copyErr, boom)
	}
	if dst.Len() == 0 {
		t.Error("partial data written before the error was lost")
	}
}

func TestCopyToBufferNilErrorOnSuccess(t *testing.T) {
	t.Parallel()

	var dst strings.Builder

	done := make(chan error)
	CopyToBuffer(&dst, strings.NewReader("hello"), done)

	if err := <-done; err != nil {
		t.Fatalf("unexpected error on clean copy: %v", err)
	}
	if dst.String() != "hello" {
		t.Errorf("dst = %q, want %q", dst.String(), "hello")
	}
}

// errReader yields n bytes then fails with err.
type errReader struct {
	err error
	n   int
}

func (r *errReader) Read(p []byte) (int, error) {
	if r.n <= 0 {
		return 0, r.err
	}
	n := min(r.n, len(p))
	r.n -= n

	for i := range n {
		p[i] = 'x'
	}

	return n, nil
}

var _ io.Reader = (*errReader)(nil)

// injectStderrCopyFailure swaps the copyToBuffer seam so the second copy call
// (stderr) fails with io.ErrClosedPipe while the stdout copy proceeds normally.
// The stub signals done from a goroutine, matching CopyToBuffer's contract: an
// inline send on the unbuffered channel would deadlock CaptureStdoutStderr
// before it reaches its done-channel receive.
func injectStderrCopyFailure(t *testing.T) {
	t.Helper()

	realCopy := copyToBuffer
	t.Cleanup(func() { copyToBuffer = realCopy })

	calls := 0

	copyToBuffer = func(dst io.Writer, src io.Reader, done chan<- error) {
		calls++

		if calls == 2 {
			go func() {
				done <- io.ErrClosedPipe
				close(done)
			}()

			return
		}

		realCopy(dst, src, done)
	}
}

func TestCaptureStdoutStderrPassesThroughFnError(t *testing.T) {
	sentinel := errors.New("fn failed")

	stdout, stderr, err := CaptureStdoutStderr(func() error {
		fmt.Println("to stdout")
		fmt.Fprintln(os.Stderr, "to stderr")

		return sentinel
	})

	if err != sentinel {
		t.Fatalf("err = %v, want the fn sentinel %v itself", err, sentinel)
	}

	if got := string(stdout); got != "to stdout\n" {
		t.Errorf("stdout = %q, want %q", got, "to stdout\n")
	}

	if got := string(stderr); got != "to stderr\n" {
		t.Errorf("stderr = %q, want %q", got, "to stderr\n")
	}
}

func TestCaptureStdoutStderrTagsCopyFailureAsOrchestration(t *testing.T) {
	injectStderrCopyFailure(t)

	stdout, _, err := CaptureStdoutStderr(func() error {
		fmt.Println("kept stdout")

		return nil
	})

	if err == nil {
		t.Fatal("err = nil, want a copy failure annotated as testutil.capture_copy")
	}

	if got := errorfamily.Classify(err); got != errorfamily.Orchestration {
		t.Errorf("err = %v, want Orchestration family (errorfamily.Classify), got %v", err, got)
	}

	if !errors.Is(err, io.ErrClosedPipe) {
		t.Errorf("err = %v, want errors.Is(err, io.ErrClosedPipe)", err)
	}

	if got := string(stdout); got != "kept stdout\n" {
		t.Errorf("stdout = %q, want %q", got, "kept stdout\n")
	}
}

func TestCaptureStdoutStderrKeepsFnErrorAlongCopyFailure(t *testing.T) {
	injectStderrCopyFailure(t)

	sentinel := errors.New("fn failed too")

	_, _, err := CaptureStdoutStderr(func() error {
		return sentinel
	})

	if err == nil {
		t.Fatal("err = nil, want a combined fn + copy failure")
	}

	if !errors.Is(err, sentinel) {
		t.Errorf("err = %v, want errors.Is(err, sentinel)", err)
	}

	if !errors.Is(err, io.ErrClosedPipe) {
		t.Errorf("err = %v, want errors.Is(err, io.ErrClosedPipe)", err)
	}

	if got := errorfamily.Classify(err); got != errorfamily.Orchestration {
		t.Errorf("err = %v, want Orchestration family (errorfamily.Classify), got %v", err, got)
	}
}

func TestCaptureCombinedOutputConcatenatesStdoutThenStderr(t *testing.T) {
	combined, err := CaptureCombinedOutput(func() error {
		fmt.Println("first stdout")
		fmt.Fprintln(os.Stderr, "first stderr")
		fmt.Println("second stdout")

		return nil
	})
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}

	want := "first stdout\nsecond stdout\nfirst stderr\n"

	if got := string(combined); got != want {
		t.Errorf("combined = %q, want %q", got, want)
	}
}
