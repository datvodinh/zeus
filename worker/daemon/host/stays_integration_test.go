//go:build integration

package host

import (
	"encoding/json"
	"testing"

	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// The computer a standby runs a project for was removed: the project stays on the standby and waits for nothing;
// a project it runs for another computer still goes back.
func TestAProjectStaysOnItsStandbyWhenItsComputerIsRemoved(t *testing.T) {
	t.Parallel()
	s := records(t)
	for _, p := range [][]string{{"p1", "mac_a"}, {"p2", "mac_c"}} {
		if _, err := s.pool.Exec(t.Context(), `INSERT INTO projects (id, name, coordinator_machine, standby_for) VALUES ($1, $1, 'mac_b', $2)`, p[0], p[1]); err != nil {
			t.Fatal(err)
		}
	}
	body, _ := json.Marshal(tunnel.SideCall{Op: tunnel.SideStandbyStays, Machine: "mac_a"})
	if _, err := s.serve(t.Context(), &pb.HostFrame{Kind: tunnel.KindSideCall, Body: body}); err != nil {
		t.Fatalf("standby.stays: %v", err)
	}
	for p, want := range map[string]string{"p1": "", "p2": "mac_c"} {
		var got string
		if err := s.pool.QueryRow(t.Context(), `SELECT standby_for FROM projects WHERE id = $1`, p).Scan(&got); err != nil || got != want {
			t.Fatalf("%s waits for %q (%v), want %q", p, got, err, want)
		}
	}
}
