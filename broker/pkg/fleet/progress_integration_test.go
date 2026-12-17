//go:build integration

package fleet

import (
	"slices"
	"testing"
	"time"

	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// newCode makes a setup code and returns it with its id.
func (r *rig) newCode(t *testing.T) (code, id string) {
	t.Helper()
	sc, err := r.machines.SetupCode(ctx, &pb.SetupCodeCreate{})
	if err != nil {
		t.Fatal(err)
	}
	if sc.Id == "" || sc.State != stateWaiting {
		t.Fatalf("a new code is %+v", sc)
	}
	return sc.Code, sc.Id
}

// codeIs waits for the setup code to reach a state, and checks the apps were told it with the code left out.
func (r *rig) codeIs(t *testing.T, id, state, failure string) *pb.SetupCode {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if v := r.host.lastCode(id); v != nil && v.State == state && v.Failure == failure {
			if v.Code != "" || v.Command != "" || v.WindowsCommand != "" {
				t.Fatalf("the stream carried the code: %+v", v)
			}
			return v
		}
		if time.Now().After(deadline) {
			sc, _ := r.q.GetSetupCode(ctx, pgval.PText(id))
			t.Fatalf("code %s is %s/%s, want %s/%s (last told %+v)", id, sc.State, sc.Failure, state, failure, r.host.lastCode(id))
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func (h *host) lastCode(id string) *pb.SetupCode {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, e := range slices.Backward(h.events) {
		if c := e.GetSetupCode().GetCode(); c != nil && c.Id == id {
			return c
		}
	}
	return nil
}

func TestPairingFailuresEndOnTheSetupCode(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	t.Run("a bad signature", func(t *testing.T) {
		code, id := r.newCode(t)
		j := r.dial(t, nil)
		if err := j.join(code); err != nil {
			t.Fatal(err)
		}
		wait(t, j.nonces, "the challenge")
		if _, err := j.prove("AAAA"); !refused(err, "unauthorized") {
			t.Fatalf("got %v", err)
		}
		v := r.codeIs(t, id, stateFailed, failSignature)
		if m := r.get(t, v.Machine); m.Status != machineExpired {
			t.Fatalf("the computer is %s while its socket is still open", m.Status)
		}
		if !r.host.has("clear pairing " + v.Machine + " expired") {
			t.Fatalf("the Inbox card was not resolved: %v", r.host.said())
		}
		if err := r.machines.Decide(ctx, "u_me", v.Machine, "approve"); !refused(err, "conflict") {
			t.Fatalf("approving a computer that could not prove its key: %v", err)
		}
	})
	t.Run("a denial", func(t *testing.T) {
		code, id := r.newCode(t)
		j := r.dial(t, nil)
		if err := j.join(code); err != nil {
			t.Fatal(err)
		}
		done := j.proveLater()
		asked := wait(t, r.host.asked, "the approval request")
		if err := r.machines.Decide(ctx, "u_me", asked.ID, "revoke"); err != nil {
			t.Fatal(err)
		}
		if p := wait(t, done, "the pairing result"); !refused(p.err, "forbidden") {
			t.Fatalf("got %v", p.err)
		}
		r.codeIs(t, id, stateFailed, failDenied)
	})
	t.Run("a code that ran out", func(t *testing.T) {
		code, id := r.newCode(t)
		if _, err := r.pool.Exec(ctx, `UPDATE setup_codes SET expires_at = now() - interval '1 second' WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
		r.pairing.ExpireCodes(ctx)
		r.codeIs(t, id, stateFailed, failCodeExpired)
		if err := r.dial(t, nil).join(code); !refused(err, "unauthorized") {
			t.Fatalf("got %v", err)
		}
		r.codeIs(t, id, stateFailed, failCodeExpired)
	})
	t.Run("a code tried again after its pairing failed", func(t *testing.T) {
		code, id := r.newCode(t)
		j := r.dial(t, nil)
		if err := j.join(code); err != nil {
			t.Fatal(err)
		}
		j.conn.Close("stopped")
		r.codeIs(t, id, stateFailed, failStopped)
		if err := r.dial(t, nil).join(code); !refused(err, "unauthorized") {
			t.Fatalf("got %v", err)
		}
		r.codeIs(t, id, stateFailed, failCodeUsed)
	})
	t.Run("a code tried again while its pairing goes on changes nothing", func(t *testing.T) {
		code, id := r.newCode(t)
		if err := r.dial(t, nil).join(code); err != nil {
			t.Fatal(err)
		}
		r.codeIs(t, id, stateJoining, "")
		if err := r.dial(t, nil).join(code); !refused(err, "unauthorized") {
			t.Fatalf("got %v", err)
		}
		r.codeIs(t, id, stateJoining, "")
	})
}
