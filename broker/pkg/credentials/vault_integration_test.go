//go:build integration

package credentials

import (
	"errors"
	"strings"
	"testing"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func wantCode(t *testing.T, err error, code, part string) {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != code || !strings.Contains(we.Message, part) {
		t.Fatalf("error = %v, want %s with %q", err, code, part)
	}
}

// Two saves of one connection that read the same values never both write: the second is refused, and the values
// are the first's.
func TestASaveOverValuesSomeoneSavedMeanwhileIsRefused(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	k.set(t, conn("deploy", "DEPLOY", "v1"))
	path := "workspaces/w1/connectors/deploy"
	k.bao.AfterNextRead(path, func() { k.bao.Write(path, map[string]string{"DEPLOY": "theirs", "HOOK": "theirs"}) })
	err := k.s.Set(t.Context(), k.me, &pb.CredentialSet{
		Kind: "connection", Name: "deploy", Description: "What deploy is for",
		Values: []*pb.CredentialValue{{Key: "DEPLOY"}, {Key: "TOKEN", Value: "mine"}},
	})
	wantCode(t, err, "conflict", "changed")
	if got := k.bao.Secret(path); got["DEPLOY"] != "theirs" || got["HOOK"] != "theirs" || got["TOKEN"] != "" {
		t.Fatalf("OpenBao holds %v; want the other save's values untouched", got)
	}
	if keys := k.one(t, "deploy").Keys; len(keys) != 1 || keys[0].Key != "DEPLOY" {
		t.Fatalf("keys after the refused save: %v", keys)
	}
}

// A new connection OpenBao refuses to store is not listed: nothing of it is half made.
func TestANewConnectionOpenBaoRefusesIsNotMade(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	k.bao.SetDown(true)
	if err := k.s.Set(t.Context(), k.me, conn("deploy", "DEPLOY", "v")); err == nil {
		t.Fatal("a save with OpenBao down did not fail")
	}
	if c := k.one(t, "deploy"); c != nil {
		t.Fatalf("listed after a save OpenBao refused: %v", c)
	}
	k.bao.SetDown(false)
	k.set(t, conn("deploy", "DEPLOY", "v"))
	if got := k.bao.Secret("workspaces/w1/connectors/deploy"); got["DEPLOY"] != "v" {
		t.Fatalf("OpenBao holds %v after saving again", got)
	}
}

// A delete OpenBao refuses keeps the connection listed, so deleting it again deletes its values; no value is left in
// OpenBao with nothing in the app to delete it by.
func TestADeleteOpenBaoRefusesKeepsTheConnectionToDeleteAgain(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	k.set(t, conn("deploy", "DEPLOY", "v"))
	k.bao.SetDown(true)
	if err := k.s.Revoke(t.Context(), k.me, &pb.CredentialRevoke{Kind: "connection", Name: "deploy", Delete: true}); err == nil {
		t.Fatal("a delete with OpenBao down did not fail")
	}
	if k.one(t, "deploy") == nil {
		t.Fatal("the connection is gone while its values are still in OpenBao")
	}
	k.bao.SetDown(false)
	if err := k.s.Revoke(t.Context(), k.me, &pb.CredentialRevoke{Kind: "connection", Name: "deploy", Delete: true}); err != nil {
		t.Fatalf("delete again: %v", err)
	}
	if k.one(t, "deploy") != nil || k.bao.Secret("workspaces/w1/connectors/deploy") != nil {
		t.Fatalf("after deleting again: %v", k.bao.Paths())
	}
}

// A run whose thread was allowed a connection OpenBao cannot read gets no lease at all, and says why, rather than
// starting without the values.
func TestALeaseFailsWhenOpenBaoCannotReadAnAllowedConnection(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	d := k.machine(t)
	k.set(t, conn("deploy", "DEPLOY", "v"))
	k.set(t, conn("other", "OTHER", "o"))
	k.bao.SetDown(true)
	l := &pb.Lease{}
	err := k.s.LeaseSecrets(t.Context(), d, run("r1", "m1"), "", []string{"deploy"}, l)
	wantCode(t, err, "unavailable", "deploy")
	if len(l.Env) != 0 || len(k.one(t, "deploy").Leases) != 0 {
		t.Fatalf("env %v, leases %v after a lease that failed", l.Env, k.one(t, "deploy").Leases)
	}
	if err := k.s.LeaseSecrets(t.Context(), d, run("r2", "m1"), "", nil, &pb.Lease{}); err != nil {
		t.Fatalf("a run that names no connection: %v", err)
	}
	k.bao.SetDown(false)
	if err := k.s.LeaseSecrets(t.Context(), d, run("r1", "m1"), "", []string{"deploy"}, l); err != nil || l.Env["DEPLOY"] != "v" {
		t.Fatalf("with OpenBao back: %v, %v", l.Env, err)
	}
}

// A new connection's name is plain parts; one made before the rule, whatever its name, still saves.
func TestOnlyANewConnectionNeedsAPlainName(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	err := k.s.Set(t.Context(), k.me, conn("stripe?live", "STRIPE", "v"))
	wantCode(t, err, "bad_request", "A name is")
	if err := store.New(k.pool).PutCredential(t.Context(), store.PutCredentialParams{Kind: "connection", Name: "old stripe"}); err != nil {
		t.Fatal(err)
	}
	k.set(t, conn("old stripe", "STRIPE", "v"))
	if got := k.bao.Secret("workspaces/w1/connectors/old stripe"); got["STRIPE"] != "v" {
		t.Fatalf("the older connection's values: %v", k.bao.Paths())
	}
}
