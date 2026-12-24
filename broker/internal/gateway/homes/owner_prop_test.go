//go:build integration

package homes

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/dbtest"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: after a broker restart a working agent was cancelled: its computer's heartbeat came before the computer that
// holds its project said hello, no one owned the run, and the broker took it for one nobody holds (Whose fixed it).
// Property: a run is nobody's exactly when every computer that holds projects, removed ones aside, said it is not its own,
// and until then who asks for it is told to ask again.
func TestARunIsNobodysOnlyWhenEveryHolderSaidSo(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	s := newService(t, pool)
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		if _, err := pool.Exec(t.Context(), `DELETE FROM project_homes`); err != nil {
			rt.Fatalf("clear the projects: %v", err)
		}
		key := fmt.Sprintf("run:r%d", n)
		count := rapid.IntRange(0, 4).Draw(rt, "computers")
		owns := rapid.IntRange(-1, count-1).Draw(rt, "the one whose run it is")
		wantOwner, wantNobodys := "", true
		var here []*far
		for i := range count {
			m := fmt.Sprintf("m%d-%d", n, i)
			state := rapid.SampledFrom([]string{"answers", "fails", "away", "removed"}).Draw(rt, "state")
			holds := rapid.Bool().Draw(rt, "holds a project") || i == owns
			if holds {
				if err := s.SetProjectHome(t.Context(), "p-"+m, m); err != nil {
					rt.Fatalf("project home: %v", err)
				}
			}
			switch state {
			case "answers", "fails":
				f := ready(t, s, m)
				here = append(here, f)
				f.answers(func(fr *pb.HostFrame) ([]byte, error) {
					switch {
					case state == "fails":
						return nil, wire.Errf("unavailable", "its records are closed")
					case fr.Kind == tunnel.KindOwns && string(fr.Body) == key && i == owns:
						return []byte("yes"), nil
					}
					return []byte("no"), nil
				})
			case "removed":
				if _, err := pool.Exec(t.Context(), `INSERT INTO machines (id, name, role, public_key, status)
					VALUES ($1, 'name of ' || $1, 'code', $2, 'revoked')`, m, []byte(m)); err != nil {
					rt.Fatalf("remove a computer: %v", err)
				}
			}
			if state == "answers" && i == owns {
				wantOwner = m
			}
			if holds && state != "answers" && state != "removed" {
				wantNobodys = false
			}
		}
		owner, nobodys := s.Whose(t.Context(), "run", key[len("run:"):])
		if owner != wantOwner || nobodys != (wantNobodys && wantOwner == "") {
			rt.Fatalf("Whose = %q, %v; want %q, %v", owner, nobodys, wantOwner, wantNobodys && wantOwner == "")
		}
		if owner == "" {
			_, err := s.Run(t.Context(), key[len("run:"):])
			_ = wantCode(t, err, map[bool]string{true: "not_found", false: "unavailable"}[nobodys])
		}
		for _, f := range here {
			s.MachineGone(t.Context(), f.d)
		}
	})
}

// Bug: after a broker restart an agent's next command was "no such run": it came before its project's computer said hello.
// Property: from the moment the computer that holds a run is connected, the run is found on it, whenever it says hello
// and takes its first mirror; and not when it goes instead.
func TestARunIsFoundFromTheMomentItsComputerIsConnected(t *testing.T) {
	t.Parallel()
	s := newService(t, dbtest.Pool(t))
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		var all []*far
		owner := rapid.IntRange(0, 2).Draw(rt, "whose run it is")
		goes := rapid.Bool().Draw(rt, "goes instead")
		var hellos sync.WaitGroup
		for i := range 3 {
			f := connect(t, s, fmt.Sprintf("c%d-%d", n, i))
			all = append(all, f)
			f.answers(func(fr *pb.HostFrame) ([]byte, error) {
				if fr.Kind == tunnel.KindOwns && i == owner {
					return []byte("yes"), nil
				}
				return []byte("no"), nil
			})
			if err := s.SetProjectHome(t.Context(), fmt.Sprintf("p%d-%d", n, i), f.d.ID); err != nil {
				rt.Fatalf("project home: %v", err)
			}
			delay := time.Duration(rapid.IntRange(0, 10).Draw(rt, "delay ms")) * time.Millisecond
			hellos.Go(func() {
				time.Sleep(delay)
				if i == owner && goes {
					f.goes()
					return
				}
				if _, err := f.call(tunnel.KindHello, hello(t, 47)); err != nil {
					t.Errorf("hello: %v", err)
				}
				s.tookMirror(s.of(f.d), [32]byte{1})
			})
		}
		want := all[owner].d.ID
		if goes {
			want = ""
		}
		if got := s.Owner(t.Context(), "run", fmt.Sprintf("r%d", n)); got != want {
			rt.Fatalf("the run's computer is %q, want %q", got, want)
		}
		hellos.Wait()
		for _, f := range all {
			f.goes()
		}
	})
}
