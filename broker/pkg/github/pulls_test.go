package github

import (
	"context"
	"reflect"
	"testing"

	"example.com/app/shared/seam"
)

const (
	runsRoute   = "GET /repos/acme/api/commits/abc/check-runs?per_page=100&filter=latest"
	statusRoute = "GET /repos/acme/api/commits/abc/status?per_page=100"
)

func TestChecksListsCheckRunsThenStatuses(t *testing.T) {
	t.Parallel()
	h := newHub(t).
		on(runsRoute, 200, `{"check_runs":[
			{"name":"build","status":"completed","conclusion":"success","html_url":"u1","output":{"title":"ok"}},
			{"name":"lint","status":"in_progress","html_url":"u2","output":{}}]}`).
		on(statusRoute, 200, `{"statuses":[
			{"context":"ci/a","state":"success","description":"fine","target_url":"s1"},
			{"context":"ci/b","state":"failure","description":"red","target_url":"s2"},
			{"context":"ci/c","state":"error"},
			{"context":"ci/d","state":"pending"}]}`)
	got, err := h.repo().Checks(context.Background(), "abc")
	if err != nil {
		t.Fatal(err)
	}
	want := []seam.Check{
		{Name: "build", State: "passed", Detail: "ok", URL: "u1"},
		{Name: "lint", State: "running", URL: "u2"},
		{Name: "ci/a", State: "passed", Detail: "fine", URL: "s1"},
		{Name: "ci/b", State: "failed", Detail: "red", URL: "s2"},
		{Name: "ci/c", State: "failed"},
		{Name: "ci/d", State: "running"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestChecksFailsWhenEitherListDoes(t *testing.T) {
	t.Parallel()
	h := newHub(t).on(runsRoute, 403, `{"message":"Resource not accessible by integration"}`)
	if got, err := h.repo().Checks(context.Background(), "abc"); err == nil || got != nil {
		t.Fatalf("check runs refused: Checks = %v, %v", got, err)
	}
	h = newHub(t).on(runsRoute, 200, `{"check_runs":[{"name":"build","status":"completed","conclusion":"success"}]}`)
	if got, err := h.repo().Checks(context.Background(), "abc"); err == nil || got != nil {
		t.Fatalf("statuses missing: Checks = %v, %v", got, err)
	}
}

func TestMergeRefusals(t *testing.T) {
	t.Parallel()
	h := newHub(t)
	if err := h.repo().Merge(context.Background(), 9, "abc"); err == nil {
		t.Fatal("merged without reading the repository")
	}
	if h.count("PUT /repos/acme/api/pulls/9/merge") != 0 {
		t.Fatal("a merge was asked for")
	}
	h = newHub(t).on("GET /repos/acme/api", 200, `{}`).on("PUT /repos/acme/api/pulls/9/merge", 409, `{"message":"Head branch was modified"}`)
	mustContain(t, h.repo().Merge(context.Background(), 9, "abc"), "Head branch was modified (409)")
}
