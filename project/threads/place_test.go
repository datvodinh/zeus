package threads

import (
	"context"
	"reflect"
	"testing"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// shut carries what each login's meter said, so these cases never read a meter.
func TestSignedInSplitsWhatCanStartFromWhatOnlyLacksAKey(t *testing.T) {
	t.Parallel()
	open := func(logins ...string) map[string]bool {
		m := map[string]bool{}
		for _, l := range logins {
			m[l] = false
		}
		return m
	}
	cases := []struct {
		name      string
		has       []string
		rows      []*pb.MachineSignIn
		shut      map[string]bool
		ok, noKey []string
	}{
		{"nothing installed", nil, nil, open(), nil, nil},
		{
			"a device sign-in harness is placed whatever its row says",
			[]string{"claude-code", "codex"},
			[]*pb.MachineSignIn{{Harness: "claude-code", State: "no"}, {Harness: "codex", State: "unknown"}},
			open("claude-code:subscription", "codex:subscription"),
			[]string{"claude-code", "codex"},
			nil,
		},
		{
			"a key-only harness without its key is left out",
			[]string{"gemini-cli", "computer-use"},
			[]*pb.MachineSignIn{{Harness: "gemini-cli", State: "no"}, {Harness: "computer-use", State: "unknown"}},
			open(), nil,
			[]string{"gemini-cli", "computer-use"},
		},
		{
			"a key-only harness with its key is placed",
			[]string{"gemini-cli"},
			[]*pb.MachineSignIn{{Harness: "gemini-cli", State: "yes", Kind: "api_key"}},
			open("gemini-cli:api_key"),
			[]string{"gemini-cli"},
			nil,
		},
		{
			"an older daemon that said nothing is taken at its word",
			[]string{"gemini-cli"},
			nil,
			open("gemini-cli:subscription"),
			[]string{"gemini-cli"},
			nil,
		},
		{
			"a harness at its limit is left out, and not as lacking a key",
			[]string{"claude-code", "codex"},
			nil,
			map[string]bool{"claude-code:subscription": true, "codex:subscription": false},
			[]string{"codex"},
			nil,
		},
		{
			"the key's meter is the one asked when the harness runs on a key",
			[]string{"codex"},
			[]*pb.MachineSignIn{{Harness: "codex", State: "yes", Kind: "api_key"}},
			map[string]bool{"codex:api_key": true, "codex:subscription": false},
			nil, nil,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			ok, noKey := newTestHub(&fakeHost{}, nil).signedIn(context.Background(), c.has, c.rows, c.shut)
			if !reflect.DeepEqual(ok, c.ok) || !reflect.DeepEqual(noKey, c.noKey) {
				t.Fatalf("signedIn = ok %v, noKey %v; want ok %v, noKey %v", ok, noKey, c.ok, c.noKey)
			}
		})
	}
}

// A run is on the core of its project, once the daemon of its computer keeps the journal of such an agent.
func TestTheCoreOfARun(t *testing.T) {
	const none, threads, all = `{}`, `{"agents": true}`, `{"agents": true, "allAgents": true}`
	for _, c := range []struct {
		project int32
		keeps   string
		harness string
		want    int32
	}{
		{durable, none, "codex", 0},
		{durable, threads, "codex", durable},
		{durable, threads, "script", 0},
		{durable, threads, "computer-use", 0},
		{durable, all, "script", durable},
		{durable, all, "computer-use", durable},
		{0, all, "codex", 0},
	} {
		if got := coreFor(store.Project{Core: c.project}, store.Machine{Facts: []byte(c.keeps)}, c.harness); got != c.want {
			t.Errorf("%s of a project on core %d, on a computer that says %s: core %d", c.harness, c.project, c.keeps, got)
		}
	}
}
