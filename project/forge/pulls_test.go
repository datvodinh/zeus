package forge

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"

	"example.com/app/shared/seam"
)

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
