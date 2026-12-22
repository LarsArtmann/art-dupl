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
