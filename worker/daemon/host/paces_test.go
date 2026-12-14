package host

import (
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/structpb"

	"example.com/app/project/side"
)

// D7: the project side on a computer follows the timings and limits the broker was started with, as the mirror
// carries them; one the mirror leaves out stays the computer's own.
func TestTheMirrorsPacesAreFollowed(t *testing.T) {
	p, err := structpb.NewStruct(map[string]any{
		"pull_poll_ms": 2000, "pull_idle_ms": 60000, "question_wait_ms": 4000, "retention_ms": 3600000,
		"checkpoint_max_bytes": 65536, "checkpoint_keep_ms": 3000, "approval_ttl_ms": 120000,
		"schedule_jitter_ms": 1000, "schedule_retry_ms": 5000,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := side.Config{
		PullPoll: 2 * time.Second, PullIdle: time.Minute, QuestionWait: 4 * time.Second, Retention: time.Hour,
		CheckpointMaxBytes: 65536, CheckpointKeep: 3 * time.Second, ApprovalTTL: 2 * time.Minute,
		ScheduleJitter: time.Second, ScheduleRetryBackoff: 5 * time.Second,
	}
	if got := pacesOf(p.Fields); got != want {
		t.Fatalf("pacesOf = %+v, want %+v", got, want)
	}
	old, _ := structpb.NewStruct(map[string]any{"pull_poll_ms": 2000, "pull_idle_ms": 60000})
	if got := pacesOf(old.Fields); got != (side.Config{PullPoll: 2 * time.Second, PullIdle: time.Minute}) {
		t.Fatalf("an older broker's mirror gives %+v: what it leaves out must stay zero", got)
	}
}
