package vault

import (
	"context"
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
