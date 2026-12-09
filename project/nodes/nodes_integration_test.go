//go:build integration

package nodes

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// policyHost answers the node's questions about a call and records what it was asked and told.
type policyHost struct {
	fakeHost
	env    string
	deny   string
	mu     sync.Mutex
	audits []string
	asked  []string
}

func (h *policyHost) Audit(_ context.Context, _, action string, _ any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.audits = append(h.audits, action)
}

func (h *policyHost) EnvOf(store.Thread) string { return h.env }

func (h *policyHost) Approve(_ context.Context, _ store.Run, _ store.Thread, _ store.Machine, _ *pb.CapabilityCommand, call string, _ map[string]string, argv []string) (bool, string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.asked = append(h.asked, call+" => "+strings.Join(argv, " "))
	return h.deny == "", h.deny
}

// nodeLink is a node's socket: it hands each pushed call to answer.
type nodeLink struct {
	fail   error
	answer func(*pb.CapabilityRun)
}

func (l *nodeLink) Push(_ context.Context, ev *pb.Event) error {
	if l.fail != nil {
		return l.fail
	}
	if run := ev.GetCapabilityRun(); run != nil && l.answer != nil {
		go l.answer(run)
	}
	return nil
}

func (*nodeLink) Close(string) {}

type world struct {
	t      *testing.T
	s      *Service
	h      *policyHost
	pool   *pgxpool.Pool
	q      *store.Queries
	online *computers.Online
	thread store.Thread
	worker *computers.Machine
}

var orders = &pb.CapabilityCommand{
	Name: "orders", Description: "Recent orders", Argv: []string{"psql", "-c", "select {{hours}} {{state}}"},
	Args: []*pb.CapabilityArg{{Name: "hours", Type: "int", Min: 1, Max: 24}, {Name: "state", Type: "string", Enum: []string{"open", "paid"}, Optional: true}},
}

var refund = &pb.CapabilityCommand{Name: "refund", Write: true, Argv: []string{"refund"}}

// newWorld has project p1 with a thread, an approved prod capability node "db" and a worker the thread runs on.
func newWorld(t *testing.T) *world {
	t.Helper()
	pool := dbtest.Pool(t)
	h := &policyHost{env: "prod"}
	h.commands = []*pb.CapabilityCommand{orders, refund}
	w := &world{t: t, h: h, pool: pool, q: store.New(pool), online: computers.NewOnline()}
	w.s = New(w.q, w.online, h)
	w.exec(`INSERT INTO projects (id, name) VALUES ('p1', 'One')`)
	w.exec(`INSERT INTO machines (id, name, role, env, public_key, status) VALUES
		('m_db', 'db', 'capability', 'prod', 'k1', 'approved'),
		('m_other', 'other', 'capability', 'prod', 'k2', 'approved'),
		('m_new', 'new', 'capability', 'prod', 'k3', 'pending'),
		('m_w', 'worker', 'code', 'dev', 'k4', 'approved')`)
	w.exec(`INSERT INTO threads (id, project_id, title, goal, state) VALUES ('t1', 'p1', 'Check orders', 'g', 'working')`)
	var err error
	if w.thread, err = w.q.GetThread(context.Background(), "t1"); err != nil {
		t.Fatal(err)
	}
	w.worker = computers.NewMachine("m_w", "worker", &nodeLink{})
	return w
}

func (w *world) exec(sql string, args ...any) {
	w.t.Helper()
	if _, err := w.pool.Exec(context.Background(), sql, args...); err != nil {
		w.t.Fatalf("%s: %v", sql, err)
	}
}

// connect puts the node db online; it answers each call with what reply returns.
func (w *world) connect(reply func(*pb.CapabilityRun) *pb.CapabilityResult) {
	l := &nodeLink{}
	m := computers.NewMachine("m_db", "db", l)
	l.answer = func(run *pb.CapabilityRun) {
		res := reply(run)
		res.Call = run.Call
		w.s.Result(m, res)
	}
	w.online.Add(m)
}

func (w *world) call(args map[string]any) map[string]any {
	w.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := w.s.Call(ctx, w.worker, store.Run{ID: "r1"}, w.thread, args)
	if err != nil {
		w.t.Fatalf("Call: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		w.t.Fatalf("Call answered %q, not JSON: %v", out, err)
	}
	return m
}

func (w *world) statuses() []string {
	w.t.Helper()
	rows, err := w.pool.Query(context.Background(), `SELECT status || ':' || rows FROM capability_calls ORDER BY created_at, id`)
	if err != nil {
		w.t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			w.t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

func names(ms []store.Machine) []string {
	var out []string
	for _, m := range ms {
		out = append(out, m.Name)
	}
	slices.Sort(out)
	return out
}

func TestForListsApprovedNodesTheProjectAllows(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	if got := names(w.s.For(ctx, w.thread)); !slices.Equal(got, []string{"db", "other"}) {
		t.Errorf("For = %v, want the two approved capability nodes", got)
	}
	w.exec(`UPDATE projects SET machines = '{other,worker}' WHERE id = 'p1'`)
	if got := names(w.s.For(ctx, w.thread)); !slices.Equal(got, []string{"other"}) {
		t.Errorf("For with a machine list = %v, want only the listed node", got)
	}
}

func TestCallRefusesBeforeAnythingRuns(t *testing.T) {
	w := newWorld(t)
	w.connect(func(*pb.CapabilityRun) *pb.CapabilityResult {
		t.Error("a refused call reached the node")
		return &pb.CapabilityResult{}
	})
	w.h.env = "dev"
	cases := []struct {
		name string
		args map[string]any
		want string
	}{
		{"no node named", map[string]any{"command": "orders"}, `no capability node ""`},
		{"an unknown node", map[string]any{"node": "nope", "command": "orders"}, `no capability node "nope"`},
		{"a node that is not approved", map[string]any{"node": "new", "command": "orders"}, `no capability node "new"`},
		{"a worker is no node", map[string]any{"node": "worker", "command": "orders"}, `no capability node "worker"`},
		{"an unknown command", map[string]any{"node": "db", "command": "drop"}, `db has no command "drop"; it answers orders, refund`},
		{"a node that is not text", map[string]any{"node": 7, "command": "orders"}, `no capability node ""`},
		{"a write from another environment", map[string]any{"node": "db", "command": "refund"}, "a dev thread may only call read commands on a prod node"},
		{"a missing argument", map[string]any{"node": "db", "command": "orders"}, "orders needs hours"},
		{"an argument out of range", map[string]any{"node": "db", "command": "orders", "args": map[string]any{"hours": float64(99)}}, "hours is from 1 to 24"},
		{"an argument of the wrong type", map[string]any{"node": "db", "command": "orders", "args": map[string]any{"hours": "soon"}}, "hours is a whole number"},
		{"a value outside the enum", map[string]any{"node": "db", "command": "orders", "args": map[string]any{"hours": float64(1), "state": "; drop table"}}, "state is one of open, paid"},
		{"an argument the command does not have", map[string]any{"node": "db", "command": "orders", "args": map[string]any{"hours": float64(1), "x": "y"}}, "orders has no argument x"},
		{"args that are no object", map[string]any{"node": "db", "command": "orders", "args": "hours=1"}, "orders needs hours"},
	}
	for _, c := range cases {
		got := w.call(c.args)
		if got["ok"] != false || !strings.Contains(got["error"].(string), c.want) {
			t.Errorf("%s: answer = %v, want a refusal containing %q", c.name, got, c.want)
		}
	}
	if got := w.statuses(); len(got) != 0 {
		t.Errorf("refused calls were recorded: %v", got)
	}
	if len(w.h.asked)+len(w.h.audits) != 0 {
		t.Errorf("refused calls reached policy or the audit log: %v %v", w.h.asked, w.h.audits)
	}
}

func TestCallRunsOnTheNodeAndRecordsIt(t *testing.T) {
	w := newWorld(t)
	var got *pb.CapabilityRun
	w.connect(func(run *pb.CapabilityRun) *pb.CapabilityResult {
		got = run
		return &pb.CapabilityResult{Rows: []string{"o1", "o2"}, Truncated: true}
	})
	w.h.env = "dev"
	out := w.call(map[string]any{"node": "n_db", "command": " orders ", "args": map[string]any{"hours": float64(2), "state": "open"}})
	if out["ok"] != true || out["node"] != "db" || out["call"] != `orders(hours: 2, state: "open")` || out["truncated"] != true || len(out["rows"].([]any)) != 2 {
		t.Fatalf("answer = %v", out)
	}
	if got.Command != "orders" || got.Args["hours"] != "2" || got.Args["state"] != "open" {
		t.Errorf("the node was sent %v", got)
	}
	if !slices.Equal(w.h.asked, []string{`orders(hours: 2, state: "open") => psql -c select 2 open`}) {
		t.Errorf("policy was asked %v", w.h.asked)
	}
	if !slices.Equal(w.statuses(), []string{"ok:2"}) {
		t.Errorf("recorded calls: %v", w.statuses())
	}
	if !slices.Equal(w.h.audits, []string{"capability.call", "capability.result"}) {
		t.Errorf("audits: %v", w.h.audits)
	}
	calls, err := w.s.Calls(context.Background(), "m_db")
	if err != nil || len(calls.Calls) != 1 {
		t.Fatalf("Calls = %v, %v", calls, err)
	}
	if c := calls.Calls[0]; c.Thread != "t1" || c.ThreadTitle != "Check orders" || c.Status != "ok" || c.Rows != 2 || c.Call != `orders(hours: 2, state: "open")` || c.AtMs == 0 {
		t.Errorf("recent call = %v", c)
	}
}

func TestCallOutcomes(t *testing.T) {
	args := map[string]any{"node": "db", "command": "orders", "args": map[string]any{"hours": float64(1)}}
	t.Run("policy says no", func(t *testing.T) {
		w := newWorld(t)
		w.connect(func(*pb.CapabilityRun) *pb.CapabilityResult { return &pb.CapabilityResult{} })
		w.h.deny = "you declined"
		out := w.call(args)
		if out["ok"] != false || out["error"] != "not approved: you declined" || !slices.Equal(w.statuses(), []string{"denied:0"}) {
			t.Fatalf("answer = %v, recorded %v", out, w.statuses())
		}
	})
	t.Run("the node is offline", func(t *testing.T) {
		w := newWorld(t)
		out := w.call(args)
		if out["ok"] != false || out["error"] != "db is offline" || !slices.Equal(w.statuses(), []string{"failed:0"}) {
			t.Fatalf("answer = %v, recorded %v", out, w.statuses())
		}
	})
	t.Run("the node cannot be reached", func(t *testing.T) {
		w := newWorld(t)
		w.online.Add(computers.NewMachine("m_db", "db", &nodeLink{fail: errors.New("socket broke")}))
		out := w.call(args)
		if out["ok"] != false || out["error"] != "db could not be reached" || !slices.Equal(w.statuses(), []string{"failed:0"}) {
			t.Fatalf("answer = %v, recorded %v", out, w.statuses())
		}
	})
	t.Run("the command fails on the node", func(t *testing.T) {
		w := newWorld(t)
		w.connect(func(*pb.CapabilityRun) *pb.CapabilityResult {
			return &pb.CapabilityResult{Exit: 2, Error: "relation missing", Rows: []string{"partial"}}
		})
		out := w.call(args)
		if out["ok"] != false || out["error"] != "relation missing" || out["exit"] != float64(2) || !slices.Equal(w.statuses(), []string{"failed:1"}) {
			t.Fatalf("answer = %v, recorded %v", out, w.statuses())
		}
	})
	t.Run("the call is stopped while it waits", func(t *testing.T) {
		w := newWorld(t)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		w.online.Add(computers.NewMachine("m_db", "db", &nodeLink{answer: func(*pb.CapabilityRun) { cancel() }}))
		out, err := w.s.Call(ctx, w.worker, store.Run{ID: "r1"}, w.thread, args)
		if err != nil || !strings.Contains(out, "the call was stopped") {
			t.Fatalf("Call = %q, %v", out, err)
		}
	})
	t.Run("no rows is an empty list", func(t *testing.T) {
		w := newWorld(t)
		w.connect(func(*pb.CapabilityRun) *pb.CapabilityResult { return &pb.CapabilityResult{} })
		out := w.call(args)
		if rows, ok := out["rows"].([]any); !ok || len(rows) != 0 {
			t.Fatalf("rows = %#v, want an empty list, not null", out["rows"])
		}
	})
}

func TestAnAnswerFromAnotherMachineIsIgnored(t *testing.T) {
	w := newWorld(t)
	l := &nodeLink{}
	node := computers.NewMachine("m_db", "db", l)
	impostor := computers.NewMachine("m_other", "other", &nodeLink{})
	l.answer = func(run *pb.CapabilityRun) {
		w.s.Result(impostor, &pb.CapabilityResult{Call: run.Call, Rows: []string{"forged"}})
		w.s.Result(node, &pb.CapabilityResult{Call: run.Call, Rows: []string{"real"}})
	}
	w.online.Add(node)
	out := w.call(map[string]any{"node": "db", "command": "orders", "args": map[string]any{"hours": float64(1)}})
	if rows := out["rows"].([]any); len(rows) != 1 || rows[0] != "real" {
		t.Fatalf("rows = %v, want the node's own answer", rows)
	}
}

func TestCallIsRateLimitedPerThread(t *testing.T) {
	w := newWorld(t)
	w.connect(func(*pb.CapabilityRun) *pb.CapabilityResult { return &pb.CapabilityResult{} })
	for i := range capCallsPerMinute {
		w.exec(`INSERT INTO capability_calls (id, machine_id, thread_id, command, call, status) VALUES ($1, 'm_db', 't1', 'orders', 'orders()', 'ok')`, "cc_"+string(rune('a'+i)))
	}
	_, err := w.s.Call(context.Background(), w.worker, store.Run{ID: "r1"}, w.thread, map[string]any{"node": "db", "command": "orders", "args": map[string]any{"hours": float64(1)}})
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != "rate_limited" {
		t.Fatalf("Call error = %v, want rate_limited", err)
	}
	w.exec(`UPDATE capability_calls SET created_at = now() - interval '2 minutes'`)
	if out := w.call(map[string]any{"node": "db", "command": "orders", "args": map[string]any{"hours": float64(1)}}); out["ok"] != true {
		t.Fatalf("a call after the minute passed: %v", out)
	}
}
