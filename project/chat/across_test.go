package chat

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/seam"
)

func TestAcrossStopsAfterFiveRoundsUntilAPersonSpeaks(t *testing.T) {
	t.Parallel()
	var a across
	for i := range acrossRounds {
		if err := a.allow("p1", "p2", false); err != nil {
			t.Fatalf("message %d refused: %v", i+1, err)
		}
	}
	err := a.allow("p1", "p2", false)
	if codeOf(err) != "rate_limited" {
		t.Fatalf("message past the rounds: got %v, want rate_limited", err)
	}
	if err := a.allow("p1", "p3", false); err != nil {
		t.Fatalf("another project is counted on its own: %v", err)
	}
	if err := a.allow("p2", "p1", false); err != nil {
		t.Fatalf("the other direction is counted on its own: %v", err)
	}
	if err := a.allow("p1", "p2", true); err != nil {
		t.Fatalf("a turn a person started counts from zero again: %v", err)
	}
}

func TestAcrossRefusedMessageIsNotCounted(t *testing.T) {
	t.Parallel()
	var a across
	for range acrossRounds {
		_ = a.allow("p1", "p2", false)
	}
	for range 20 {
		if err := a.allow("p1", "p2", false); codeOf(err) != "rate_limited" {
			t.Fatalf("got %v, want rate_limited", err)
		}
	}
	if n := len(a.sent["p1"]); n != acrossRounds {
		t.Fatalf("refused messages were counted toward the minute: %d sends recorded, want %d", n, acrossRounds)
	}
}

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

func TestAcrossForgetsSendsOlderThanAMinute(t *testing.T) {
	t.Parallel()
	var a across
	_ = a.allow("p1", "seed", false)
	old := time.Now().Add(-2 * time.Minute)
	a.sent["p1"] = nil
	for range acrossPerMinute {
		a.sent["p1"] = append(a.sent["p1"], old)
	}
	if err := a.allow("p1", "p2", false); err != nil {
		t.Fatalf("sends from two minutes ago still counted: %v", err)
	}
	if n := len(a.sent["p1"]); n != 1 {
		t.Fatalf("old sends kept: %d recorded, want 1", n)
	}
}

func TestListProjectsLeavesOutTheAskingProject(t *testing.T) {
	t.Parallel()
	h := &fakeHost{projects: []seam.ProjectName{{ID: "p1", Name: "One"}, {ID: "p2", Name: "Two"}, {ID: "p3", Name: "Three"}}}
	out, err := unitCoordinator(h).listProjects(context.Background(), "p2")
	if err != nil {
		t.Fatal(err)
	}
	var got struct{ Projects []seam.ProjectName }
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not JSON: %v: %s", err, out)
	}
	if len(got.Projects) != 2 || got.Projects[0].ID != "p1" || got.Projects[1].ID != "p3" {
		t.Fatalf("got %+v, want p1 and p3", got.Projects)
	}
}

func TestListProjectsWithNoOthersIsAnEmptyList(t *testing.T) {
	t.Parallel()
	h := &fakeHost{projects: []seam.ProjectName{{ID: "p1", Name: "One"}}}
	out, err := unitCoordinator(h).listProjects(context.Background(), "p1")
	if err != nil || out != `{"projects":[]}` {
		t.Fatalf("got %q, %v; want an empty JSON list, not null", out, err)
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
			_, err := unitCoordinator(h).messageProject(context.Background(), "wk_1", "p1", c.to, c.text)
			if codeOf(err) != "bad_request" || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want bad_request with %q", err, c.want)
			}
			if len(h.sent) != 0 {
				t.Fatalf("a refused message was sent: %+v", h.sent)
			}
		})
	}
}

func TestMessageProjectSendsTheTrimmedTextCountedInCharacters(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	text := strings.Repeat("é", acrossMax)
	out, err := unitCoordinator(h).messageProject(context.Background(), "wk_1", "p1", "p2", "  "+text+"\n")
	if err != nil || out != `{"ok":true}` {
		t.Fatalf("got %q, %v", out, err)
	}
	want := seam.ProjectMessage{From: "p1", To: "p2", Text: text}
	if len(h.sent) != 1 || h.sent[0] != want {
		t.Fatalf("sent %+v, want one message p1 to p2 with the trimmed text", h.sent)
	}
}

func TestMessageProjectStopsAfterFiveUnlessAPersonStartedTheTurn(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := unitCoordinator(h)
	ctx := context.Background()
	s.wakes.Store("wk_auto", &wakeTurn{kind: "thread.message", start: time.Now()})
	s.wakes.Store("wk_person", &wakeTurn{kind: "chat.message", start: time.Now()})
	for i := range acrossRounds {
		if _, err := s.messageProject(ctx, "wk_auto", "p1", "p2", "ping"); err != nil {
			t.Fatalf("message %d: %v", i+1, err)
		}
	}
	if _, err := s.messageProject(ctx, "wk_auto", "p1", "p2", "ping"); codeOf(err) != "rate_limited" {
		t.Fatalf("sixth message with no person: got %v, want rate_limited", err)
	}
	if _, err := s.messageProject(ctx, "wk_person", "p1", "p2", "ping"); err != nil {
		t.Fatalf("a person's turn starts the count again: %v", err)
	}
	if len(h.sent) != acrossRounds+1 {
		t.Fatalf("%d messages reached the control side, want %d", len(h.sent), acrossRounds+1)
	}
}

func TestMessageProjectPassesOnTheControlSideError(t *testing.T) {
	t.Parallel()
	boom := errors.New("that project's place is away")
	_, err := unitCoordinator(&fakeHost{sendErr: boom}).messageProject(context.Background(), "", "p1", "p2", "hello")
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
