package threads

import (
	"bytes"
	"context"
	"testing"
	"time"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// The thread's count is already known here, so numbering reads no stream.
func TestNumberGivesStepsTheirPlaceAcrossRuns(t *testing.T) {
	t.Parallel()
	s := NewSteps(nil, nil, nil, quietLogger())
	s.n["th_1"] = 7
	first, second := &pb.Step{Label: "Click", AtMs: 42}, &pb.Step{Label: "Type"}
	evA, evB := &pb.StreamEvent{}, &pb.StreamEvent{Id: "daemon-id"}
	before := time.Now().UnixMilli()
	s.Number(context.Background(), store.Run{ID: "r_1", ThreadID: "th_1"}, evA, first)
	s.Number(context.Background(), store.Run{ID: "r_2", ThreadID: "th_1"}, evB, second)
	if first.Index != 8 || second.Index != 9 {
		t.Fatalf("indexes = %d, %d, want 8, 9", first.Index, second.Index)
	}
	if evA.Id != "step:8" || evB.Id != "step:9" {
		t.Fatalf("event ids = %q, %q, want step:8, step:9", evA.Id, evB.Id)
	}
	if first.AtMs != 42 {
		t.Fatalf("a step's own time was replaced: %d", first.AtMs)
	}
	if second.AtMs < before {
		t.Fatalf("a step with no time got %d, want now", second.AtMs)
	}
}

func TestNumberDropsAnOversizedScreenshotAndNeverPassesBytesOn(t *testing.T) {
	t.Parallel()
	s := NewSteps(nil, nil, nil, quietLogger())
	s.n["th_1"] = 0
	st := &pb.Step{Screenshot: bytes.Repeat([]byte{1}, 4<<20+1)}
	s.Number(context.Background(), store.Run{ThreadID: "th_1"}, &pb.StreamEvent{}, st)
	if st.Screenshot != nil {
		t.Fatal("the screenshot bytes stayed on the step")
	}
	if st.ScreenshotBlob != "" {
		t.Fatalf("an oversized screenshot was kept as %q", st.ScreenshotBlob)
	}
}
