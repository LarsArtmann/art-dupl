package job

import (
	"context"
	"maps"
	"sync"
	"time"
)

// Pipeline stage names recorded via stage timing. Stages marked "active" sum
// the time each goroutine spends doing that stage's work, so with parallel
// workers a stage total can exceed its wall-clock share — each record is
// goroutine-local active time, not elapsed time.
const (
	// StageCrawl covers file discovery, filtering, and feeding the file
	// channel. Recorded as the wall time of the feed goroutine, which
	// includes back-pressure waits while downstream stages consume.
	StageCrawl = "crawl"
	// StageParse covers AST construction for one file (parse only,
	// serialization is measured separately).
	StageParse = "parse"
	// StageSerialize covers syntax.SerializeWithMaxChildren per file.
	StageSerialize = "serialize"
	// StageTreeBuild covers suffix tree updates per file batch, excluding
	// time blocked waiting on the parser channel.
	StageTreeBuild = "tree-build"
)

// Phase names recorded by the cmd layer. Phases are wall-clock spans and may
// overlap each other where the pipeline streams concurrently.
const (
	// PhaseTypeLoad spans the go/packages type check load performed by
	// --type-aware, --suggest-generics, and combined mode. It happens inside
	// the ingest span (after the file channel drains) and routinely dominates
	// it: type checking is 10-100x slower than parsing.
	PhaseTypeLoad = "type-load"
	// PhaseIngest spans crawl + parse + serialize + tree build (all
	// overlapped) from analysis start until the tree is complete.
	PhaseIngest = "ingest"
	// PhaseSearch spans suffix tree search from spawn until the match
	// channel closes; includes consumer back-pressure while printing.
	PhaseSearch = "search"
	// PhaseSearchWait spans the start of the output phase until the match
	// stream is fully drained: the time the output phase spent waiting for
	// the search, which streams its matches while the tree is still being
	// searched.
	PhaseSearchWait = "search-wait"
	// PhasePrint spans actionability evaluation and output writing after the
	// last match arrived. With PhaseSearchWait it adds up to the wall time
	// of the output phase.
	PhasePrint = "print"
	// PhaseTotal spans the whole analysis.
	PhaseTotal = "total"

	// MarkSearchDrained is the instant the output phase finished draining the
	// match stream. The first mark wins, so a --json-out run attributes its
	// real wait (the initial drain) and not the instant replay.
	MarkSearchDrained = "search-drained"
)

// StageTiming accumulates per-stage durations for one analysis run, plus the
// instants of named marks. It is carried through the analysis context
// (WithStageTiming) so pipeline goroutines can record without signature
// changes, and is safe for concurrent use.
type StageTiming struct {
	mu     sync.Mutex
	stages map[string]time.Duration
	marks  map[string]time.Time
}

// NewStageTiming returns an empty stage timing collector.
func NewStageTiming() *StageTiming {
	return &StageTiming{
		stages: make(map[string]time.Duration),
		marks:  make(map[string]time.Time),
	}
}

type stageTimingContextKey struct{}

// WithStageTiming returns a context whose pipeline stages record into st.
// A nil st disables recording, keeping instrumentation zero-cost.
func WithStageTiming(ctx context.Context, st *StageTiming) context.Context {
	return context.WithValue(ctx, stageTimingContextKey{}, st)
}

// StageTimingFrom returns the collector in ctx, or nil when timing is off.
func StageTimingFrom(ctx context.Context) *StageTiming {
	st, _ := ctx.Value(stageTimingContextKey{}).(*StageTiming)

	return st
}

// RecordStage adds d to the named stage when ctx carries a StageTiming.
func RecordStage(ctx context.Context, stage string, d time.Duration) {
	if st := StageTimingFrom(ctx); st != nil {
		st.Record(stage, d)
	}
}

// Record adds d to the named stage.
func (s *StageTiming) Record(stage string, d time.Duration) {
	s.mu.Lock()
	s.stages[stage] += d
	s.mu.Unlock()
}

// MarkTime records the instant of a named event when ctx carries a
// StageTiming.
func MarkTime(ctx context.Context, name string, at time.Time) {
	if st := StageTimingFrom(ctx); st != nil {
		st.Mark(name, at)
	}
}

// Mark records the instant of a named event. The first mark of a name wins;
// later marks of the same name are ignored.
func (s *StageTiming) Mark(name string, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.marks[name]; !exists {
		s.marks[name] = at
	}
}

// Marked returns the instant recorded for the named event.
func (s *StageTiming) Marked(name string) (time.Time, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	at, ok := s.marks[name]

	return at, ok
}

// Snapshot returns a copy of the accumulated per-stage durations.
func (s *StageTiming) Snapshot() map[string]time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make(map[string]time.Duration, len(s.stages))
	maps.Copy(out, s.stages)

	return out
}
