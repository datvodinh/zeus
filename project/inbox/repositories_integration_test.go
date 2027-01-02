//go:build integration

package inbox

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func (k *stack) readable(t *testing.T) []string {
	t.Helper()
	pr, err := k.q.GetProject(context.Background(), "p1")
	if err != nil {
		t.Fatal(err)
	}
	return pr.Readable
}

// requests asks to read repos, and answers what was asked, why others were not, and the question's id.
func (k *stack) requests(t *testing.T, repos ...string) (asked []string, skipped map[string]string, id string) {
	t.Helper()
	out, err := k.s.RequestRepositories(context.Background(), "p1", repos, "")
	if err != nil {
		t.Fatal(err)
	}
	id, _ = out["question"].(string)
	return out["asked"].([]string), out["skipped"].(map[string]string), id
}

func (k *stack) says(t *testing.T, id string, a *pb.QuestionAnswerItem) {
	t.Helper()
	if err := k.s.AnswerQuestion(context.Background(), ada, &pb.QuestionAnswer{Id: id, From: "inbox", Answers: []*pb.QuestionAnswerItem{a}}); err != nil {
		t.Fatal(err)
	}
}

// heard is the text of the coordinator's last wake.
func (k *stack) heard(t *testing.T) string {
	t.Helper()
	w := k.h.called("wake")
	if len(w) == 0 || w[len(w)-1].b != "decision.answered" {
		t.Fatalf("wakes = %+v", w)
	}
	var env map[string]string
	if err := json.Unmarshal([]byte(w[len(w)-1].c), &env); err != nil {
		t.Fatal(err)
	}
	return env["text"]
}

func TestOneAllowLetsTheProjectReadAllItAskedFor(t *testing.T) {
	t.Parallel()
	k := newStack(t, Config{})
	ctx := context.Background()
	if _, err := k.q.SetProjectReadable(ctx, store.SetProjectReadableParams{ID: "p1", Added: []string{"acme/had"}, Removed: []string{}}); err != nil {
		t.Fatal(err)
	}
	k.h.unread = map[string]error{"acme/far": wire.Errf("repository_unreachable", "give it access on GitHub")}
	asked, skipped, id := k.requests(t, "Acme/Lib.git", "acme/lib", "acme/docs", "acme/had", "acme/far")
	if !slices.Equal(asked, []string{"acme/lib", "acme/docs"}) || skipped["acme/had"] != "already allowed" || skipped["acme/far"] != "give it access on GitHub" {
		t.Fatalf("asked %v, skipped %v", asked, skipped)
	}
	_, q := k.question(t, id)
	if q.From != "coordinator" || q.Action != RepositoryAction || q.Detail != "acme/lib\nacme/docs" || q.Items[0].Prompt != "Let this project read 2 repositories?" {
		t.Errorf("the question = %+v", q)
	}
	if got := k.readable(t); !slices.Equal(got, []string{"acme/had"}) {
		t.Errorf("before an answer the project reads %v", got)
	}
	if again, why, _ := k.requests(t, "acme/lib"); len(again) != 0 || !strings.HasPrefix(why["acme/lib"], "already asked") {
		t.Errorf("asked twice: %v, %v", again, why)
	}

	k.says(t, id, answer("", RepositoryYes))
	if got := k.readable(t); !slices.Equal(got, []string{"acme/had", "acme/lib", "acme/docs"}) {
		t.Errorf("after Allow the project reads %v", got)
	}
	if said := k.heard(t); !strings.Contains(said, "acme/lib, acme/docs: allowed") {
		t.Errorf("the coordinator heard %q", said)
	}
	if len(k.h.called("project_changed")) != 1 {
		t.Error("the apps were not shown the project again")
	}
}

func TestANoAddsNothingAndIsNotAskedAgainUntilYouWrite(t *testing.T) {
	t.Parallel()
	for name, no := range map[string]*pb.QuestionAnswer{
		"don't allow": {Answers: []*pb.QuestionAnswerItem{answer("", RepositoryNo)}},
		"deleted":     {Dismiss: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k := newStack(t, Config{})
			ctx := context.Background()
			_, _, no.Id = k.requests(t, "acme/lib")
			if err := k.s.AnswerQuestion(ctx, ada, no); err != nil {
				t.Fatal(err)
			}
			if got := k.readable(t); len(got) != 0 {
				t.Errorf("after a no the project reads %v", got)
			}
			if said := k.heard(t); !strings.Contains(said, "Do not ask for them again") {
				t.Errorf("the coordinator heard %q", said)
			}
			if asked, why, _ := k.requests(t, "acme/lib"); len(asked) != 0 || !strings.HasPrefix(why["acme/lib"], "the person said no") {
				t.Errorf("asked again: %v, %v", asked, why)
			}
			if _, err := k.pool.Exec(ctx, `INSERT INTO wakes (id, project_id, kind, envelope) VALUES ('w1', 'p1', 'chat.message', '{}')`); err != nil {
				t.Fatal(err)
			}
			if asked, _, _ := k.requests(t, "acme/lib"); len(asked) != 1 {
				t.Error("not asked again after the person wrote")
			}
		})
	}
}

// "Only the docs" beside an Allow is no yes to the rest: words never add a repository.
func TestWordsAddNothingAndReachTheCoordinator(t *testing.T) {
	t.Parallel()
	for name, a := range map[string]*pb.QuestionAnswerItem{
		"words alone": answer("only the docs"), "words beside Allow": answer("only the docs", RepositoryYes),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k := newStack(t, Config{})
			_, _, id := k.requests(t, "acme/lib", "acme/docs")
			k.says(t, id, a)
			if got := k.readable(t); len(got) != 0 {
				t.Errorf("words let the project read %v", got)
			}
			if said := k.heard(t); !strings.Contains(said, "nothing is added yet. The person wrote: only the docs") {
				t.Errorf("the coordinator heard %q", said)
			}
			if asked, _, _ := k.requests(t, "acme/docs"); !slices.Equal(asked, []string{"acme/docs"}) {
				t.Errorf("asking for what the person named: %v", asked)
			}
		})
	}
}

func TestAddingThemInSettingsFoldsTheAsk(t *testing.T) {
	t.Parallel()
	k := newStack(t, Config{})
	ctx := context.Background()
	_, _, id := k.requests(t, "acme/lib", "acme/docs")
	k.s.RepositoriesAllowed(ctx, ada, "p1", []string{"acme/lib"})
	if row, _ := k.question(t, id); row.State != "open" {
		t.Fatalf("one of two was added, and the ask is %s", row.State)
	}
	k.s.RepositoriesAllowed(ctx, ada, "p1", []string{"acme/docs", "acme/lib"})
	if row, q := k.question(t, id); row.State != "answered" || q.AnsweredFrom != "settings" {
		t.Errorf("all were added, and the ask is %s from %q", row.State, q.AnsweredFrom)
	}
	if said := k.heard(t); !strings.Contains(said, "allowed, in the project's settings") {
		t.Errorf("the coordinator heard %q", said)
	}
}

func TestARequestThatNamesNoRepositoryAsksNothing(t *testing.T) {
	t.Parallel()
	k := newStack(t, Config{})
	ctx := context.Background()
	for name, repos := range map[string][]string{"none": nil, "too many": make([]string, maxRepositories+1), "no owner": {"acme/lib", "docs"}} {
		_, err := k.s.RequestRepositories(ctx, "p1", repos, "")
		if err == nil {
			t.Errorf("%s: asked", name)
			continue
		}
		wantCode(t, err, "bad_request")
	}
	k.h.unread = map[string]error{"acme/lib": wire.Errf("no_github_app", "set one up first")}
	_, err := k.s.RequestRepositories(ctx, "p1", []string{"acme/lib"}, "")
	wantCode(t, err, "no_github_app")
	if open, _ := k.s.OpenQuestions(ctx); len(open) != 0 {
		t.Errorf("%d questions are open", len(open))
	}
}
