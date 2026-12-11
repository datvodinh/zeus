package gateway

import (
	"net/http"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestCloseAllEndsEveryOpenAppSocket(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	origin := http.Header{"Origin": {"https://app.example.com"}}
	a, b := dial(t, http.HandlerFunc(r.app.Serve), origin), dial(t, http.HandlerFunc(r.app.Serve), origin)
	for _, c := range []*client{a, b} {
		if _, err := c.call(t, &pb.Request{Params: &pb.Request_MachineList{MachineList: &pb.MachineList{}}}); err != nil {
			t.Fatalf("machine.list before CloseAll: %v", err)
		}
	}
	r.app.CloseAll("the workspace was removed")
	for i, c := range []*client{a, b} {
		select {
		case <-c.conn.Closed():
		case <-time.After(wait):
			t.Fatalf("socket %d is still open after CloseAll", i)
		}
	}
	// A socket opened after it is served as before.
	c := dial(t, http.HandlerFunc(r.app.Serve), origin)
	if _, err := c.call(t, &pb.Request{Params: &pb.Request_MachineList{MachineList: &pb.MachineList{}}}); err != nil {
		t.Fatalf("machine.list on a later socket: %v", err)
	}
}
