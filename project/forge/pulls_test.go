package forge

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

func TestLinkIsTheChipAMessageCarries(t *testing.T) {
	t.Parallel()
	if got := link("acme/app", 142); got != "[#142](pr:acme/app#142)" {
		t.Errorf("link = %q", got)
	}
	if !prLink.MatchString(link("acme/a.b-c_d", 1)) {
		t.Error("a link the forge writes is not one it reads")
	}
}

func TestUnavailableTellsAMissingPullRequestFromAnOutage(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		err  error
		code string
	}{
		{"GitHub 404", &seam.GitHubError{Status: http.StatusNotFound, Message: "Not Found"}, "not_found"},
		{"a wrapped 404", errors.Join(errors.New("pull"), &seam.GitHubError{Status: http.StatusNotFound}), "not_found"},
		{"GitHub 500", &seam.GitHubError{Status: http.StatusInternalServerError, Message: "boom"}, "unavailable"},
		{"GitHub 403", &seam.GitHubError{Status: http.StatusForbidden, Message: "rate limited"}, "unavailable"},
		{"not connected", errors.New("GitHub is not connected"), "unavailable"},
		{"timeout", context.DeadlineExceeded, "unavailable"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			we := wireErr(t, unavailable(c.err), c.code)
			if c.code == "unavailable" && we.Message != c.err.Error() {
				t.Errorf("message = %q, want the cause %q", we.Message, c.err.Error())
			}
		})
	}
}

func TestDeniedIsARefusalToReadChecks(t *testing.T) {
	t.Parallel()
	cs := []seam.Check{{Name: "build", State: "passed"}}
	for _, status := range []int{http.StatusForbidden, http.StatusUnprocessableEntity} {
		got, err := denied(cs, &seam.GitHubError{Status: status})
		if !errors.Is(err, errDenied) || got != nil {
			t.Errorf("denied(%d) = %v, %v", status, got, err)
		}
	}
	other := &seam.GitHubError{Status: http.StatusBadGateway}
	if got, err := denied(nil, other); !errors.Is(err, other) || got != nil {
		t.Errorf("denied(502) = %v, %v", got, err)
	}
	if got, err := denied(cs, nil); err != nil || len(got) != 1 {
		t.Errorf("denied(ok) = %v, %v", got, err)
	}
}

func TestSummaryIsOneWordForAllChecks(t *testing.T) {
	t.Parallel()
	c := func(states ...string) []seam.Check {
		var out []seam.Check
		for _, s := range states {
			out = append(out, seam.Check{State: s})
		}
		return out
	}
	cases := []struct {
		name string
		in   []seam.Check
		want string
	}{
		{"no checks", nil, "none"},
		{"only skipped", c("skipped", "skipped"), "none"},
		{"all passed", c("passed", "passed"), "passed"},
		{"passed and skipped", c("skipped", "passed"), "passed"},
		{"one still running", c("passed", "running", "passed"), "running"},
		{"running then passed stays running", c("running", "passed"), "running"},
		{"one failed", c("passed", "failed"), "failed"},
		{"failed beats running", c("running", "failed", "running"), "failed"},
		{"a state it does not know", c("queued"), "none"},
	}
	for _, tc := range cases {
		if got := summary(tc.in); got != tc.want {
			t.Errorf("%s: summary = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestSortChecksPutsWhatNeedsYouFirst(t *testing.T) {
	t.Parallel()
	cs := []seam.Check{
		{Name: "lint", State: "passed"},
		{Name: "docs", State: "skipped"},
		{Name: "e2e", State: "running"},
		{Name: "unit", State: "failed"},
		{Name: "build", State: "passed"},
		{Name: "a11y", State: "failed"},
	}
	sortChecks(cs)
	var got []string
	for _, c := range cs {
		got = append(got, c.Name)
	}
	if want := []string{"a11y", "unit", "e2e", "build", "lint", "docs"}; !reflect.DeepEqual(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func TestChecksWithoutAnAppReadsWithTheWorkspaceToken(t *testing.T) {
	t.Parallel()
	gh := newGitHub(false)
	gh.repo("acme/app").checks = []seam.Check{{Name: "build", State: "passed"}}
	s, _ := bare(gh, fakeLeases{token: "workspace-token"})
	cs, err := s.checks(context.Background(), "acme/app", "abc")
	if err != nil || len(cs) != 1 {
		t.Fatalf("checks = %v, %v", cs, err)
	}
	gh.repo("acme/app").checksErr = &seam.GitHubError{Status: http.StatusForbidden}
	if _, err := s.checks(context.Background(), "acme/app", "abc"); !errors.Is(err, errDenied) {
		t.Errorf("err = %v, want errDenied", err)
	}
	if gh.checksAsk != 0 {
		t.Errorf("a checks token was asked for without an App")
	}
	s2, _ := bare(newGitHub(false), fakeLeases{})
	if _, err := s2.checks(context.Background(), "acme/app", "abc"); err == nil {
		t.Error("checks answered with GitHub not connected")
	}
}

func TestChecksWithAnAppUsesTheChecksToken(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	gh.repo("acme/app").checks = []seam.Check{{Name: "build", State: "failed"}}
	s, _ := bare(gh, fakeLeases{})
	cs, err := s.checks(context.Background(), "acme/app", "abc")
	if err != nil || len(cs) != 1 || cs[0].State != "failed" {
		t.Fatalf("checks = %v, %v", cs, err)
	}
	if got := gh.repo("acme/app").usedTokens; len(got) != 1 || got[0] != "checks-token" {
		t.Errorf("tokens used = %v, want only the checks token", got)
	}
}

func TestChecksRememberARefusalForAWhile(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	gh.checksErr = &seam.GitHubError{Status: http.StatusUnprocessableEntity, Message: "no checks permission"}
	s, _ := bare(gh, fakeLeases{})
	ctx := context.Background()
	for range 3 {
		if _, err := s.checks(ctx, "acme/app", "abc"); !errors.Is(err, errDenied) {
			t.Fatalf("err = %v, want errDenied", err)
		}
	}
	if gh.checksAsk != 1 {
		t.Errorf("GitHub was asked %d times within the wait, want 1", gh.checksAsk)
	}
	// Another repository is asked on its own.
	gh.checksErr = nil
	if _, err := s.checks(ctx, "acme/lib", "abc"); err != nil {
		t.Errorf("acme/lib: %v", err)
	}
	s.mu.Lock()
	s.denied["acme/app"] = time.Now().Add(-deniedFor - time.Second)
	s.mu.Unlock()
	if _, err := s.checks(ctx, "acme/app", "abc"); err != nil {
		t.Errorf("after the wait: %v", err)
	}
	if gh.checksAsk != 3 {
		t.Errorf("GitHub was asked %d times, want 3", gh.checksAsk)
	}
}

func TestChecksDoNotRememberAnOutage(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	gh.checksErr = &seam.GitHubError{Status: http.StatusBadGateway}
	s, _ := bare(gh, fakeLeases{})
	for range 2 {
		if _, err := s.checks(context.Background(), "acme/app", "abc"); err == nil || errors.Is(err, errDenied) {
			t.Fatalf("err = %v, want the outage", err)
		}
	}
	if gh.checksAsk != 2 {
		t.Errorf("GitHub was asked %d times, want 2", gh.checksAsk)
	}
}

func TestEmitTellsAStreamAPullRequestChanged(t *testing.T) {
	t.Parallel()
	s, h := bare(newGitHub(true), fakeLeases{})
	p := &pb.PullRequest{Repo: "acme/app", Number: 7, State: "open"}
	s.emit(context.Background(), "chat:p1", p)
	if len(h.events) != 1 {
		t.Fatalf("events = %v", h.events)
	}
	e := h.events[0]
	if e.stream != "chat:p1" || e.ev.Id != "pr:acme/app#7" || e.ev.Kind != "pr.changed" || e.ev.GetPullRequestChanged().GetPullRequest() != p {
		t.Errorf("event = %v on %s", e.ev, e.stream)
	}
}
