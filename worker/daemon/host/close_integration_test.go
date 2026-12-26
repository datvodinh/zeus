//go:build integration

package host

import (
	"encoding/json"
	"testing"
	"time"

	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// A project that is copied or moved holds a connection from one frame to the next, and closing waits for every one.
func TestClosingGivesUpAProjectOnItsWay(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{tunnel.KindCopyOutBegin, tunnel.KindMoveOutBegin, tunnel.KindMoveBegin} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			s := records(t)
			if _, err := s.pool.Exec(t.Context(), `INSERT INTO projects (id, name, coordinator_machine) VALUES ('p1', 'p1', 'mac_a')`); err != nil {
				t.Fatal(err)
			}
			body := []byte("p1")
			if kind == tunnel.KindMoveBegin {
				body, _ = json.Marshal(tunnel.MoveBegin{Project: "p2", Schema: s.schema})
			}
			if _, err := s.serve(t.Context(), &pb.HostFrame{Kind: kind, Body: body}); err != nil {
				t.Fatal(err)
			}
			closed := make(chan struct{})
			go func() { defer close(closed); s.Close() }()
			select {
			case <-closed:
			case <-time.After(10 * time.Second):
				t.Fatal("it does not close")
			}
		})
	}
}
