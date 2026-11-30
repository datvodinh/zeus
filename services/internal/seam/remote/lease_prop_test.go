package remote

import (
	"bytes"
	"context"
	"testing"

	"pgregory.net/rapid"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
)

// signIns answers Lease as the control side would: it writes what it knows into the lease and says whether a
// sign-in is in it.
type signIns struct {
	loginID, away string
	sealed        []byte
	ok            bool
}

func (s signIns) Lease(_ context.Context, _ *computers.Machine, _, _, _ string, l *pb.Lease) bool {
	l.LoginId, l.Away, l.Sealed = s.loginID, s.away, s.sealed
	return s.ok
}

func (signIns) Shared(context.Context, string) (store.SharedLogin, error) {
	return store.SharedLogin{}, nil
}
func (signIns) CoordinatorReport(context.Context, *pb.LoginReport) {}

// Bug: a run of a project on its computer never waited for a shared sign-in that had ended, or whose computer was
// off: it started a sign-in of its own instead. When the control side had no sign-in to give, the lease it had
// filled in (which sign-in to wait for, which computer keeps it) was dropped on the way back to the project's
// computer (found by logins TestCodexSignInOnceRunsEverywhere with the project on its computer).
// Property: whatever the control side writes into a lease and whether or not it gives a sign-in, the project side
// across the seam reads the same lease and the same answer.
func TestALeaseCrossesTheSeamWhetherOrNotItCarriesASignIn(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		want := signIns{
			loginID: rapid.SampledFrom([]string{"", "login:codex", "login:grok-build"}).Draw(t, "login"),
			away:    rapid.SampledFrom([]string{"", "keeper", "The computer that keeps it"}).Draw(t, "away"),
			sealed:  rapid.SliceOfN(rapid.Byte(), 0, 64).Draw(t, "sealed"),
			ok:      rapid.Bool().Draw(t, "ok"),
		}
		online := computers.NewOnline()
		d := computers.NewMachine("m_1", "box", nil)
		online.Add(d)
		srv := &Server{Logins: want, Online: online}
		c := &Client{Ask: srv.Answer}
		got := &pb.Lease{}
		ok := c.Lease(context.Background(), d, "codex", "", "r_1", got)
		if ok != want.ok || got.LoginId != want.loginID || got.Away != want.away || !bytes.Equal(got.Sealed, want.sealed) {
			t.Fatalf("across the seam: ok %v, lease %v; the control side said ok %v, %+v", ok, got, want.ok, want)
		}
	})
}
