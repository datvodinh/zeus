package remote

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

var ctx = context.Background()

func TestEveryPlainQuestionReachesTheControlSideWithItsArguments(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	c := s.client
	c.CoordinatorReport(ctx, &pb.LoginReport{Harness: "codex", Code: "AB-12", Done: true})
	exp := time.UnixMilli(1_800_000_000_123)
	c.RecordLease(ctx, "secret", "db", store.Run{ID: "r_1"}, exp)
	c.MachinesChanged(ctx, "m1", "m2")
	c.PushApproval(&pb.Approval{Id: "ap_1"})
	c.PushQuestion(&pb.Question{Id: "q_1"})
	if err := c.DecideMachine(ctx, who.Identity{UserID: "u1"}, "m2", "approve"); err != nil {
		t.Fatal(err)
	}
	if err := c.SaveRule(ctx, []byte(`{"tool":"bash","allow":true}`)); err != nil {
		t.Fatal(err)
	}
	if err := c.MessageProject(ctx, seam.ProjectMessage{From: "p1", To: "p2", Text: "hello"}); err != nil {
		t.Fatal(err)
	}
	if err := c.MakeRepository(ctx, "o", "new"); err != nil {
		t.Fatal(err)
	}
	if !c.SteppedUp(ctx, who.Identity{UserID: "u1", Name: "Ann", Session: []byte("sess"), Workspace: "never crosses"}) {
		t.Fatal("SteppedUp lost its answer")
	}
	c.Allow(ctx, seam.ConnectionAt{Project: "p1", ProjectName: "Shop", Thread: "th_1", Title: "Fix"}, "stripe")
	c.Release(ctx, seam.ConnectionAt{Project: "p1", Schedule: "sch_1"})
	want := strings.Join([]string{
		"report codex AB-12 true",
		"record secret db r_1 1800000000123",
		"changed [m1 m2]",
		"approval ap_1",
		"question q_1",
		"decide u1 m2 approve",
		`rule {"tool":"bash","allow":true}`,
		"message p1>p2 hello",
		"make o/new",
		"stepped u1 Ann sess",
		"allow p1 Shop th_1  Fix stripe",
		"release  sch_1",
	}, "\n")
	if got := s.got(); got != want {
		t.Fatalf("the control side got:\n%s\nwant:\n%s", got, want)
	}
}

func TestEveryPlainAnswerComesBackAsTheControlSideGaveIt(t *testing.T) {
	t.Parallel()
	c := newSide(t).client
	if !c.Lists(ctx, "codex", "gpt") || c.Lists(ctx, "codex", "other") {
		t.Fatal("Lists")
	}
	if !c.Fits(ctx, "opencode", "openai", "gpt") || c.Fits(ctx, "opencode", "gpt", "openai") {
		t.Fatal("Fits, or its arguments changed places")
	}
	if got := c.ForRun(ctx, store.Thread{ID: "th_1"}, "codex"); got != "model-for-th_1-codex" {
		t.Fatalf("ForRun = %q", got)
	}
	if c.SteppedUp(ctx, who.Identity{UserID: "u2"}) {
		t.Fatal("SteppedUp for someone who did not")
	}
	if web, host, ok := c.App(); web != "https://github.com" || host != "github.com" || !ok {
		t.Fatalf("App = %q, %q, %v", web, host, ok)
	}
	scopes := c.Scopes(ctx)
	if len(scopes) != 1 || scopes[0].Name != "db" || scopes[0].Machines[0] != "m1" {
		t.Fatalf("Scopes = %+v", scopes)
	}
	conns := c.Connections(ctx)
	if len(conns) != 1 || conns[0].Name != "stripe" || conns[0].ExpiresMs != 5 {
		t.Fatalf("Connections = %v", conns)
	}
	if v := c.MachineView(ctx, store.Machine{ID: "m1", Name: "mac"}); v.Id != "m1" || v.Name != "view of mac" {
		t.Fatalf("MachineView = %v", v)
	}
	ms, err := c.Machines(ctx)
	if err != nil || len(ms) != 2 || ms[1].Id != "m2" {
		t.Fatalf("Machines = %v, %v", ms, err)
	}
	ps, err := c.Projects(ctx)
	if err != nil || len(ps) != 1 || ps[0] != (seam.ProjectName{ID: "p1", Name: "One"}) {
		t.Fatalf("Projects = %v, %v", ps, err)
	}
	repos, owners, err := c.Repositories(ctx)
	if err != nil || len(repos) != 1 || repos[0] != (seam.RepoInfo{Name: "o/r", Private: true}) || len(owners) != 1 || owners[0] != "o" {
		t.Fatalf("Repositories = %v, %v, %v", repos, owners, err)
	}
}

func TestErrorsCrossAsTheSameSentinel(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		err   error
		check func(error) bool
	}{
		{"no rows", pgx.ErrNoRows, func(err error) bool { return errors.Is(err, pgx.ErrNoRows) }},
		{"wrapped no rows", errors.Join(errors.New("reading"), pgx.ErrNoRows), func(err error) bool { return errors.Is(err, pgx.ErrNoRows) }},
		{"the branch moved", seam.ErrMoved, func(err error) bool { return errors.Is(err, seam.ErrMoved) }},
		{"a file is no longer its base", seam.ErrStale, func(err error) bool { return errors.Is(err, seam.ErrStale) }},
		{"the other project's computer is away", seam.ErrAway, func(err error) bool { return errors.Is(err, seam.ErrAway) }},
		{"a GitHub refusal", &seam.GitHubError{Status: 422, Message: "Validation Failed"}, func(err error) bool {
			ge, ok := errors.AsType[*seam.GitHubError](err)
			return ok && ge.Status == 422 && ge.Message == "Validation Failed"
		}},
		{"a refusal with a code", wire.Errf("forbidden", "not yours"), func(err error) bool {
			we, ok := errors.AsType[*wire.Error](err)
			return ok && we.Code == "forbidden" && we.Message == "not yours"
		}},
		{"any other error", errors.New("disk full"), func(err error) bool {
			return err != nil && strings.Contains(err.Error(), "disk full") && !errors.Is(err, pgx.ErrNoRows)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := newSide(t)
			s.err = tc.err
			_, err := s.client.Machines(ctx)
			if !tc.check(err) {
				t.Fatalf("Machines = %v", err)
			}
			if err := s.client.On("o/r", "tok").Merge(ctx, 1, "abc"); !tc.check(err) {
				t.Fatalf("Merge = %v", err)
			}
		})
	}
}

func TestMakeRepositorySaysWhenTheNameIsTaken(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	s.err = seam.ErrRepositoryExists
	if err := s.client.MakeRepository(ctx, "o", "taken"); !errors.Is(err, seam.ErrRepositoryExists) {
		t.Fatalf("MakeRepository = %v", err)
	}
	s.err = errors.New("GitHub is down")
	if err := s.client.MakeRepository(ctx, "o", "x"); err == nil || errors.Is(err, seam.ErrRepositoryExists) {
		t.Fatalf("MakeRepository = %v", err)
	}
}

func TestMachineViewFallsBackToTheNameWhenTheControlSideIsAway(t *testing.T) {
	t.Parallel()
	c := &Client{Ask: func(context.Context, []byte) ([]byte, error) { return nil, errors.New("away") }}
	if v := c.MachineView(ctx, store.Machine{ID: "m1", Name: "mac", Role: "agent"}); v.Id != "m1" || v.Name != "mac" {
		t.Fatalf("MachineView = %v", v)
	}
	if ms, err := c.Machines(ctx); err == nil || ms != nil {
		t.Fatalf("Machines = %v, %v", ms, err)
	}
	if c.Lists(ctx, "codex", "gpt") || c.SteppedUp(ctx, who.Identity{UserID: "u1"}) || c.ForRun(ctx, store.Thread{}, "codex") != "" {
		t.Fatal("a question nobody answered was answered yes")
	}
	if _, _, ok := c.App(); ok {
		t.Fatal("the App is set up with nobody to say so")
	}
}

func TestAnAnswerThatDoesNotDecodeIsAnError(t *testing.T) {
	t.Parallel()
	for _, answer := range []string{"", "not json", `{"machines":`, `"text"`, `[1,2]`} {
		c := &Client{Ask: func(context.Context, []byte) ([]byte, error) { return []byte(answer), nil }}
		if ms, err := c.Machines(ctx); err == nil {
			t.Errorf("answer %q decoded to %v", answer, ms)
		}
		if ps, err := c.Projects(ctx); err == nil && answer != `[1,2]` && len(ps) > 0 {
			t.Errorf("answer %q decoded to projects %v", answer, ps)
		}
	}
}

func TestAnswerRefusesQuestionsItCannotRead(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, body, want string
	}{
		{"empty", "", "does not parse"},
		{"not json", "hello", "does not parse"},
		{"truncated", `{"method":"models.lists","args":["codex"`, "does not parse"},
		{"a list", `[]`, "does not parse"},
		{"args that are no list", `{"method":"models.lists","args":"codex"}`, "does not parse"},
		{"no method", `{}`, `does not know ""`},
		{"unknown method", `{"method":"control.drop_database"}`, "does not know"},
		{"unknown repository method", `{"method":"github.repo.delete","args":["o/r","t"]}`, "does not know"},
		{"no arguments", `{"method":"models.lists"}`, "an argument is missing"},
		{"one argument short", `{"method":"models.fits","args":["a","b"]}`, "an argument is missing"},
		{"a number for text", `{"method":"models.lists","args":[5,"gpt"]}`, "cannot unmarshal"},
		{"text for a list", `{"method":"control.machines_changed","args":["m1"]}`, "cannot unmarshal"},
		{"an object for a number", `{"method":"github.repo.pull","args":["o/r","t",{}]}`, "cannot unmarshal"},
		{"a message that is no object", `{"method":"control.push_approval","args":["ap_1"]}`, ""},
		{"a repository question with no number", `{"method":"github.repo.close","args":["o/r","t"]}`, "an argument is missing"},
		{"a merge with no commit", `{"method":"github.repo.merge","args":["o/r","t",3]}`, "an argument is missing"},
		{"a commit with no changes", `{"method":"github.repo.commit","args":["o/r","t","main","msg"]}`, "an argument is missing"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := newSide(t)
			res, err := s.server.Answer(From(ctx, "host1"), []byte(tc.body))
			if err == nil || !strings.Contains(err.Error(), tc.want) || res != nil {
				t.Fatalf("Answer = %q, %v; want an error with %q", res, err, tc.want)
			}
			for _, call := range []string{"merge", "close", "commit", "approval", "changed"} {
				if strings.Contains(s.got(), call) {
					t.Fatalf("a refused question still reached the control side: %s", s.got())
				}
			}
		})
	}
}

func TestAnswerTakesAnOversizedQuestionWithoutFailing(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	body := `{"method":"control.save_rule","args":[{"note":"` + strings.Repeat("x", 4<<20) + `"}]}`
	if _, err := s.server.Answer(ctx, []byte(body)); err != nil {
		t.Fatal(err)
	}
	if len(s.got()) < 4<<20 {
		t.Fatal("the rule did not arrive whole")
	}
}

func TestCertMachineIsOnlyWhatTheBrokerSaidWhenItPassedTheRequestOn(t *testing.T) {
	t.Parallel()
	c := &Client{}
	r := httptest.NewRequest(http.MethodGet, "/v1/files", nil)
	r.Header.Set("X-Machine", "m9")
	if m, code, why := c.CertMachine(r); m != "" || code != http.StatusServiceUnavailable || why == "" {
		t.Fatalf("CertMachine = %q, %d, %q", m, code, why)
	}
	if m, code, why := c.CertMachine(r.WithContext(AsMachine(r.Context(), "m1"))); m != "m1" || code != 0 || why != "" {
		t.Fatalf("CertMachine = %q, %d, %q", m, code, why)
	}
	if m, code, _ := c.CertMachine(r.WithContext(AsMachine(r.Context(), ""))); m != "" || code != http.StatusServiceUnavailable {
		t.Fatalf("an empty machine passed: %q, %d", m, code)
	}
}

func TestHostIsTheComputerAQuestionCameFrom(t *testing.T) {
	t.Parallel()
	if Host(ctx) != "" {
		t.Fatal("a question the control side asks itself has a host")
	}
	if Host(From(ctx, "host1")) != "host1" {
		t.Fatal("From was not read back")
	}
	if Host(For(ctx, "m1")) != "" || Host(AsMachine(ctx, "m1")) != "" {
		t.Fatal("another mark was read as the asking computer")
	}
}
