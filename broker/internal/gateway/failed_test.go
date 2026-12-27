package gateway

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"example.com/app/broker/pkg/auth"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestARequestThatFailedIsLoggedWithWhy(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	var out bytes.Buffer
	r.app.Logger = slog.New(slog.NewTextHandler(&out, nil))
	a := &session{s: r.app, who: auth.Identity{UserID: "u_ada"}}
	if _, err := a.answer(context.Background(), &pb.Request{Params: &pb.Request_RelayCall{RelayCall: &pb.RelayCall{}}}); err == nil {
		t.Fatal("an empty call was taken")
	}
	for _, want := range []string{"method=relay.call", "code=bad_request", "user=u_ada", "nothing to ask"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("log %q has no %q", out.String(), want)
		}
	}
	out.Reset()
	if _, err := a.answer(context.Background(), &pb.Request{Params: &pb.Request_MachineList{MachineList: &pb.MachineList{}}}); err != nil || out.Len() != 0 {
		t.Errorf("err = %v, log = %q: a request that worked is not logged", err, out.String())
	}
}
