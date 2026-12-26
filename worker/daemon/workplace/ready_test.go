package workplace

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link/linktest"
)

// justOnce tries what is not to fail once.
func justOnce(_ context.Context, do func() error) error { return do() }

// What a start needs from the broker is asked for before any of it is answered: the repository, what the connections give,
// the project's files, and what the project remembers.
func TestAStartAsksForEverythingAtTheSameTime(t *testing.T) {
	t.Parallel()
	origin, s, wait := remoteAt(gitRepo(t)).Answer, newStore(), together(t, 4)
	s.put("notes/plan.md", "the plan", 1, false)
	var briefs, lists atomic.Int32
	b := watched(s, func(rel string) {
		if rel == "" && lists.Add(1) == 1 {
			wait()
		}
	})
	b.Answer = func(req *pb.Request) (*pb.Response, error) {
		switch {
		case req.GetAgentTool().GetTool() == "memory_brief":
			if briefs.Add(1) == 1 {
				wait()
			}
			return &pb.Response{Ok: true, Result: &pb.Response_AgentToolResult{AgentToolResult: &pb.AgentToolResult{ResultJson: "The tests are slow."}}}, nil
		case req.GetLeaseGet() != nil:
			wait()
			return &pb.Response{Ok: true, Result: &pb.Response_Lease{Lease: &pb.Lease{Env: map[string]string{"API_KEY": "a-value-to-hide"}}}}, nil
		}
		wait()
		return origin(req)
	}
	a := assigned("r1", "codex")
	a.Thread.Project, a.Thread.Needs = "prj_1", &pb.Needs{Repo: "acme/web"}
	p := newPlaces(t, b, Config{}).Open(a, Stream{})
	if err := p.Ready(t.Context(), justOnce); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(p.files.dir, "notes", "plan.md")); got != "the plan" {
		t.Errorf("the project's file is %q", got)
	}
	if got := read(t, filepath.Join(p.Cwd(), "README.md")); got != "# repo\n" {
		t.Errorf("the repository's file is %q", got)
	}
	if strings.Contains(p.Hidden("it is a-value-to-hide"), "a-value") {
		t.Error("the agent's connections give nothing")
	}
	// What was remembered is for the program that starts now. A later one has what is so by then.
	for n := range int32(2) {
		if !strings.Contains(p.brief(t.Context(), ""), "The tests are slow.") || briefs.Load() != n+1 {
			t.Errorf("program %d: the project's memory was asked for %d times, and is not in its brief", n+1, briefs.Load())
		}
	}
}

// Whatever a start does beside the rest is over when it ends, and it says why there is nothing to work in.
func TestAStartThatCannotBeLeavesNothingBehind(t *testing.T) {
	t.Parallel()
	for name, answer := range map[string]func(req *pb.Request) error{
		"no folder": func(req *pb.Request) error {
			if req.GetGitCredentialGet() != nil {
				return http.ErrNoLocation
			}
			return nil
		},
		"no lease": func(req *pb.Request) error {
			if req.GetLeaseGet() != nil {
				return http.ErrNoLocation
			}
			return nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var asks atomic.Int32
			gone := make(chan struct{})
			b := &linktest.Broker{HTTP: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if asks.Add(1); r.URL.Query().Get("path") == "" {
					_ = json.NewEncoder(w).Encode(map[string]any{"files": []remoteFile{{Path: "a.md", Sha256: sha("a"), Size: 1, Version: 1}}})
					return
				}
				select { // it takes its time
				case <-r.Context().Done():
				case <-gone:
				}
			})}
			t.Cleanup(func() { close(gone) })
			b.Answer = func(req *pb.Request) (*pb.Response, error) { return nil, answer(req) }
			a := assigned("r1", "codex")
			a.Thread.Project, a.Thread.Needs = "prj_1", &pb.Needs{Repo: "acme/web"}
			p := newPlaces(t, b, Config{}).Open(a, Stream{})
			if err := p.Ready(t.Context(), justOnce); err == nil || !strings.Contains(err.Error(), http.ErrNoLocation.Error()) {
				t.Fatalf("it says %v", err)
			}
			if left := contents(t, p.files.dir); len(left) > 0 {
				t.Fatalf("parts are left: %v", left)
			}
		})
	}
}
