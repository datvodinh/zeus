//go:build integration

package homes

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// greet is a computer whose project side says hello and waits until the broker routes to it.
func greet(t *testing.T, s *Service, id string, answer func(fr *pb.HostFrame) ([]byte, error)) *far {
	t.Helper()
	f := connect(t, s, id)
	f.answers(answer)
	if _, err := f.call(tunnel.KindHello, hello(t, 12)); err != nil {
		t.Fatalf("hello: %v", err)
	}
	eventually(t, id+" took its first mirror", func() bool { return s.Running(id) })
	return f
}

func addMachine(t *testing.T, pool *pgxpool.Pool, id string) {
	t.Helper()
	_, err := store.New(pool).CreateMachine(t.Context(), store.CreateMachineParams{ID: id, Name: "row of " + id, Role: "worker", Os: "linux", Arch: "arm64", Facts: []byte(`{}`), PublicKey: []byte("key of " + id)})
	if err != nil {
		t.Fatalf("machine %s: %v", id, err)
	}
}

func TestAComputerThatRefusesTheMirrorIsNotRoutedToUntilItTakesOne(t *testing.T) {
	t.Parallel()
	s := newService(t, dbtest.Pool(t))
	f := connect(t, s, "m1")
	f.answers(func(fr *pb.HostFrame) ([]byte, error) {
		if fr.Kind == tunnel.KindMirror {
			return nil, wire.Errf("internal", "cannot store it")
		}
		return nil, nil
	})
	if _, err := f.call(tunnel.KindHello, hello(t, 1)); err != nil {
		t.Fatalf("hello: %v", err)
	}
	eventually(t, "the mirror was offered", func() bool { return len(f.frames(tunnel.KindMirror)) >= 1 })
	s.Sync(t.Context())
	if s.Running("m1") {
		t.Fatal("a computer that took no mirror is routed to")
	}
	f.answers(nil)
	s.Sync(t.Context())
	if !s.Running("m1") {
		t.Fatal("the computer took the mirror and is still not routed to")
	}
}
