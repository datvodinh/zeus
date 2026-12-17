package sessions

import (
	"context"
	"testing"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestInboundOfIsTheThreadsSettingThenTheWorkspacesThenAccept(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, workspace string
		t               store.Thread
		want            string
	}{
		{"its own setting wins", "refuse", store.Thread{Inbound: "ask"}, "ask"},
		{"the workspace's setting", "refuse", store.Thread{}, "refuse"},
		{"no setting anywhere", "", store.Thread{}, "accept"},
	}
	for _, c := range cases {
		s := newTestService(&fakeHost{settings: &pb.Settings{Inbound: c.workspace}})
		if got := s.inboundOf(context.Background(), c.t); got != c.want {
			t.Errorf("%s: inboundOf = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestSetInboundRefusesAValueThatIsNotASetting(t *testing.T) {
	t.Parallel()
	for _, v := range []string{"allow", "ACCEPT", "ask ", "deny", "0"} {
		t.Run(v, func(t *testing.T) {
			t.Parallel()
			host := &fakeHost{}
			err := newTestService(host).SetInbound(context.Background(), "th_1", v, "you")
			if err == nil {
				t.Fatalf("SetInbound(%q) succeeded", v)
			}
			if code := codeOf(t, err); code != "bad_request" {
				t.Fatalf("code = %q, want bad_request", code)
			}
			if host.audits != 0 || host.emits != 0 {
				t.Fatal("a refused setting was audited or emitted")
			}
		})
	}
}
