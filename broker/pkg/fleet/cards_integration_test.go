//go:build integration

package fleet

import (
	"context"
	"errors"
	"sync"
	"testing"

	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// cardsHost is what the cards need, recording what they did.
type cardsHost struct {
	*host
	steppedUp bool
	mu        sync.Mutex
	pushed    []string
	decided   []string
}

func (h *cardsHost) PushApproval(ap *pb.Approval) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.pushed = append(h.pushed, ap.Id)
}

func (h *cardsHost) SteppedUp(context.Context, who.Identity) bool { return h.steppedUp }

func (h *cardsHost) DecideMachine(_ context.Context, _ who.Identity, id, decision string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.decided = append(h.decided, id+" "+decision)
	return nil
}

func resolved(h *host) map[string]string {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := map[string]string{}
	for _, ev := range h.events {
		if r := ev.GetApprovalResolved(); r != nil {
			out[r.Approval.Id] = r.Approval.Status
		}
	}
	return out
}

// D6: a pair card is the broker's own, kept apart from any project's approvals. It is asked for, listed, decided in
// the Inbox (approving needs the passkey), cleared when the computer is decided on Machines, and expires.
func TestAPairCardIsTheBrokers(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	h := &cardsHost{host: r.host}
	cards := NewCards(r.pool, h, quiet())
	for _, id := range []string{"m_one", "m_two", "m_three"} {
		r.add(t, id, "code", "pending", "")
	}
	for _, id := range []string{"m_one", "m_two", "m_three"} {
		cards.Request(ctx, r.get(t, id))
	}
	pending, err := cards.Pending(ctx)
	if err != nil || len(pending) != 3 {
		t.Fatalf("Pending = %d cards, %v", len(pending), err)
	}
	byMachine := map[string]*pb.Approval{}
	for _, ap := range pending {
		if ap.Action != "pair" || ap.Status != "pending" || ap.Fingerprint == "" {
			t.Fatalf("card %+v", ap)
		}
		byMachine[ap.Machine] = ap
	}
	if len(h.pushed) != 3 {
		t.Fatalf("pushed %v, want each card", h.pushed)
	}
	if n := countRows(t, r, `SELECT count(*) FROM approvals`); n != 0 {
		t.Fatalf("%d project approvals written for pair cards", n)
	}

	dana := who.Identity{UserID: "u_dana", Name: "Dana"}
	one := byMachine["m_one"].Id
	if mine, err := cards.Resolve(ctx, dana, &pb.ApprovalResolve{Id: one, Decision: "allow"}); !mine || !refusedWith(err, "forbidden", "passkey") {
		t.Fatalf("approving without the passkey: %v, %v", mine, err)
	}
	h.steppedUp = true
	if mine, err := cards.Resolve(ctx, dana, &pb.ApprovalResolve{Id: one, Decision: "allow"}); !mine || err != nil {
		t.Fatalf("approving: %v, %v", mine, err)
	}
	if mine, err := cards.Resolve(ctx, dana, &pb.ApprovalResolve{Id: one, Decision: "deny"}); !mine || !refusedWith(err, "conflict", "") {
		t.Fatalf("deciding twice: %v, %v", mine, err)
	}
	if mine, _ := cards.Resolve(ctx, dana, &pb.ApprovalResolve{Id: "ap_of_a_project", Decision: "allow"}); mine {
		t.Fatal("a project's approval was taken for a pair card")
	}
	if len(h.decided) != 1 || h.decided[0] != "m_one approve" || !h.has(`audit u_dana approval.allow {"detail":"name-m_one (linux, code)","id":"`+one+`","scope":""}`) {
		t.Fatalf("decided %v, said %v", h.decided, h.said())
	}

	cards.Clear(ctx, "m_two", "revoked")
	if _, err := r.pool.Exec(ctx, `UPDATE machine_approvals SET expires_at = now() - interval '1 second' WHERE machine_id = 'm_three'`); err != nil {
		t.Fatal(err)
	}
	cards.Expire(ctx)
	got := resolved(r.host)
	if got[one] != "allowed" || got[byMachine["m_two"].Id] != "denied" || got[byMachine["m_three"].Id] != "expired" {
		t.Fatalf("resolved = %v", got)
	}
	if pending, _ := cards.Pending(ctx); len(pending) != 0 {
		t.Fatalf("%d cards still pending", len(pending))
	}
}

func countRows(t *testing.T, r *rig, q string) int {
	t.Helper()
	var n int
	if err := r.pool.QueryRow(ctx, q).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func refusedWith(err error, code, reason string) bool {
	var we *wire.Error
	return errors.As(err, &we) && we.Code == code && (reason == "" || we.Reason == reason)
}
