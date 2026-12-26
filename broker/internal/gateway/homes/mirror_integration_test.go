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

// A project side knows since when a computer is away. That one that is connected spoke again is no news.
func TestTheMirrorSaysSinceWhenAComputerIsAway(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	s := newService(t, pool)
	addMachine(t, pool, "here")
	addMachine(t, pool, "away")
	connect(t, s, "here")
	mirror := func() string {
		t.Helper()
		if _, err := pool.Exec(t.Context(), `UPDATE machines SET last_seen = clock_timestamp() WHERE id = 'here' OR last_seen IS NULL`); err != nil {
			t.Fatal(err)
		}
		snap, err := s.snapshot(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range snap.Fields["machines"].GetListValue().Values {
			row := m.GetStructValue().Fields
			if id := row["id"].GetStringValue(); (row["last_seen"].GetStringValue() != "") != (id == "away") {
				t.Errorf("%s has the time %v", id, row["last_seen"])
			}
		}
		return snap.String()
	}
	if first := mirror(); mirror() != first {
		t.Error("a computer that spoke again changed the mirror")
	}
}
