package vault

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"example.com/app/broker/pkg/lease/baotest"
)

func newKV(t *testing.T) (*KV, *baotest.KV) {
	t.Helper()
	f := baotest.New(t)
	return &KV{Addr: f.URL, TokenFile: f.TokenFile, Mount: "secret", Prefix: "workspaces/w1"}, f
}

func TestKVWritesASecretWholeAndReadsItBack(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kv, f := newKV(t)
	if err := kv.Put(ctx, "connectors/stripe", map[string]string{"STRIPE_KEY": "sk", "HOOK": "wh"}); err != nil {
		t.Fatal(err)
	}
	if got := f.Secret("workspaces/w1/connectors/stripe"); len(got) != 2 || got["STRIPE_KEY"] != "sk" {
		t.Fatalf("the store holds %v", got)
	}
	if err := kv.Put(ctx, "connectors/stripe", map[string]string{"STRIPE_KEY": "sk2"}); err != nil {
		t.Fatal(err)
	}
	got, err := kv.Get(ctx, "connectors/stripe")
	if err != nil || len(got) != 1 || got["STRIPE_KEY"] != "sk2" {
		t.Fatalf("read %v, %v; want the newest whole secret", got, err)
	}
	if got, err := kv.Get(ctx, "connectors/none"); err != nil || got != nil {
		t.Fatalf("a secret never written: %v, %v; want nothing and no error", got, err)
	}
	if err := kv.Delete(ctx, "connectors/stripe"); err != nil {
		t.Fatal(err)
	}
	if got, _ := kv.Get(ctx, "connectors/stripe"); got != nil || f.Secret("workspaces/w1/connectors/stripe") != nil {
		t.Fatalf("after Delete: %v", got)
	}
}

func TestKVPathsStayUnderTheWorkspace(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kv, _ := newKV(t)
	for _, p := range []string{"", "../w2/connectors/x", "connectors/../../w2/x", "/abs"} {
		if err := kv.Put(ctx, p, map[string]string{"A": "b"}); err == nil {
			t.Errorf("put at %q was not refused", p)
		}
	}
}

func TestKVRefusalsNeverCarryAValue(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kv, f := newKV(t)
	f.SetDown(true)
	err := kv.Put(ctx, "connectors/x", map[string]string{"K": "secret-value-123"})
	if err == nil || strings.Contains(err.Error(), "secret-value-123") || !strings.Contains(err.Error(), "sealed") {
		t.Fatalf("a refused put: %v", err)
	}
	if _, err := kv.Get(ctx, "connectors/x"); err == nil {
		t.Fatal("a read from a store that is down did not fail")
	}
	f.SetDown(false)
	if err := os.WriteFile(kv.TokenFile, []byte("wrong"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := kv.Check(ctx); err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("a wrong token: %v", err)
	}
}

func TestKVCheckWritesReadsAndKeepsItsProbe(t *testing.T) {
	t.Parallel()
	kv, f := newKV(t)
	if err := kv.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	if f.Secret("workspaces/w1/check") == nil {
		t.Fatalf("no probe at the workspace's check path: %v", f.Paths())
	}
}

func TestKVPatchBrokerKeepsTheOtherSettings(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kv, f := newKV(t)
	if err := kv.Put(ctx, "check", map[string]string{"ok": "ok"}); err != nil {
		t.Fatal(err)
	}
	if err := kv.PatchBroker(ctx, map[string]string{"BROKER_A": "1"}); err != nil {
		t.Fatal(err)
	}
	if err := kv.PatchBroker(ctx, map[string]string{"BROKER_B": "2"}); err != nil {
		t.Fatal(err)
	}
	got := f.Secret("broker")
	if len(got) != 2 || got["BROKER_A"] != "1" || got["BROKER_B"] != "2" {
		t.Fatalf("secret/broker holds %v; want both patches", got)
	}
}

func TestKVAsksWhetherTheBrokerMayPatchItsSettings(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kv, f := newKV(t)
	if err := kv.CanPatchBroker(ctx); err != nil {
		t.Fatalf("a policy with patch: %v", err)
	}
	f.SetReadOnlyBroker(true)
	if err := kv.CanPatchBroker(ctx); err == nil {
		t.Fatal("a read-only policy was taken for one that may patch")
	}
	if err := kv.PatchBroker(ctx, map[string]string{"BROKER_A": "1"}); err == nil || f.Secret("broker") != nil {
		t.Fatalf("a patch the policy refuses was written: %v", err)
	}
}

func TestKVWritesOnlyOverTheVersionItRead(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kv, f := newKV(t)
	got, v, err := kv.GetAt(ctx, "connectors/stripe")
	if err != nil || got != nil || v != 0 {
		t.Fatalf("a secret never written: %v, version %d, %v", got, v, err)
	}
	if err := kv.PutAt(ctx, "connectors/stripe", map[string]string{"A": "1"}, 0); err != nil {
		t.Fatalf("a first write: %v", err)
	}
	if err := kv.PutAt(ctx, "connectors/stripe", map[string]string{"A": "2"}, 0); !errors.Is(err, ErrChanged) {
		t.Fatalf("a second first write = %v; want ErrChanged", err)
	}
	f.Write("workspaces/w1/connectors/stripe", map[string]string{"A": "other"})
	if err := kv.PutAt(ctx, "connectors/stripe", map[string]string{"A": "3"}, 1); !errors.Is(err, ErrChanged) {
		t.Fatalf("a write over a version another wrote since = %v; want ErrChanged", err)
	}
	got, v, err = kv.GetAt(ctx, "connectors/stripe")
	if err != nil || got["A"] != "other" || v != 2 {
		t.Fatalf("after the refused writes: %v, version %d, %v", got, v, err)
	}
	if err := kv.PutAt(ctx, "connectors/stripe", map[string]string{"A": "4"}, v); err != nil {
		t.Fatalf("a write over the version read: %v", err)
	}
}

func TestKVKeepsANameWithURLCharactersInASecretOfItsOwn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	kv, f := newKV(t)
	if err := kv.Put(ctx, "connectors/stripe", map[string]string{"A": "plain"}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"stripe?x=1", "stripe#frag", "stripe%2Fx", "stripe x", "stripe;x"} {
		if err := kv.Put(ctx, "connectors/"+name, map[string]string{"A": name}); err != nil {
			t.Fatalf("put %q: %v", name, err)
		}
		if got := f.Secret("workspaces/w1/connectors/" + name); got["A"] != name {
			t.Fatalf("%q is not in a secret of its own: %v", name, f.Paths())
		}
	}
	if got, err := kv.Get(ctx, "connectors/stripe"); err != nil || got["A"] != "plain" {
		t.Fatalf("stripe holds %v, %v after the others were written", got, err)
	}
}
