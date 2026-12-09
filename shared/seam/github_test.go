package seam

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestLifecycle(t *testing.T) {
	t.Parallel()
	cases := []struct {
		p    Pull
		want string
	}{
		{Pull{State: "open"}, "open"},
		{Pull{State: "open", Draft: true}, "draft"},
		{Pull{State: "closed"}, "closed"},
		{Pull{State: "closed", Draft: true}, "closed"},
		{Pull{State: "closed", Merged: true}, "merged"},
		{Pull{State: "open", Merged: true, Draft: true}, "merged"},
		{Pull{}, "open"},
	}
	for _, tc := range cases {
		if got := tc.p.Lifecycle(); got != tc.want {
			t.Errorf("%+v is %s, want %s", tc.p, got, tc.want)
		}
	}
}

func TestGitHubErrorSaysWhatGitHubSaidAndItsStatus(t *testing.T) {
	t.Parallel()
	var err error = &GitHubError{Status: 422, Message: "Validation Failed"}
	if err.Error() != "GitHub: Validation Failed (422)" {
		t.Fatalf("Error() = %q", err.Error())
	}
	if ge, ok := errors.AsType[*GitHubError](errors.Join(errors.New("ctx"), err)); !ok || ge.Status != 422 {
		t.Fatal("a wrapped GitHubError is not found")
	}
	if errors.Is(ErrMoved, ErrRepositoryExists) {
		t.Fatal("two sentinels are one")
	}
}

func TestGitHubAnswersDecodeFromGitHubsOwnFieldNames(t *testing.T) {
	t.Parallel()
	var p Pull
	err := json.Unmarshal([]byte(`{"number":7,"title":"Fix","html_url":"https://github.com/o/r/pull/7","state":"open","draft":true,
		"merged":false,"additions":3,"deletions":1,"changed_files":2,"head":{"ref":"fix","sha":"abc"},"base":{"ref":"main","sha":"def"},"user":{"login":"x"}}`), &p)
	if err != nil {
		t.Fatal(err)
	}
	if p.Number != 7 || p.URL != "https://github.com/o/r/pull/7" || p.ChangedFiles != 2 || p.Head.Ref != "fix" || p.Base.SHA != "def" || p.Lifecycle() != "draft" {
		t.Fatalf("Pull = %+v", p)
	}
	var f File
	if err := json.Unmarshal([]byte(`{"filename":"b.go","previous_filename":"a.go","status":"renamed","additions":1,"deletions":2,"changes":3}`), &f); err != nil {
		t.Fatal(err)
	}
	if f.Path != "b.go" || f.OldPath != "a.go" || f.Status != "renamed" || f.Changes != 3 || f.Patch != "" {
		t.Fatalf("File = %+v", f)
	}
	var o Opened
	if err := json.Unmarshal([]byte(`{"number":9,"html_url":"u"}`), &o); err != nil || o.Number != 9 || o.URL != "u" {
		t.Fatalf("Opened = %+v, %v", o, err)
	}
}
