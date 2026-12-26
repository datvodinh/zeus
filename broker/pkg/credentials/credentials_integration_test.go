//go:build integration

package credentials

import (
	"context"
	"slices"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/broker/pkg/auth"
	"example.com/app/broker/pkg/lease"
	"example.com/app/broker/pkg/lease/baotest"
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
	// disallowed and dropped are "<thread or project>|<name>", as asked of each project's computer.
	disallowed []string
	dropped    []string
}

func (h *host) Disallow(_ context.Context, thread, name string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.disallowed = append(h.disallowed, thread+"|"+name)
	return nil
}

func (h *host) DropFromSchedules(_ context.Context, project, name string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.dropped = append(h.dropped, project+"|"+name)
	return nil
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
	bao  *baotest.KV
	me   auth.Identity
}

func newKit(t *testing.T) *kit {
	t.Helper()
	pool := dbtest.Pool(t)
	q := store.New(pool)
	bao := baotest.New(t)
	l, err := lease.Open(t.Context(), "w1", lease.Keys{Addr: bao.URL, TokenFile: bao.TokenFile, KV: "secret"})
	if err != nil {
		t.Fatalf("lease: %v", err)
	}
	h := &host{replaced: make(chan struct{}, 16), runs: map[string]store.Run{}}
	return &kit{s: New(q, l, h), h: h, pool: pool, bao: bao, me: auth.Identity{UserID: "u1"}}
}

func (k *kit) set(t *testing.T, c *pb.CredentialSet) {
	t.Helper()
	if err := k.s.Set(t.Context(), k.me, c); err != nil {
		t.Fatalf("Set %s %s: %v", c.Kind, c.Name, err)
	}
	<-k.h.replaced
}

func (k *kit) one(t *testing.T, name string) *pb.CredentialInfo {
	t.Helper()
	all, err := k.s.List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, c := range all.Credentials {
		if c.Kind == "connection" && c.Name == name {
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

// conn is a connection with one value and no hosts, as one kind moved every env var and secret.
func conn(name, key, value string) *pb.CredentialSet {
	return &pb.CredentialSet{
		Kind: "connection", Name: name, Description: "What " + name + " is for",
		Values: []*pb.CredentialValue{{Key: key, Value: value}},
	}
}

func run(id, machine string) store.Run {
	return store.Run{ID: id, MachineID: pgtype.Text{String: machine, Valid: true}, Harness: "codex", State: "running"}
}

func TestLeaseSecretsGivesNothingForNoSecretsOrAnUnknownComputer(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	k.set(t, conn("deploy", "DEPLOY", "v"))
	l := &pb.Lease{}
	if err := k.s.LeaseSecrets(t.Context(), computers.NewMachine("ghost", "ghost", nil), run("r1", "ghost"), "", []string{"deploy"}, l); err != nil {
		t.Fatal(err)
	}
	if l.Env == nil || len(l.Env) != 0 {
		t.Fatalf("env = %v, want an empty map", l.Env)
	}
	d := k.machine(t)
	if err := k.s.LeaseSecrets(t.Context(), d, run("r1", "m1"), "", nil, l); err != nil {
		t.Fatal(err)
	}
	if len(l.Env) != 0 {
		t.Fatalf("env = %v for a thread that names no secret", l.Env)
	}
	away, cancel := context.WithCancel(t.Context())
	cancel()
	if err := k.s.LeaseSecrets(away, d, run("r1", "m1"), "", []string{"deploy"}, l); err == nil {
		t.Fatal("a computer that could not be looked up is taken for an unknown one, and its run goes without its secrets")
	}
}

func TestRevokeEndsLeasesCancelsTheirLiveRunsAndDeletesWhenAsked(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	d := k.machine(t)
	k.set(t, conn("deploy", "DEPLOY", "v"))
	for _, r := range []store.Run{run("r-live", "m1"), run("r-done", "m1"), run("r-unknown", "m1")} {
		if err := k.s.LeaseSecrets(t.Context(), d, r, "", []string{"deploy"}, &pb.Lease{}); err != nil {
			t.Fatal(err)
		}
	}
	done := run("r-done", "m1")
	done.State = "finished"
	k.h.runs["r-live"], k.h.runs["r-done"] = run("r-live", "m1"), done

	if err := k.s.Revoke(t.Context(), k.me, &pb.CredentialRevoke{Kind: "connection", Name: "deploy"}); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if !slices.Equal(k.h.cancelled, []string{"r-live"}) {
		t.Fatalf("cancelled = %v, want only the run that is still going", k.h.cancelled)
	}
	c := k.one(t, "deploy")
	if c == nil || len(c.Leases) != 0 {
		t.Fatalf("after Revoke: %v, want the credential kept with no live lease", c)
	}
	if want := "u1 credential.revoke connection/deploy no"; !slices.Contains(k.h.audits, want) {
		t.Fatalf("audit = %v, want %q", k.h.audits, want)
	}

	if err := k.s.Revoke(t.Context(), k.me, &pb.CredentialRevoke{Kind: "connection", Name: "deploy", Delete: true}); err != nil {
		t.Fatalf("Revoke and delete: %v", err)
	}
	if c := k.one(t, "deploy"); c != nil {
		t.Fatalf("the credential is still listed: %v", c)
	}
	if v, err := k.s.lease.Values(t.Context(), "connection", "deploy"); err == nil && len(v) > 0 {
		t.Fatal("the deleted credential's value can still be read")
	}
	if len(k.h.cancelled) != 1 {
		t.Fatalf("cancelled = %v, want no run cancelled twice", k.h.cancelled)
	}
}
