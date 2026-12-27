package fleet

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// viewHost answers what Machines.View asks; nothing else is called.
type viewHost struct{ MachinesHost }

func (viewHost) Runs(context.Context, string) (int, pgtype.Timestamptz) {
	return 0, pgtype.Timestamptz{}
}
func (viewHost) HostHarnesses(context.Context) []string          { return nil }
func (viewHost) HostedProjects(context.Context, string) []string { return nil }
func (viewHost) EditorOn() bool                                  { return false }
func (viewHost) RemoteDesktop(string, computers.Facts, bool) *pb.RemoteDesktop {
	return nil
}

func (viewHost) ScreenSnapshots(string, computers.Facts, bool) *pb.ScreenSnapshots { return nil }

// The list a computer sent rides on its Machine while it is online, with the service command this broker's
// address makes; a computer that is offline shows none, and the list kept on its session is not changed.
func TestMachineViewCarriesItsSetupList(t *testing.T) {
	t.Parallel()
	online := computers.NewOnline()
	inst := installs(InstallConfig{PublicURL: "https://app.example.com/"})
	s := NewMachines(nil, nil, nil, online, nil, inst, viewHost{})
	said := []*pb.SetupItem{
		{Key: "service", Title: "It won't come back after a reboot", Text: "Run this once on this machine to start it with your login:"},
		{Key: "autologin", Title: "It waits for a login after a reboot", Text: "Turn on automatic login."},
	}
	for _, c := range []struct{ os, want string }{
		{"macos", "curl -fsSL https://app.example.com/v1/install.sh | sh -s -- --service"},
		{"linux", "curl -fsSL https://app.example.com/v1/install.sh | sh -s -- --service"},
		{"windows", "$env:INSTALL_SERVICE_ONLY=1; irm https://app.example.com/v1/install.ps1 | iex"},
	} {
		m := store.Machine{ID: "m_" + c.os, Os: c.os}
		if v := s.View(context.Background(), m); len(v.Setup) != 0 {
			t.Fatalf("%s offline: %v", c.os, v.Setup)
		}
		d := computers.NewMachine(m.ID, "box", nil)
		d.SetSetup(said)
		online.Add(d)
		v := s.View(context.Background(), m)
		if len(v.Setup) != 2 || v.Setup[0].Command != c.want || v.Setup[1].Command != "" || v.Setup[1].Title != said[1].Title {
			t.Fatalf("%s: %v", c.os, v.Setup)
		}
		if said[0].Command != "" {
			t.Fatal("the view wrote into the list the session keeps")
		}
		d.SetSetup(nil)
		if v := s.View(context.Background(), m); len(v.Setup) != 0 {
			t.Fatalf("%s with nothing left: %v", c.os, v.Setup)
		}
	}
}

// A computer that is too old for the release says so first, with the command that installs it by hand; one that is away
// says nothing.
func TestMachineViewSaysWhyItGetsNoNewAgents(t *testing.T) {
	t.Parallel()
	online := computers.NewOnline()
	s := NewMachines(nil, nil, nil, online, nil, installs(InstallConfig{PublicURL: "https://app.example.com"}), viewHost{})
	m := store.Machine{ID: "m_1", Os: "linux", Facts: []byte(`{"updateTo":"1.5.0"}`)}
	if v := s.View(context.Background(), m); len(v.Setup) != 0 {
		t.Fatalf("offline: %v", v.Setup)
	}
	d := computers.NewMachine(m.ID, "box", nil)
	d.SetSetup([]*pb.SetupItem{{Key: "linger", Title: "It stops when you log out"}})
	online.Add(d)
	v := s.View(context.Background(), m)
	if len(v.Setup) != 2 || v.Setup[0].Key != "update" || v.Setup[0].Title != "It needs version 1.5.0" ||
		v.Setup[0].Command != "curl -fsSL https://app.example.com/v1/install.sh | sh -s -- --service" {
		t.Fatalf("setup %v", v.Setup)
	}
}
