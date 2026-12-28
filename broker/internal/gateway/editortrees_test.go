package gateway

import (
	"context"
	"errors"
	"testing"

	"example.com/app/broker/pkg/auth"
	"example.com/app/project/desktops"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestFromOldDaemonIsOnlyTheAnswerOfADaemonThatDoesNotKnowTheRequest(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"an old daemon", wire.Errf("bad_request", "editor.trees is not about a project"), true},
		{"relayed and wrapped", errors.Join(errors.New("relay"), wire.Errf("bad_request", "editor.trees is not about a project")), true},
		{"with both versions", wire.Errf("bad_request", "editor.trees is not about a project. Mini runs version 1.0.4 and this server is 1.31.0: update the machine and try again"), true},
		{"another bad request", wire.Errf("bad_request", "the request does not parse"), false},
		{"another code", wire.Errf("unavailable", "editor.trees is not about a project"), false},
		{"no error", nil, false},
		{"not a wire error", errors.New("editor.trees is not about a project"), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := fromOldDaemon(c.err); got != c.want {
				t.Errorf("fromOldDaemon(%v) = %v, want %v", c.err, got, c.want)
			}
		})
	}
}

func TestProjectTreesFromAnOldDaemonOpenOneThreadAsBefore(t *testing.T) {
	t.Parallel()
	old := wire.Errf("bad_request", "editor.trees is not about a project")
	refusal := errors.New("the project side refused")
	cases := []struct {
		name    string
		answer  error
		open    *pb.EditorOpen
		want    []*pb.EditorTree
		wantErr error
	}{
		{"a thread", old, &pb.EditorOpen{Machine: "m_1", Project: "p_1", Thread: "t_1"}, []*pb.EditorTree{{Thread: "t_1", Machine: "m_1"}}, nil},
		{"one of threads", old, &pb.EditorOpen{Machine: "m_1", Project: "p_1", Threads: []string{"t_1"}}, []*pb.EditorTree{{Thread: "t_1", Machine: "m_1"}}, nil},
		{"already mapped by the router", errOldDaemon, &pb.EditorOpen{Machine: "m_2", Project: "p_1", Thread: "t_2"}, []*pb.EditorTree{{Thread: "t_2", Machine: "m_2"}}, nil},
		{"several threads need their records", old, &pb.EditorOpen{Machine: "m_1", Project: "p_1", Threads: []string{"t_1", "t_2"}}, nil, errOldDaemon},
		{"thread and threads disagree", old, &pb.EditorOpen{Machine: "m_1", Project: "p_1", Thread: "t_1", Threads: []string{"t_2"}}, nil, errOldDaemon},
		{"another refusal stays", refusal, &pb.EditorOpen{Machine: "m_1", Project: "p_1", Thread: "t_1"}, nil, refusal},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			r.project.request = func(auth.Identity, desktops.Viewer, *pb.Request) (*pb.Response, bool, error) {
				return nil, true, c.answer
			}
			got, err := r.as(ada).projectTrees(context.Background(), c.open)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("err = %v, want %v", err, c.wantErr)
			}
			if len(got) != len(c.want) {
				t.Fatalf("trees = %v, want %v", got, c.want)
			}
			for i := range got {
				if got[i].Thread != c.want[i].Thread || got[i].Machine != c.want[i].Machine {
					t.Errorf("tree %d = %v, want %v", i, got[i], c.want[i])
				}
			}
		})
	}
}
