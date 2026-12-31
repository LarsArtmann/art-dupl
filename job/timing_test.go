package job

import (
	"context"
	"testing"
	"time"
)

func TestStageTimingRecordAndSnapshot(t *testing.T) {
	st := NewStageTiming()

	st.Record(StageParse, 100*time.Millisecond)
	st.Record(StageParse, 50*time.Millisecond)
	st.Record(StageTreeBuild, 10*time.Millisecond)

	snap := st.Snapshot()

	if got := snap[StageParse]; got != 150*time.Millisecond {
		t.Errorf("parse = %v, want 150ms", got)
	}

	if got := snap[StageTreeBuild]; got != 10*time.Millisecond {
		t.Errorf("tree-build = %v, want 10ms", got)
	}
}

func TestStageTimingSnapshotIsCopy(t *testing.T) {
	st := NewStageTiming()
	st.Record(StageSerialize, time.Second)

	snap := st.Snapshot()
	snap[StageSerialize] = 0

	if got := st.Snapshot()[StageSerialize]; got != time.Second {
		t.Errorf("mutating the snapshot leaked into the collector: %v", got)
	}
}

func TestRecordStageWithoutTimingIsNoop(t *testing.T) {
	ctx := context.Background()

	if st := StageTimingFrom(ctx); st != nil {
		t.Fatalf("StageTimingFrom(plain ctx) = %v, want nil", st)
	}

	RecordStage(ctx, StageParse, time.Second)
}

func TestWithStageTimingCarriesCollector(t *testing.T) {
	st := NewStageTiming()
	ctx := WithStageTiming(context.Background(), st)

	if got := StageTimingFrom(ctx); got != st {
		t.Fatalf("StageTimingFrom(ctx) = %v, want the injected collector", got)
	}

	RecordStage(ctx, PhaseSearch, 5*time.Millisecond)

	if got := st.Snapshot()[PhaseSearch]; got != 5*time.Millisecond {
		t.Errorf("search = %v, want 5ms", got)
	}
}

func TestMarkTimeRecordsTheInstantOnTheContextTiming(t *testing.T) {
	st := NewStageTiming()
	ctx := WithStageTiming(t.Context(), st)
	at := time.Now()

	MarkTime(ctx, "search drained", at)
	MarkTime(ctx, "search drained", at.Add(time.Hour))
	MarkTime(t.Context(), "no timing on this context", at)

	if got, ok := st.Marked("search drained"); !ok || !got.Equal(at) {
		t.Errorf("the first mark of a name wins: got %v, present %t", got, ok)
	}

	if _, ok := st.Marked("no timing on this context"); ok {
		t.Error("a context without a timing records nothing")
	}
}

func TestStageTimingRecordSpanWidensToTheWallExtent(t *testing.T) {
	st := NewStageTiming()
	base := time.Now()

	// Two concurrent searches (combined mode): each records its own span.
	st.RecordSpan(PhaseSearch, base, base.Add(3*time.Second))
	st.RecordSpan(PhaseSearch, base.Add(time.Second), base.Add(5*time.Second))
	// A span inside the recorded extent must not shrink it.
	st.RecordSpan(PhaseSearch, base.Add(2*time.Second), base.Add(3*time.Second))

	if got := st.Snapshot()[PhaseSearch]; got != 5*time.Second {
		t.Errorf("search span = %v, want the wall extent of 5s, never the sum of 7s", got)
	}
}

func TestStageTimingSpanReplacesSummedTime(t *testing.T) {
	st := NewStageTiming()
	base := time.Now()

	st.Record(PhaseSearch, time.Second)
	st.RecordSpan(PhaseSearch, base, base.Add(2*time.Second))

	if got := st.Snapshot()[PhaseSearch]; got != 2*time.Second {
		t.Errorf("search = %v, want the span of 2s to win over the summed 1s", got)
	}
}

func TestRecordSpanWithoutTimingIsNoop(t *testing.T) {
	RecordSpan(t.Context(), PhaseSearch, time.Now(), time.Now())
}

func TestRecordStageUnderLabelFilesASubStage(t *testing.T) {
	st := NewStageTiming()
	ctx := WithStageTiming(t.Context(), st)

	labeled, cancel := context.WithCancel(WithStageLabel(ctx, "type-aware"))
	defer cancel()

	RecordStage(ctx, StageParse, 30*time.Millisecond)
	RecordStage(labeled, StageParse, 10*time.Millisecond)
	RecordStage(labeled, StageTreeBuild, 4*time.Millisecond)

	snap := st.Snapshot()

	if got := snap[StageParse]; got != 40*time.Millisecond {
		t.Errorf("parse = %v, want both records summed into the stage", got)
	}

	if got := snap[LabeledStage(StageParse, "type-aware")]; got != 10*time.Millisecond {
		t.Errorf("parse (type-aware) = %v, want the labeled record alone", got)
	}

	if _, ok := snap[LabeledStage(StageParse, "type-erased")]; ok {
		t.Error("a label no context carried was recorded")
	}

	if _, ok := snap[LabeledStage(StageSerialize, "type-aware")]; ok {
		t.Error("a stage nothing recorded under the label was filed")
	}
}

func TestIsLabeledStage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		stage, base string
		want        bool
	}{
		{"parse (type-aware)", "parse", true},
		{"parse (type-aware)", "pars", false},
		{"parse ()", "parse", true},
		{"parse", "parse", false},
		{"parse (type-aware", "parse", false},
		{"parse type-aware)", "parse", false},
		{"search-wait (x)", "search", false},
	}

	for _, tc := range tests {
		if got := IsLabeledStage(tc.stage, tc.base); got != tc.want {
			t.Errorf("IsLabeledStage(%q, %q) = %t, want %t", tc.stage, tc.base, got, tc.want)
		}
	}
}
