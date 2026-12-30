package cmd

import (
	"context"
	"fmt"
	"sync"

	errorfamily "github.com/larsartmann/go-error-family"
)

// unreadableEntry is one tree entry a crawl could not read: the coded error
// the collector stores, plus the raw parts the summary in Err is built from.
type unreadableEntry struct {
	coded error
	path  string
	err   error
}

// unreadableEntries collects the entries of the tree a crawl could not read.
// The crawl runs in its own goroutine whose only output is the file channel,
// so the walk cannot return an error to its callers; it records every
// unreadable entry here instead, and the tree build fails the run with one
// coded error once the crawl has finished. All methods are safe for
// concurrent use and on a nil receiver.
type unreadableEntries struct {
	mu      sync.Mutex
	entries []unreadableEntry
}

// newUnreadableEntries returns an empty collector.
func newUnreadableEntries() *unreadableEntries {
	return &unreadableEntries{}
}

// add records one unreadable entry as a coded Infrastructure error of code
// path.read. A nil err (an entry that was read fine) and a nil receiver
// record nothing.
func (u *unreadableEntries) add(path string, err error) {
	if u == nil || err == nil {
		return
	}

	u.mu.Lock()
	defer u.mu.Unlock()

	u.entries = append(u.entries, unreadableEntry{
		coded: errorfamily.New(errorfamily.Infrastructure, "path.read", path+": "+err.Error()).WithCause(err),
		path:  path,
		err:   err,
	})
}

// Err returns one coded error covering every recorded entry: family
// Infrastructure, code path.read, naming the count and the first entry. It
// returns nil when no entry was recorded or when the receiver is nil. The
// first recorded entry stays reachable as the cause, so callers can walk to
// the underlying operating-system error.
func (u *unreadableEntries) Err() error {
	if u == nil {
		return nil
	}

	u.mu.Lock()
	defer u.mu.Unlock()

	if len(u.entries) == 0 {
		return nil
	}

	first := u.entries[0]

	return errorfamily.New(
		errorfamily.Infrastructure,
		"path.read",
		fmt.Sprintf("%d entries could not be read; the first: %s", len(u.entries), first.path+": "+first.err.Error()),
	).WithCause(first.coded)
}

// unreadableEntriesKey carries a crawl's collector in the context.
type unreadableEntriesKey struct{}

// withUnreadableEntries returns a context under which the crawl records every
// entry it cannot read into c.
func withUnreadableEntries(ctx context.Context, c *unreadableEntries) context.Context {
	return context.WithValue(ctx, unreadableEntriesKey{}, c)
}

// unreadableEntriesFrom returns the collector the context carries, or nil
// when the context has none; add and Err are nil-receiver-safe, so a crawl
// without a collector skips recording instead of failing.
func unreadableEntriesFrom(ctx context.Context) *unreadableEntries {
	c, _ := ctx.Value(unreadableEntriesKey{}).(*unreadableEntries)

	return c
}
