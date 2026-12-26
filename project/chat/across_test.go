package chat

import (
	"context"
	"errors"
	"strings"
	"testing"

	"example.com/app/shared/seam"
)

func TestAcrossLimitsAProjectToTenAMinuteOverAllProjects(t *testing.T) {
	t.Parallel()
	var a across
	for i := range acrossPerMinute {
		to := "other" + string(rune('a'+i))
		if err := a.allow("p1", to, false); err != nil {
			t.Fatalf("message %d refused: %v", i+1, err)
		}
	}
	err := a.allow("p1", "fresh", true)
	if codeOf(err) != "rate_limited" || !strings.Contains(err.Error(), "in a minute") {
		t.Fatalf("eleventh message in a minute: got %v, want the per-minute refusal", err)
	}
	if err := a.allow("p2", "fresh", false); err != nil {
		t.Fatalf("another sender has its own minute: %v", err)
	}
}

func TestListProjectsPassesOnTheControlSideError(t *testing.T) {
	t.Parallel()
	boom := errors.New("control side is away")
	_, err := unitCoordinator(&fakeHost{projectsErr: boom}).listProjects(context.Background(), "p1")
	if !errors.Is(err, boom) {
		t.Fatalf("got %v, want %v", err, boom)
	}
}

func TestMessageProjectRefusals(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, to, text, want string
	}{
		{"no project", "", "hello", "project and text are needed"},
		{"no text", "p2", "", "project and text are needed"},
		{"only spaces", "p2", " \n\t ", "project and text are needed"},
		{"itself", "p1", "hello", "that is this project"},
		{"too long", "p2", strings.Repeat("é", acrossMax+1), "at most 4000 characters"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			h := &fakeHost{}
			_, err := unitCoordinator(h).messageProject(context.Background(), false, "p1", c.to, c.text)
			if codeOf(err) != "bad_request" || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want bad_request with %q", err, c.want)
			}
			if len(h.sent) != 0 {
				t.Fatalf("a refused message was sent: %+v", h.sent)
			}
		})
	}
}

func TestMessageProjectPassesOnTheControlSideError(t *testing.T) {
	t.Parallel()
	boom := errors.New("that project's place is away")
	_, err := unitCoordinator(&fakeHost{sendErr: boom}).messageProject(context.Background(), false, "p1", "p2", "hello")
	if !errors.Is(err, boom) {
		t.Fatalf("got %v, want %v", err, boom)
	}
}

func TestFromProjectRefusesAProjectThatIsNotHere(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	err := unitCoordinator(h).FromProject(context.Background(), seam.ProjectMessage{From: "p1", To: "nowhere", Text: "hi"})
	if codeOf(err) != "not_found" {
		t.Fatalf("got %v, want not_found", err)
	}
	if len(h.emits) != 0 {
		t.Fatalf("a message for an unknown project reached a chat: %+v", h.emits)
	}
}

func TestMessageThreadRefusesAThreadThatDoesNotExist(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	out, err := unitCoordinator(h).messageThread(context.Background(), "p1", "nowhere", "hello", false)
	if codeOf(err) != "not_found" || out != "" {
		t.Fatalf("got %q, %v; want not_found", out, err)
	}
	if len(h.emits) != 0 {
		t.Fatalf("a relay line was written for a message that went nowhere: %+v", h.emits)
	}
}
