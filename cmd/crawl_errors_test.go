package cmd

import (
	"errors"
	"os"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

func TestUnreadableEntriesNilReceiver(t *testing.T) {
	t.Parallel()

	var u *unreadableEntries

	u.add("some/path", errors.New("denied")) // must not panic

	if err := u.Err(); err != nil {
		t.Errorf("Err() of a nil receiver = %v, want nil", err)
	}
}

func TestUnreadableEntriesAddNilErrRecordsNothing(t *testing.T) {
	t.Parallel()

	u := newUnreadableEntries()

	u.add("some/path", nil)

	if err := u.Err(); err != nil {
		t.Errorf("Err() after add with a nil err = %v, want nil", err)
	}
}

func TestUnreadableEntriesOneEntry(t *testing.T) {
	t.Parallel()

	u := newUnreadableEntries()

	cause := os.NewSyscallError("open", errors.New("permission denied"))
	u.add("some/locked", cause)

	err := u.Err()
	if err == nil {
		t.Fatal("Err() after one add = nil, want a coded error")
	}

	if code := errorfamily.Code(err); code != "path.read" {
		t.Errorf("Code(err) = %q, want path.read", code)
	}

	if family := errorfamily.Classify(err); family != errorfamily.Infrastructure {
		t.Errorf("Classify(err) = %v, want Infrastructure", family)
	}

	want := "1 entries could not be read; the first: some/locked: " + cause.Error()
	if got := err.Error(); !strings.Contains(got, want) {
		t.Errorf("Err() message = %q, want it to contain %q", got, want)
	}
}

func TestUnreadableEntriesSeveralEntries(t *testing.T) {
	t.Parallel()

	u := newUnreadableEntries()

	first := errors.New("first denied")
	u.add("a/locked", first)
	u.add("b/vanished", errors.New("second denied"))

	err := u.Err()
	if err == nil {
		t.Fatal("Err() after two adds = nil, want a coded error")
	}

	if code := errorfamily.Code(err); code != "path.read" {
		t.Errorf("Code(err) = %q, want path.read", code)
	}

	if family := errorfamily.Classify(err); family != errorfamily.Infrastructure {
		t.Errorf("Classify(err) = %v, want Infrastructure", family)
	}

	want := "2 entries could not be read; the first: a/locked: " + first.Error()
	if got := err.Error(); !strings.Contains(got, want) {
		t.Errorf("Err() message = %q, want it to contain %q", got, want)
	}
}

func TestUnreadableEntriesErrNilWhenEmpty(t *testing.T) {
	t.Parallel()

	u := newUnreadableEntries()

	if err := u.Err(); err != nil {
		t.Errorf("Err() of an empty collector = %v, want nil", err)
	}
}
