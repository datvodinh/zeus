package server

import (
	"errors"
	"testing"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// A refusal comes before anything is stored: the server here has no database, so a save that went on would panic.
func TestSaveSettingsRefusesANonHost(t *testing.T) {
	t.Parallel()
	for _, entry := range []string{"ftp://files.acme.com", "files.acme.com/path", "a b.com", "*", "user@host.com"} {
		st := &pb.Settings{
			CoordinatorHosts: []*pb.CoordinatorHost{{Harness: "claude-code"}},
			Network:          &pb.NetworkSettings{Blocked: []string{"ads.example.com", " " + entry + " "}},
		}
		err := (&Server{}).saveSettings(t.Context(), st)
		var we *wire.Error
		if !errors.As(err, &we) || we.Code != "bad_request" || we.Reason != "host" || we.Message != entry+" is not a host" {
			t.Errorf("saveSettings with %q = %v, want bad_request reason host %q", entry, err, entry+" is not a host")
		}
	}
}
