package vault

import (
	"context"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/broker/pkg/lease/baotest"
)

// A connection's name went into OpenBao's URL as it was, so "stripe?x" read, overwrote and deleted the secret of
// "stripe"; each part of the path is escaped now. Property: whatever two different names, each a path the workspace
// allows, writing one never changes what the other reads.
func TestANameNeverReachesAnotherNamesSecret(t *testing.T) {
	f := baotest.New(t)
	kv := &KV{Addr: f.URL, TokenFile: f.TokenFile, Mount: "secret", Prefix: "workspaces/w1"}
	ctx := context.Background()
	part := rapid.StringMatching(`[a-z?#%;&= +.~-]{1,6}`)
	rapid.Check(t, func(rt *rapid.T) {
		a := "connectors/" + strings.Join(rapid.SliceOfN(part, 1, 3).Draw(rt, "a"), "/")
		b := "connectors/" + strings.Join(rapid.SliceOfN(part, 1, 3).Draw(rt, "b"), "/")
		if _, err := kv.full(a); a == b || err != nil {
			rt.Skip("the same name, or one the workspace refuses")
		}
		if _, err := kv.full(b); err != nil {
			rt.Skip("a name the workspace refuses")
		}
		if err := kv.Put(ctx, a, map[string]string{"V": "a"}); err != nil {
			rt.Fatal(err)
		}
		if err := kv.Put(ctx, b, map[string]string{"V": "b"}); err != nil {
			rt.Fatal(err)
		}
		if got, err := kv.Get(ctx, a); err != nil || got["V"] != "a" {
			rt.Fatalf("%q reads %v (%v) after %q was written", a, got, err, b)
		}
		if err := kv.Delete(ctx, b); err != nil {
			rt.Fatal(err)
		}
		if got, err := kv.Get(ctx, a); err != nil || got["V"] != "a" {
			rt.Fatalf("%q reads %v (%v) after %q was deleted", a, got, err, b)
		}
		_ = kv.Delete(ctx, a)
	})
}
