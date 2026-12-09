package nodes

import (
	"context"
	"encoding/json"
	"testing"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

type fakeHost struct {
	commands []*pb.CapabilityCommand
}

func (*fakeHost) Audit(context.Context, string, string, any) {}

func (h *fakeHost) Commands(store.Machine) []*pb.CapabilityCommand { return h.commands }

func (*fakeHost) EnvOf(store.Thread) string { return "dev" }

func (*fakeHost) Approve(context.Context, store.Run, store.Thread, store.Machine, *pb.CapabilityCommand, string, map[string]string, []string) (bool, string) {
	return true, ""
}

type noLink struct{}

func (noLink) Push(context.Context, *pb.Event) error { return nil }
func (noLink) Close(string)                          {}

func TestIDIsTheMachinesIdAsASession(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{"m_abc": "n_abc", "abc": "n_abc", "m_m_x": "n_m_x", "": "n_"} {
		if got := ID(store.Machine{ID: in}); got != want {
			t.Errorf("ID(%q) = %q, want %q", in, got, want)
		}
	}
}

func card(t *testing.T, s *Service, m store.Machine) map[string]any {
	t.Helper()
	b, err := json.Marshal(s.Card(m))
	if err != nil {
		t.Fatalf("the card does not encode: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestCardShowsANodeAndItsCommands(t *testing.T) {
	t.Parallel()
	host := &fakeHost{commands: []*pb.CapabilityCommand{{
		Name: "orders", Description: "Recent orders", Returns: "rows", Write: true,
		Args: []*pb.CapabilityArg{
			{Name: "limit", Type: "int", Min: 1, Max: 100},
			{Name: "state", Type: "enum", Enum: []string{"open", "paid"}, Optional: true},
			{Name: "id", Type: "string", Pattern: "^[a-z]+$"},
			{Name: "plain", Type: "string"},
		},
	}}}
	online := computers.NewOnline()
	s := New(nil, online, host)
	m := store.Machine{ID: "m_db", Name: "db", Env: "prod"}

	c := card(t, s, m)
	for k, want := range map[string]any{"id": "n_db", "name": "db", "kind": "capability", "env": "prod", "status": "offline", "call_with": "capability_call"} {
		if c[k] != want {
			t.Errorf("card[%s] = %v, want %v", k, c[k], want)
		}
	}
	if in := c["accepts"].(map[string]any)["inbound"]; in != "refuse" {
		t.Errorf("accepts.inbound = %v, want refuse", in)
	}
	cmd := c["commands"].([]any)[0].(map[string]any)
	if cmd["name"] != "orders" || cmd["description"] != "Recent orders" || cmd["returns"] != "rows" || cmd["write"] != true {
		t.Errorf("command = %v", cmd)
	}
	args := cmd["args"].([]any)
	limit, state, id, plain := args[0].(map[string]any), args[1].(map[string]any), args[2].(map[string]any), args[3].(map[string]any)
	if limit["min"] != float64(1) || limit["max"] != float64(100) {
		t.Errorf("limit = %v, want its bounds", limit)
	}
	if state["optional"] != true || len(state["enum"].([]any)) != 2 {
		t.Errorf("state = %v, want optional with its two values", state)
	}
	if id["pattern"] != "^[a-z]+$" {
		t.Errorf("id = %v, want its pattern", id)
	}
	if len(plain) != 2 {
		t.Errorf("plain = %v, want only its name and type", plain)
	}

	online.Add(computers.NewMachine("m_db", "db", noLink{}))
	if got := card(t, s, m)["status"]; got != "idle" {
		t.Errorf("status of a connected node = %v, want idle", got)
	}
}

func TestCardOfANodeWithNoCommandsHasAnEmptyList(t *testing.T) {
	t.Parallel()
	s := New(nil, computers.NewOnline(), &fakeHost{})
	c := card(t, s, store.Machine{ID: "m_x", Name: "x"})
	if cmds, ok := c["commands"].([]any); !ok || len(cmds) != 0 {
		t.Fatalf("commands = %#v, want an empty list, not null", c["commands"])
	}
}

func TestResultForACallNobodyWaitsOnIsDropped(t *testing.T) {
	t.Parallel()
	s := New(nil, computers.NewOnline(), &fakeHost{})
	s.Result(computers.NewMachine("m_db", "db", noLink{}), &pb.CapabilityResult{Call: "cc_unknown"})
}
