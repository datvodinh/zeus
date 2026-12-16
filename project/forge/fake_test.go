package forge

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

type auditRow struct {
	actor, action string
	detail        any
}

type emitted struct {
	stream string
	ev     *pb.StreamEvent
}

// fakeHost stands in for the rest of the broker and records what forge told it.
type fakeHost struct {
	mu     sync.Mutex
	events []emitted
	audits []auditRow
	asked  []*pb.ApprovalAsk

	run      store.Run
	runErr   error
	repos    map[string]string
	decision *pb.ApprovalDecision
	askErr   error
	names    map[string]string
}

func (h *fakeHost) Emit(_ context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.events = append(h.events, emitted{stream, ev})
	return ev
}

func (h *fakeHost) Audit(_ context.Context, actor, action string, detail any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.audits = append(h.audits, auditRow{actor, action, detail})
}

func (h *fakeHost) OwnRun(context.Context, *computers.Machine, string) (store.Run, error) {
	return h.run, h.runErr
}

func (h *fakeHost) Repo(t store.Thread) string { return h.repos[t.ID] }

func (h *fakeHost) Ask(_ context.Context, _ *computers.Machine, a *pb.ApprovalAsk) (*pb.ApprovalDecision, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.asked = append(h.asked, a)
	return h.decision, h.askErr
}

func (h *fakeHost) MachineName(_ context.Context, id string) string { return h.names[id] }

// actions lists the audited actions in order.
func (h *fakeHost) actions() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for _, a := range h.audits {
		out = append(out, a.action)
	}
	return out
}

// changed lists the streams that were told about a pull request, in order.
func (h *fakeHost) changed() []emitted {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []emitted
	for _, e := range h.events {
		if e.ev.GetPullRequestChanged() != nil {
			out = append(out, e)
		}
	}
	return out
}

// fakeGitHub is GitHub as the forge reaches it: an App (or none) and repositories by name.
type fakeGitHub struct {
	mu        sync.Mutex
	app       bool
	web, host string
	tokenErr  error
	checksErr error
	repos     map[string]*fakeRepo
	tokens    [][]string
	reads     [][]string
	checksAsk int
	list      []seam.RepoInfo
	owners    []string
	listErr   error
	made      []string
	makeErr   error
	permits   []string
	permitErr error
}

func newGitHub(app bool) *fakeGitHub {
	return &fakeGitHub{app: app, web: "https://github.com", host: "github.com", repos: map[string]*fakeRepo{}}
}

func (g *fakeGitHub) App() (string, string, bool) {
	if !g.app {
		return "", "", false
	}
	return g.web, g.host, true
}

func (g *fakeGitHub) PushPermit(_ context.Context, machine, repo string, refs []string) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.permits = append(g.permits, machine+" "+repo+" "+strings.Join(refs, ","))
	if g.permitErr != nil {
		return "", g.permitErr
	}
	return "permit-" + repo, nil
}

func (g *fakeGitHub) AppToken(_ context.Context, repos []string) (string, time.Time, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.tokens = append(g.tokens, repos)
	if g.tokenErr != nil {
		return "", time.Time{}, g.tokenErr
	}
	return "app-token", time.UnixMilli(1_900_000_000_000), nil
}

func (g *fakeGitHub) ReadToken(_ context.Context, repos []string) (string, time.Time, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.reads = append(g.reads, repos)
	if g.tokenErr != nil {
		return "", time.Time{}, g.tokenErr
	}
	return "read-token", time.UnixMilli(1_900_000_000_000), nil
}

func (g *fakeGitHub) ChecksToken(context.Context, []string) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.checksAsk++
	return "checks-token", g.checksErr
}

func (g *fakeGitHub) On(repo, token string) seam.Repo {
	g.mu.Lock()
	defer g.mu.Unlock()
	r := g.repos[repo]
	if r == nil {
		r = &fakeRepo{pulls: map[int]*seam.Pull{}}
		g.repos[repo] = r
	}
	r.mu.Lock()
	r.usedTokens = append(r.usedTokens, token)
	r.mu.Unlock()
	return r
}

func (g *fakeGitHub) Repositories(context.Context) ([]seam.RepoInfo, []string, error) {
	return g.list, g.owners, g.listErr
}

func (g *fakeGitHub) MakeRepository(_ context.Context, owner, name string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.made = append(g.made, owner+"/"+name)
	return g.makeErr
}

// repo is the fake repository by name, made on first use.
func (g *fakeGitHub) repo(name string) *fakeRepo {
	g.mu.Lock()
	defer g.mu.Unlock()
	r := g.repos[name]
	if r == nil {
		r = &fakeRepo{pulls: map[int]*seam.Pull{}}
		g.repos[name] = r
	}
	return r
}

// fakeRepo is one repository on the fake GitHub.
type fakeRepo struct {
	mu         sync.Mutex
	usedTokens []string

	pulls    map[int]*seam.Pull
	pullErr  error
	pullAsks int
	files    map[int][]seam.File
	// bodies are files on branches, "branch:path" to body (ReadFile).
	bodies    map[string]string
	filesErr  error
	pages     []int
	checks    []seam.Check
	checksErr error
	mergeErr  error
	merged    []string
	canPush   bool
	pushErr   error
	base      string
	baseErr   error
	branches  []string
	branchErr error
	ahead     int
	aheadErr  error
	openPull  int
	opened    []seam.NewPull
	openErr   error
	openAs    seam.Opened
}

func (r *fakeRepo) Open(_ context.Context, p seam.NewPull) (seam.Opened, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.openErr != nil {
		return seam.Opened{}, r.openErr
	}
	r.opened = append(r.opened, p)
	return r.openAs, nil
}

func (r *fakeRepo) Pull(_ context.Context, n int) (*seam.Pull, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pullAsks++
	if r.pullErr != nil {
		return nil, r.pullErr
	}
	p := r.pulls[n]
	if p == nil {
		return nil, &seam.GitHubError{Status: 404, Message: "Not Found"}
	}
	c := *p
	return &c, nil
}

func (r *fakeRepo) Files(_ context.Context, n, page int) ([]seam.File, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pages = append(r.pages, page)
	return r.files[n], r.filesErr
}

func (r *fakeRepo) Checks(context.Context, string) ([]seam.Check, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]seam.Check(nil), r.checks...), r.checksErr
}

func (r *fakeRepo) Merge(_ context.Context, n int, sha string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.mergeErr != nil {
		return r.mergeErr
	}
	r.merged = append(r.merged, sha)
	if p := r.pulls[n]; p != nil {
		p.Merged, p.State = true, "closed"
	}
	return nil
}

func (r *fakeRepo) CanPush(context.Context) (bool, error) { return r.canPush, r.pushErr }

func (r *fakeRepo) DefaultBranch(context.Context) (string, error) { return r.base, r.baseErr }

func (r *fakeRepo) Branch(_ context.Context, branch string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.branchErr != nil {
		return r.branchErr
	}
	r.branches = append(r.branches, branch)
	return nil
}

func (r *fakeRepo) Ahead(context.Context, string, string) (int, error) { return r.ahead, r.aheadErr }

func (r *fakeRepo) OpenPull(context.Context, string, string) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.openPull, nil
}

func (r *fakeRepo) ReadFile(_ context.Context, branch, path string) ([]byte, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.bodies[branch+":"+path]
	return []byte(b), ok, nil
}

func (r *fakeRepo) Commit(context.Context, string, string, []seam.FileChange) (string, error) {
	return "", nil
}

func (r *fakeRepo) ListFiles(context.Context, string, string) (map[string]string, error) {
	return map[string]string{}, nil
}

func (r *fakeRepo) Blob(context.Context, string) ([]byte, error) {
	return nil, &seam.GitHubError{Status: 404, Message: "Not Found"}
}

func (r *fakeRepo) BranchFrom(context.Context, string, string) error { return nil }

func (r *fakeRepo) Close(context.Context, int) error { return nil }

// fakeLeases is the workspace's stored secrets: one GitHub token, or none.
type fakeLeases struct {
	token string
	err   error
}

func (l fakeLeases) Named(context.Context, string, string) (string, error) {
	return l.token, l.err
}

// fakeLink records the events pushed to a connected computer.
type fakeLink struct {
	mu     sync.Mutex
	events []*pb.Event
	err    error
	onPush func(*pb.Event)
}

func (l *fakeLink) Push(_ context.Context, ev *pb.Event) error {
	l.mu.Lock()
	l.events = append(l.events, ev)
	f := l.onPush
	l.mu.Unlock()
	if f != nil {
		f(ev)
	}
	return l.err
}

func (l *fakeLink) Close(string) {}

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// bare is a Service without a store: what it answers is decided before the first query.
func bare(gh *fakeGitHub, l seam.Leases) (*Service, *fakeHost) {
	h := &fakeHost{repos: map[string]string{}, names: map[string]string{}}
	return New(nil, gh, l, nil, computers.NewOnline(), nil, quiet(), h), h
}

// wantCode fails unless err is a wire error with this code.
func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	_ = wireErr(t, err, code)
}

// wireErr is err as the wire error with this code it must be.
func wireErr(t *testing.T, err error, code string) *wire.Error {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) {
		t.Fatalf("error = %v, want a wire error with code %s", err, code)
	}
	if we.Code != code {
		t.Fatalf("error code = %s (%s), want %s", we.Code, we.Message, code)
	}
	return we
}
