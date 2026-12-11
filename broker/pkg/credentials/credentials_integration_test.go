//go:build integration

package credentials

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/broker/pkg/auth"
	"example.com/app/broker/pkg/lease"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// host records what credentials asks of the rest of the broker.
type host struct {
	mu        sync.Mutex
	audits    []string
	replaced  chan struct{}
	runs      map[string]store.Run
	cancelled []string
}

func (h *host) Audit(_ context.Context, actor, action string, detail any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	d := detail.(map[string]string)
	h.audits = append(h.audits, actor+" "+action+" "+d["kind"]+"/"+d["name"]+" "+d["delete"])
}

func (h *host) ReplacePaused(context.Context) { h.replaced <- struct{}{} }

func (h *host) CancelRevoked(_ context.Context, r store.Run) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.cancelled = append(h.cancelled, r.ID)
}

func (h *host) Run(_ context.Context, id string) (store.Run, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r, ok := h.runs[id]
	if !ok {
		return store.Run{}, context.Canceled
	}
	return r, nil
}

type kit struct {
	s    *Service
	h    *host
	pool *pgxpool.Pool
	me   auth.Identity
}

func newKit(t *testing.T) *kit {
	t.Helper()
	pool := dbtest.Pool(t)
	q := store.New(pool)
	l, err := lease.Open(t.Context(), t.TempDir(), "w1", lease.Keys{}, q)
	if err != nil {
		t.Fatalf("lease: %v", err)
	}
	h := &host{replaced: make(chan struct{}, 16), runs: map[string]store.Run{}}
	return &kit{s: New(q, l, h), h: h, pool: pool, me: auth.Identity{UserID: "u1"}}
}

func (k *kit) set(t *testing.T, c *pb.CredentialSet) {
	t.Helper()
	if err := k.s.Set(t.Context(), k.me, c); err != nil {
		t.Fatalf("Set %s %s: %v", c.Kind, c.Name, err)
	}
	<-k.h.replaced
}

func (k *kit) one(t *testing.T, kind, name string) *pb.CredentialInfo {
	t.Helper()
	all, err := k.s.List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, c := range all.Credentials {
		if c.Kind == kind && c.Name == name {
			return c
		}
	}
	return nil
}

func (k *kit) machine(t *testing.T) *computers.Machine {
	t.Helper()
	const id = "m1"
	if _, err := store.New(k.pool).CreateMachine(t.Context(), store.CreateMachineParams{ID: id, Name: "name of " + id, Role: "worker", Os: "linux", Arch: "arm64", Facts: []byte(`{}`), PublicKey: []byte("key of " + id)}); err != nil {
		t.Fatalf("machine: %v", err)
	}
	return computers.NewMachine(id, "name of "+id, nil)
}

func TestSetStoresASecretWithItsScopeAndNeverListsItsValue(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	exp := time.Now().Add(time.Hour).UnixMilli()
	k.set(t, &pb.CredentialSet{Kind: "secret", Name: " stripe/api-key ", Value: " sk_live_0123456789abcd ", Provider: "stripe", Machines: []string{"mac"}, Agents: []string{"codex"}, ExpiresMs: exp})

	c := k.one(t, "secret", "stripe/api-key")
	if c == nil {
		t.Fatal("the secret is not listed under its trimmed name")
	}
	if c.Hint != "abcd" || c.Provider != "stripe" || c.LeaseS != 3600 || c.ExpiresMs != exp {
		t.Fatalf("listed = %v", c)
	}
	if !slices.Equal(c.Machines, []string{"mac"}) || !slices.Equal(c.Agents, []string{"codex"}) {
		t.Fatalf("scope = %v %v", c.Machines, c.Agents)
	}
	if strings.Contains(c.String(), "sk_live") {
		t.Fatalf("the list carries the value: %v", c)
	}
	if got, err := k.s.lease.Named(t.Context(), "secret", "stripe/api-key"); err != nil || got != "sk_live_0123456789abcd" {
		t.Fatalf("stored value = %q, %v; want it trimmed", got, err)
	}
	if want := "u1 credential.set secret/stripe/api-key "; !slices.Contains(k.h.audits, want) {
		t.Fatalf("audit = %v, want %q", k.h.audits, want)
	}
}

func TestSetWithNoValueChangesTheScopeOfAnExistingSecretOnly(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	err := k.s.Set(t.Context(), k.me, &pb.CredentialSet{Kind: "secret", Name: "deploy"})
	wantBad(t, err, "empty value")

	k.set(t, &pb.CredentialSet{Kind: "secret", Name: "deploy", Value: "short"})
	k.set(t, &pb.CredentialSet{Kind: "secret", Name: "deploy", LeaseS: 60, Agents: []string{"codex"}})

	c := k.one(t, "secret", "deploy")
	if c == nil || c.LeaseS != 60 || !slices.Equal(c.Agents, []string{"codex"}) || c.Hint != "" {
		t.Fatalf("listed = %v, want the new scope and no hint for a short value", c)
	}
	if got, _ := k.s.lease.Named(t.Context(), "secret", "deploy"); got != "short" {
		t.Fatalf("value = %q, want it kept", got)
	}
}

func TestTheGitHubTokenIsOneCredentialNamedGitHub(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	k.set(t, &pb.CredentialSet{Kind: "github_token", Name: "whatever", Value: "ghp_0123456789abcdef"})
	if c := k.one(t, "github_token", "github"); c == nil || c.Provider != "github" || c.Hint != "cdef" {
		t.Fatalf("listed = %v, want the token as github", c)
	}
}

func TestAConnectionKeepsItsDescriptionHostsAndValuesAndDropsTheKeysLeftOut(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	k.set(t, &pb.CredentialSet{
		Kind: "connection", Name: "stripe", Description: " Stripe, for refunds ", Hosts: []string{"API.stripe.com"},
		Values: []*pb.CredentialValue{{Key: "STRIPE_KEY", Value: "sk_live_0123456789abcd"}, {Key: "STRIPE_HOOK", Value: "whsec"}},
	})
	c := k.one(t, "connection", "stripe")
	if c == nil || c.Description != "Stripe, for refunds" || !slices.Equal(c.Hosts, []string{"api.stripe.com"}) || c.Plain {
		t.Fatalf("listed = %v", c)
	}
	keys := map[string]string{}
	for _, key := range c.Keys {
		keys[key.Key] = key.Hint
	}
	if len(keys) != 2 || keys["STRIPE_KEY"] != "abcd" || keys["STRIPE_HOOK"] != "" {
		t.Fatalf("keys = %v, want both with a hint for the long value only", keys)
	}

	k.set(t, &pb.CredentialSet{
		Kind: "connection", Name: "stripe", Description: "Stripe", Hosts: []string{"api.stripe.com"},
		Values: []*pb.CredentialValue{{Key: "STRIPE_KEY"}, {Key: "STRIPE_NEW", Value: "n"}},
	})
	got, err := k.s.lease.Values(t.Context(), "connection", "stripe")
	if err != nil || len(got) != 2 || got["STRIPE_KEY"] != "sk_live_0123456789abcd" || got["STRIPE_NEW"] != "n" {
		t.Fatalf("values = %v, %v; want the kept key's old value, the new key and not the one left out", got, err)
	}

	k.set(t, &pb.CredentialSet{Kind: "connection", Name: "stripe", Description: "Stripe again", Plain: true})
	c = k.one(t, "connection", "stripe")
	if c.Description != "Stripe again" || !c.Plain || len(c.Keys) != 2 {
		t.Fatalf("after describing it anew: %v, want its values kept", c)
	}
	infos := k.s.Connections(t.Context())
	if len(infos) != 1 || infos[0].Name != "stripe" || len(infos[0].Keys) != 2 || strings.Contains(infos[0].String(), "sk_live") {
		t.Fatalf("Connections = %v", infos)
	}
}

func TestAConnectionThatIsRefusedStoresNothing(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	err := k.s.Set(t.Context(), k.me, &pb.CredentialSet{Kind: "connection", Name: "stripe", Description: "Stripe", Values: []*pb.CredentialValue{{Key: "STRIPE_KEY", Value: "v"}}})
	wantBad(t, err, "Say where the connection is used")
	if c := k.one(t, "connection", "stripe"); c != nil {
		t.Fatalf("a refused connection was stored: %v", c)
	}
}

func run(id, machine, harness string) store.Run {
	return store.Run{ID: id, MachineID: pgtype.Text{String: machine, Valid: true}, Harness: harness, State: "running"}
}

func TestLeaseSecretsHandsOutOnlyWhatIsInScopeAndRecordsEachLease(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	d := k.machine(t)
	k.set(t, &pb.CredentialSet{Kind: "secret", Name: "stripe/api-key", Value: "old-value"})
	k.set(t, &pb.CredentialSet{Kind: "secret", Name: "stripe/api-key", Value: "new-value"})
	k.set(t, &pb.CredentialSet{Kind: "secret", Name: "other-machine", Value: "x", Machines: []string{"name of m2"}})
	k.set(t, &pb.CredentialSet{Kind: "secret", Name: "this-machine", Value: "y", Machines: []string{"name of m1"}})
	k.set(t, &pb.CredentialSet{Kind: "secret", Name: "other-agent", Value: "z", Agents: []string{"claude-code"}})
	k.set(t, &pb.CredentialSet{Kind: "secret", Name: "not-asked", Value: "n"})
	k.set(t, &pb.CredentialSet{Kind: "secret", Name: "anthropic/api-key", Value: "sk-ant"})

	l := &pb.Lease{}
	k.s.LeaseSecrets(t.Context(), d, run("r1", "m1", "codex"), "", []string{"stripe/api-key", "other-machine", "this-machine", "other-agent", "anthropic/api-key", "never-stored"}, l)

	if len(l.Env) != 2 || l.Env["STRIPE_API_KEY"] != "new-value" || l.Env["THIS_MACHINE"] != "y" {
		t.Fatalf("leased env = %v, want the newest value and the secret scoped to this computer", l.Env)
	}
	c := k.one(t, "secret", "stripe/api-key")
	if len(c.Leases) != 1 || c.Leases[0].Run != "r1" || c.Leases[0].Harness != "codex" || c.Leases[0].MachineName != "name of m1" {
		t.Fatalf("leases of the secret = %v", c.Leases)
	}
	if left := c.Leases[0].ExpiresMs - time.Now().UnixMilli(); left < 3500_000 || left > 3600_000 {
		t.Fatalf("the lease ends in %d ms, want the credential's hour", left)
	}
	if c := k.one(t, "secret", "other-agent"); len(c.Leases) != 0 {
		t.Fatalf("a secret that was not handed out has leases: %v", c.Leases)
	}

	script := &pb.Lease{}
	k.s.LeaseSecrets(t.Context(), d, run("r2", "m1", "script"), "", []string{"anthropic/api-key"}, script)
	if script.Env["ANTHROPIC_API_KEY"] != "sk-ant" {
		t.Fatalf("a script's env = %v, want the secret it named", script.Env)
	}
}

// A project on its computer keeps its runs and threads there: the lease names the thread by the title it came with.
func TestALeaseOfARunTheBrokerDoesNotHoldNamesItsThread(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	d := k.machine(t)
	k.set(t, &pb.CredentialSet{Kind: "secret", Name: "deploy", Value: "v"})
	k.s.LeaseSecrets(t.Context(), d, run("r_elsewhere", "m1", "claude-code"), "start: deploy", []string{"deploy"}, &pb.Lease{})
	c := k.one(t, "secret", "deploy")
	if len(c.Leases) != 1 || c.Leases[0].ThreadTitle != "start: deploy" {
		t.Fatalf("leases = %v, want one naming its thread", c.Leases)
	}
}

func TestLeaseSecretsGivesNothingForNoSecretsOrAnUnknownComputer(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	k.set(t, &pb.CredentialSet{Kind: "secret", Name: "deploy", Value: "v"})
	l := &pb.Lease{}
	k.s.LeaseSecrets(t.Context(), computers.NewMachine("ghost", "ghost", nil), run("r1", "ghost", "codex"), "", []string{"deploy"}, l)
	if l.Env == nil || len(l.Env) != 0 {
		t.Fatalf("env = %v, want an empty map", l.Env)
	}
	d := k.machine(t)
	k.s.LeaseSecrets(t.Context(), d, run("r1", "m1", "codex"), "", nil, l)
	if len(l.Env) != 0 {
		t.Fatalf("env = %v for a thread that names no secret", l.Env)
	}
}

func TestAConnectionBoundToHostsReachesARunAsAConnectorAndAPlainOneAsEnv(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	d := k.machine(t)
	k.set(t, &pb.CredentialSet{Kind: "connection", Name: "stripe", Description: "Stripe", Hosts: []string{"api.stripe.com"}, Values: []*pb.CredentialValue{{Key: "STRIPE_KEY", Value: "sk"}}})
	k.set(t, &pb.CredentialSet{Kind: "connection", Name: "db", Description: "Database", Plain: true, Values: []*pb.CredentialValue{{Key: "DB_PASSWORD", Value: "pw"}}})

	l := &pb.Lease{}
	k.s.LeaseSecrets(t.Context(), d, run("r1", "m1", "codex"), "", []string{"stripe", "db"}, l)

	if len(l.Env) != 1 || l.Env["DB_PASSWORD"] != "pw" {
		t.Fatalf("env = %v, want only the plain connection's value", l.Env)
	}
	if len(l.Connectors) != 1 {
		t.Fatalf("connectors = %v", l.Connectors)
	}
	if c := l.Connectors[0]; c.Name != "stripe" || !slices.Equal(c.Hosts, []string{"api.stripe.com"}) || c.Values["STRIPE_KEY"] != "sk" || len(c.Values) != 1 {
		t.Fatalf("connector = %v", c)
	}
	if c := k.one(t, "connection", "stripe"); len(c.Leases) != 1 {
		t.Fatalf("leases of the connection = %v", c.Leases)
	}
}

func TestRevokeEndsLeasesCancelsTheirLiveRunsAndDeletesWhenAsked(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	d := k.machine(t)
	k.set(t, &pb.CredentialSet{Kind: "secret", Name: "deploy", Value: "v"})
	for _, r := range []store.Run{run("r-live", "m1", "codex"), run("r-done", "m1", "codex"), run("r-unknown", "m1", "codex")} {
		k.s.LeaseSecrets(t.Context(), d, r, "", []string{"deploy"}, &pb.Lease{})
	}
	done := run("r-done", "m1", "codex")
	done.State = "finished"
	k.h.runs["r-live"], k.h.runs["r-done"] = run("r-live", "m1", "codex"), done

	if err := k.s.Revoke(t.Context(), k.me, &pb.CredentialRevoke{Kind: "secret", Name: "deploy"}); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if !slices.Equal(k.h.cancelled, []string{"r-live"}) {
		t.Fatalf("cancelled = %v, want only the run that is still going", k.h.cancelled)
	}
	c := k.one(t, "secret", "deploy")
	if c == nil || len(c.Leases) != 0 {
		t.Fatalf("after Revoke: %v, want the credential kept with no live lease", c)
	}
	if want := "u1 credential.revoke secret/deploy no"; !slices.Contains(k.h.audits, want) {
		t.Fatalf("audit = %v, want %q", k.h.audits, want)
	}

	if err := k.s.Revoke(t.Context(), k.me, &pb.CredentialRevoke{Kind: "secret", Name: "deploy", Delete: true}); err != nil {
		t.Fatalf("Revoke and delete: %v", err)
	}
	if c := k.one(t, "secret", "deploy"); c != nil {
		t.Fatalf("the credential is still listed: %v", c)
	}
	if _, err := k.s.lease.Named(t.Context(), "secret", "deploy"); err == nil {
		t.Fatal("the deleted credential's value can still be read")
	}
	if len(k.h.cancelled) != 1 {
		t.Fatalf("cancelled = %v, want no run cancelled twice", k.h.cancelled)
	}
}

func TestScopesAreEverySecretARunCanHaveWithoutTheGitHubToken(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	k.set(t, &pb.CredentialSet{Kind: "secret", Name: "b", Value: "2"})
	k.set(t, &pb.CredentialSet{Kind: "secret", Name: "a", Value: "1"})
	k.set(t, &pb.CredentialSet{Kind: "github_token", Value: "ghp_x"})
	var names []string
	for _, r := range k.s.Scopes(t.Context()) {
		names = append(names, r.Name)
	}
	if !slices.Equal(names, []string{"a", "b"}) {
		t.Fatalf("scopes = %v, want a and b", names)
	}
}

// "Ask each time" decided nothing and is gone (v1.67): the column is dropped and a credential lists without it.
func TestCredentialsHaveNoAskEachTime(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	var n int
	if err := k.pool.QueryRow(t.Context(), `SELECT count(*) FROM information_schema.columns
		WHERE table_name = 'credentials' AND column_name = 'ask_each_time'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("ask_each_time columns = %d, %v", n, err)
	}
	k.set(t, &pb.CredentialSet{Kind: "secret", Name: "db", Value: "pg-0123456789ab", Machines: []string{"mac"}, LeaseS: 600})
	c := k.one(t, "secret", "db")
	if c == nil || c.LeaseS != 600 || !slices.Equal(c.Machines, []string{"mac"}) {
		t.Fatalf("listed = %v", c)
	}
	if b, _ := protojson.Marshal(c); strings.Contains(string(b), "ask") {
		t.Fatalf("the list still names it: %s", b)
	}
}
