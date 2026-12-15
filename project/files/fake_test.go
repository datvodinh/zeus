package files

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/project/assets"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

type auditRow struct {
	actor, action string
	detail        any
}

// fakeHost stands in for the rest of the broker and records what files told it.
type fakeHost struct {
	mu      sync.Mutex
	events  []*pb.StreamEvent
	streams []string
	audits  []auditRow

	machine string
	code    int
	why     string
}

func (h *fakeHost) Emit(_ context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.events, h.streams = append(h.events, ev), append(h.streams, stream)
	return ev
}

func (h *fakeHost) Audit(_ context.Context, actor, action string, detail any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.audits = append(h.audits, auditRow{actor, action, detail})
}

func (h *fakeHost) TimeZone(context.Context) *time.Location { return time.UTC }

func (h *fakeHost) CertMachine(*http.Request) (string, int, string) { return h.machine, h.code, h.why }

// changes lists the file.changed events so far as "change path".
func (h *fakeHost) changes() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for _, ev := range h.events {
		if fc := ev.GetFileChanged(); fc != nil {
			out = append(out, fc.Change+" "+fc.File.Path)
		}
	}
	return out
}

// wantCode fails unless err is a wire error with this code.
func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) {
		t.Fatalf("error = %v, want a wire error with code %s", err, code)
	}
	if we.Code != code {
		t.Fatalf("error code = %s (%s), want %s", we.Code, we.Message, code)
	}
}

// fakeGit stands in for the state writer and the integration branch: head is what the branch has, waiting what the
// writer still holds.
type fakeGit struct {
	mu      sync.Mutex
	head    map[string][]byte
	waiting map[string]bool
	reads   int
}

func newFakeGit() *fakeGit { return &fakeGit{head: map[string][]byte{}, waiting: map[string]bool{}} }

func (g *fakeGit) Write(_ context.Context, _, p string, body []byte, _ string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.head[p] = append([]byte(nil), body...)
	return nil
}

func (g *fakeGit) Delete(_ context.Context, _, p, _ string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.head, p)
	return nil
}

func (g *fakeGit) Read(_ context.Context, _, p string) ([]byte, bool, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.reads++
	b, ok := g.head[p]
	return b, ok, nil
}

func (g *fakeGit) Files(_ context.Context, _, prefix string) (map[string]string, map[string]bool, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := map[string]string{}
	for p, b := range g.head {
		if len(p) >= len(prefix) && p[:len(prefix)] == prefix {
			out[p] = gitID(b)[len(gitBlob):]
		}
	}
	return out, g.waiting, nil
}

// file is what the branch has at a project file's path, and whether it has it.
func (g *fakeGit) file(p string) (string, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	b, ok := g.head[GitFolder+p]
	return string(b), ok
}

// fakeAssets stands in for the projects' bucket folders: objects by project and path.
type fakeAssets struct{ objs map[string][]byte }

func newFakeAssets() *fakeAssets { return &fakeAssets{objs: map[string][]byte{}} }

func (a *fakeAssets) Put(_ context.Context, project, p string, r io.Reader, _ int64, _ string) error {
	b, err := io.ReadAll(r)
	a.objs[project+"/"+p] = b
	return err
}

func (a *fakeAssets) Get(_ context.Context, project, p string) (io.ReadCloser, assets.Object, error) {
	b, ok := a.objs[project+"/"+p]
	if !ok {
		return nil, assets.Object{}, assets.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(b)), assets.Object{Path: p, Size: int64(len(b))}, nil
}

func (a *fakeAssets) Delete(_ context.Context, project, p string) error {
	delete(a.objs, project+"/"+p)
	return nil
}

func (a *fakeAssets) List(_ context.Context, project, prefix string) ([]assets.Object, error) {
	var out []assets.Object
	for k, b := range a.objs {
		if p, ok := strings.CutPrefix(k, project+"/"); ok && strings.HasPrefix(p, prefix) {
			out = append(out, assets.Object{Path: p, Size: int64(len(b)), Modified: time.Now()})
		}
	}
	return out, nil
}
