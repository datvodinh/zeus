package server

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
)

func TestDefaultsFillsEveryTimingKnobLeftAtZero(t *testing.T) {
	t.Parallel()
	var cfg Config
	cfg.Defaults()
	want := Config{
		HeartbeatEvery: 15 * time.Second, OfflineAfter: 30 * time.Second, HandBack: 2 * time.Minute, BackupEvery: 10 * time.Minute,
		StandbyAfter: 2 * time.Minute, StandbyEvery: 30 * time.Second, MoveAfter: time.Minute, Retention: 30 * 24 * time.Hour,
		CheckpointMaxBytes: 200 << 20, CheckpointKeep: 7 * 24 * time.Hour, ApprovalTTL: 30 * time.Minute, QuestionWait: 2 * time.Minute,
		ScheduleRetryBackoff: 30 * time.Second, BackupMaxBytes: 4 << 30, WorkspaceIdle: 10 * time.Minute,
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Fatalf("Defaults = %+v\nwant %+v", cfg, want)
	}
}

func TestDefaultsKeepsWhatWasSetAndDerivesOfflineFromTheHeartbeat(t *testing.T) {
	t.Parallel()
	cfg := Config{HeartbeatEvery: 4 * time.Second}
	cfg.Defaults()
	if cfg.OfflineAfter != 8*time.Second {
		t.Fatalf("OfflineAfter = %s, want two heartbeats", cfg.OfflineAfter)
	}
	set := Config{
		HeartbeatEvery: time.Second, OfflineAfter: 9 * time.Second, HandBack: time.Second, BackupEvery: time.Second, StandbyAfter: time.Second,
		StandbyEvery: time.Second, MoveAfter: time.Second, Retention: time.Second, CheckpointMaxBytes: 1, CheckpointKeep: time.Second,
		ApprovalTTL: time.Second, QuestionWait: time.Second, ScheduleRetryBackoff: time.Second, BackupMaxBytes: 1, WorkspaceIdle: time.Second,
	}
	got := set
	got.Defaults()
	if !reflect.DeepEqual(got, set) {
		t.Fatalf("Defaults changed set knobs: %+v", got)
	}
}

func TestBadIsABadRequestWithItsWords(t *testing.T) {
	t.Parallel()
	var we *wire.Error
	if err := bad("no %s", "host"); !errors.As(err, &we) || we.Code != "bad_request" || we.Message != "no host" {
		t.Fatalf("bad = %v", err)
	}
}
