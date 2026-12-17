package side

import (
	"context"
	"testing"
	"time"
)

func TestWorkspaceTimeZoneFallsBackToUTC(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		`{"timeZone":"Asia/Ho_Chi_Minh"}`: "Asia/Ho_Chi_Minh",
		`{"timeZone":"Mars/Olympus"}`:     "UTC",
		`{"timeZone":"../../etc/passwd"}`: "UTC",
		`{}`:                              "UTC",
	}
	for stored, want := range cases {
		s := unitSide(fakeDB{setting: []byte(stored)})
		if got := s.workspaceTZ(context.Background()); got.String() != want {
			t.Errorf("%s: got %s, want %s", stored, got, want)
		}
		if got := (memoryHost{s}).TimeZone(context.Background()); got.String() != want {
			t.Errorf("%s: memory reads %s, want %s", stored, got, want)
		}
		if got := (filesHost{s}).TimeZone(context.Background()); got.String() != want {
			t.Errorf("%s: files read %s, want %s", stored, got, want)
		}
	}
	s := unitSide(fakeDB{})
	if got := s.workspaceTZ(context.Background()); got != time.UTC {
		t.Errorf("no settings: %s", got)
	}
	if got := (scheduleHost{s}).TimeZone(context.Background()); got != "UTC" {
		t.Errorf("schedules read %q", got)
	}
}

func TestOutputListPassesOnAStoreFailure(t *testing.T) {
	t.Parallel()
	s := unitSide(fakeDB{})
	if out, err := s.OutputList(context.Background(), "p1"); err == nil || out != nil {
		t.Fatalf("got %v, %v; want the store's error", out, err)
	}
}
