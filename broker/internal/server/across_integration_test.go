//go:build integration

package server

import (
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/broker/internal/gateway/homes/homestest"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
	"example.com/app/shared/seam/remote"
)

// holder is a computer whose project side runs and holds the things named in owns ("thread:t1", "run:r1").
type holder struct {
	mu    sync.Mutex
	owns  map[string]bool
	calls []tunnel.SideCall
	reply map[string]tunnel.SideReply
	fail  bool
}

func (h *holder) answer(f *pb.HostFrame) ([]byte, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	switch f.Kind {
	case tunnel.KindOwns:
		if h.owns[string(f.Body)] {
			return []byte("yes"), nil
		}
		return []byte("no"), nil
	case tunnel.KindSideCall:
		var c tunnel.SideCall
		if err := json.Unmarshal(f.Body, &c); err != nil {
			return nil, err
		}
		h.calls = append(h.calls, c)
		if h.fail {
			return nil, errors.New("the computer refused")
		}
		return json.Marshal(h.reply[c.Op])
	case tunnel.KindRunInfo:
		return json.Marshal(tunnel.RunInfo{Run: store.Run{ID: string(f.Body), MachineID: pgtype.Text{String: "m-worker", Valid: true}, State: "running"}})
	}
	return nil, nil
}

func (h *holder) asked(op string) []tunnel.SideCall {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []tunnel.SideCall
	for _, c := range h.calls {
		if c.Op == op {
			out = append(out, c)
		}
	}
	return out
}

func (s *Server) holds(t *testing.T, id string, things ...string) *holder {
	t.Helper()
	h := &holder{owns: map[string]bool{}, reply: map[string]tunnel.SideReply{}}
	for _, th := range things {
		h.owns[th] = true
	}
	fl := &homestest.Fleet{Homes: s.homes, Online: s.online, Pool: s.pool}
	fl.Run(t, id, h.answer)
	return h
}

func TestAThreadOnAComputerIsReadAndChangedThroughThatComputer(t *testing.T) {
	t.Parallel()
	s, _ := open(t, opts{})
	h := s.holds(t, "m1", "thread:t1")
	h.reply[tunnel.SideThread] = tunnel.SideReply{Thread: &store.Thread{ID: "t1", Title: "Far thread"}}
	h.reply[tunnel.SideThreadState] = tunnel.SideReply{Thread: &store.Thread{ID: "t1", State: "paused"}}

	got, err := s.threadAnywhere(t.Context(), "t1")
	if err != nil || got.Title != "Far thread" {
		t.Fatalf("threadAnywhere = %+v, %v", got, err)
	}
	if got := s.setThreadState(t.Context(), "t1", "paused", "no_machine", "pair one"); got.State != "paused" {
		t.Fatalf("setThreadState = %+v", got)
	}
	if c := h.asked(tunnel.SideThreadState); len(c) != 1 || c[0].Thread != "t1" || c[0].State != "paused" || c[0].Reason != "no_machine" || c[0].Fix != "pair one" {
		t.Fatalf("the computer was asked %v", c)
	}
	s.setThreadSignIn(t.Context(), "t1", "codex")
	if c := h.asked(tunnel.SideThreadSignIn); len(c) != 1 || c[0].Thread != "t1" || c[0].SignIn != "codex" {
		t.Fatalf("the computer was asked %v", c)
	}

	h.mu.Lock()
	h.fail = true
	h.mu.Unlock()
	_, err = s.threadAnywhere(t.Context(), "t1")
	wantCode(t, err, "not_found")
	if got := s.setThreadState(t.Context(), "t1", "running", "", ""); got.ID != "t1" || got.State != "" {
		t.Fatalf("setThreadState on a computer that refused = %+v, want the bare thread", got)
	}
}

func TestAThreadNobodyHoldsIsNotFoundInTheBrokersOwnRecords(t *testing.T) {
	t.Parallel()
	s, _ := open(t, opts{})
	s.holds(t, "m1")
	if _, err := s.threadAnywhere(t.Context(), "t-none"); err == nil {
		t.Fatal("a thread nobody holds was found")
	}
	if _, err := s.runAnywhere(t.Context(), "r-none"); err == nil {
		t.Fatal("a run nobody holds was found")
	}
}

func TestARunOnAComputerBelongsOnlyToTheComputerItRunsOn(t *testing.T) {
	t.Parallel()
	s, _ := open(t, opts{})
	s.holds(t, "m1", "run:r1")

	r, err := s.runAnywhere(t.Context(), "r1")
	if err != nil || r.ID != "r1" || r.State != "running" {
		t.Fatalf("runAnywhere = %+v, %v", r, err)
	}
	if _, err := s.ownRunAnywhere(t.Context(), computers.NewMachine("m-worker", "w", nil), "r1"); err != nil {
		t.Fatalf("the run's own computer was refused: %v", err)
	}
	_, err = s.ownRunAnywhere(t.Context(), computers.NewMachine("m-other", "o", nil), "r1")
	wantCode(t, err, "forbidden")
}

func TestCancelRevokedOfARunOnAComputerIsLeftToThatComputer(t *testing.T) {
	t.Parallel()
	s, _ := open(t, opts{})
	h := s.holds(t, "m1", "run:r1")
	link := &recording{}
	s.online.Add(computers.NewMachine("m-worker", "w", link))

	credentialsHost{s}.CancelRevoked(t.Context(), store.Run{ID: "r1", MachineID: pgtype.Text{String: "m-worker", Valid: true}})

	if c := h.asked(tunnel.SideCancelRevoked); len(c) != 1 || c[0].Run != "r1" {
		t.Fatalf("the project's computer was asked %v", c)
	}
	link.mu.Lock()
	defer link.mu.Unlock()
	if len(link.got) != 0 {
		t.Fatalf("the broker cancelled the run itself too: %v", link.got)
	}
}

func TestMachineRunsAddsWhatEveryComputerThatHoldsProjectsCounts(t *testing.T) {
	t.Parallel()
	s, _ := open(t, opts{})
	if n, _ := s.machineRuns(t.Context(), "m-worker"); n != 0 {
		t.Fatalf("machineRuns with nothing anywhere = %d", n)
	}
	at := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	h1 := s.holds(t, "m1")
	h1.reply[tunnel.SideMachineRuns] = tunnel.SideReply{Runs: 2, LastMs: at.UnixMilli()}
	h2 := s.holds(t, "m2")
	h2.reply[tunnel.SideMachineRuns] = tunnel.SideReply{Runs: 1, LastMs: at.Add(-time.Hour).UnixMilli()}

	n, last := s.machineRuns(t.Context(), "m-worker")
	if n != 3 || !last.Valid || !last.Time.Equal(at) {
		t.Fatalf("machineRuns = %d, %v; want 3 runs and the newest time", n, last)
	}
	if c := h1.asked(tunnel.SideMachineRuns); len(c) != 1 || c[0].Machine != "m-worker" {
		t.Fatalf("asked %v", c)
	}
	h2.mu.Lock()
	h2.fail = true
	h2.mu.Unlock()
	if n, _ := s.machineRuns(t.Context(), "m-worker"); n != 2 {
		t.Fatalf("machineRuns = %d, want a computer that does not answer to add nothing", n)
	}
}

func TestReplacePausedAsksEveryComputerThatHoldsProjects(t *testing.T) {
	t.Parallel()
	s, _ := open(t, opts{})
	h1, h2 := s.holds(t, "m1"), s.holds(t, "m2")
	s.replacePaused(t.Context())
	if len(h1.asked(tunnel.SideReplacePaused)) != 1 || len(h2.asked(tunnel.SideReplacePaused)) != 1 {
		t.Fatal("a computer that holds projects was not asked to place its paused threads again")
	}
}

func TestMessageProjectGoesToTheComputerThatHoldsTheOtherProjectUnderTheNameTheBrokerKnows(t *testing.T) {
	t.Parallel()
	s, _ := open(t, opts{})
	s.onComputer(t, "m1", "p-from", "Sender")
	s.onComputer(t, "m2", "p-to", "Receiver")
	h := s.holds(t, "m2")

	err := controlHost{s}.MessageProject(remote.From(t.Context(), "m1"), seam.ProjectMessage{From: "p-from", FromName: "Forged name", To: "p-to", Text: "hello"})
	if err != nil {
		t.Fatalf("MessageProject: %v", err)
	}
	c := h.asked(tunnel.SideProjectMessage)
	if len(c) != 1 || c[0].Project != "p-to" || c[0].From != "p-from" || c[0].FromName != "Sender" || c[0].Text != "hello" {
		t.Fatalf("the computer was handed %+v, want the message under the sender's real name", c)
	}
}
