package threads

import (
	"context"
	"reflect"
	"testing"

	"example.com/app/project/placement"
	pb "example.com/app/shared/gen/protocolv1"
)

// shut carries what each login's meter said, so these cases never read a meter.
func TestSignedInSplitsWhatCanStartFromWhatOnlyLacksAKey(t *testing.T) {
	t.Parallel()
	open := func(logins ...string) map[string]string {
		m := map[string]string{}
		for _, l := range logins {
			m[l] = ""
		}
		return m
	}
	cases := []struct {
		name string
		has  []string
		rows []*pb.MachineSignIn
		shut map[string]string
		want placement.Machine
	}{
		{name: "nothing installed", shut: open()},
		{
			name: "a device sign-in harness is placed whatever its row says",
			has:  []string{"claude-code", "codex"},
			rows: []*pb.MachineSignIn{{Harness: "claude-code", State: "no"}, {Harness: "codex", State: "unknown"}},
			shut: open("claude-code:subscription", "codex:subscription"),
			want: placement.Machine{Harnesses: []string{"claude-code", "codex"}},
		},
		{
			name: "a key-only harness without its key is left out",
			has:  []string{"gemini-cli", "computer-use"},
			rows: []*pb.MachineSignIn{{Harness: "gemini-cli", State: "no"}, {Harness: "computer-use", State: "unknown"}},
			shut: open(),
			want: placement.Machine{NoKey: []string{"gemini-cli", "computer-use"}},
		},
		{
			name: "a key-only harness with its key is placed",
			has:  []string{"gemini-cli"},
			rows: []*pb.MachineSignIn{{Harness: "gemini-cli", State: "yes", Kind: "api_key"}},
			shut: open("gemini-cli:api_key"),
			want: placement.Machine{Harnesses: []string{"gemini-cli"}},
		},
		{
			name: "an older daemon that said nothing is taken at its word",
			has:  []string{"gemini-cli"},
			shut: open("gemini-cli:subscription"),
			want: placement.Machine{Harnesses: []string{"gemini-cli"}},
		},
		{
			name: "a harness at its limit is left out, and not as lacking a key",
			has:  []string{"claude-code", "codex"},
			shut: map[string]string{"claude-code:subscription": "limited", "codex:subscription": ""},
			want: placement.Machine{Harnesses: []string{"codex"}},
		},
		{
			name: "the key's meter is the one asked when the harness runs on a key",
			has:  []string{"codex"},
			rows: []*pb.MachineSignIn{{Harness: "codex", State: "yes", Kind: "api_key"}},
			shut: map[string]string{"codex:api_key": "spent", "codex:subscription": ""},
			want: placement.Machine{Spent: []string{"codex"}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var got placement.Machine
			if err := newTestHub(&fakeHost{}, nil).signedIn(context.Background(), &got, c.has, c.rows, c.shut); err != nil || !reflect.DeepEqual(got, c.want) {
				t.Fatalf("signedIn = %+v, %v; want %+v", got, err, c.want)
			}
		})
	}
}

func TestAKeyStopsAtItsDailyLimitAndNeverWithoutOne(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		spent, limit float64
		want         bool
	}{
		{0, 0, false},
		{12, 0, false},
		{4.99, 5, false},
		{5, 5, true},
		{6, 5, true},
	} {
		if got := overCap(c.spent, c.limit); got != c.want {
			t.Errorf("overCap(%v, %v) = %v, want %v", c.spent, c.limit, got, c.want)
		}
	}
}
