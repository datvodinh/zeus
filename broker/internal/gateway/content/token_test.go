package content

import (
	"strings"
	"testing"
	"time"
)

func TestATokenOpensOnlyWhatItWasSignedForUntilItExpires(t *testing.T) {
	t.Parallel()
	now := time.Unix(1_800_000_000, 0)
	s := NewSigner()
	s.now = func() time.Time { return now }
	c := Claim{Workspace: "ws1", Project: "p1", Name: "q4-plan", Version: 2, Expires: now.Add(time.Hour).Unix()}
	tok := s.Sign(c)
	if got, err := s.Check(tok); err != nil || got != c {
		t.Fatalf("Check = %+v, %v", got, err)
	}

	payload, mac, _ := strings.Cut(tok, ".")
	other := *s
	other.key = []byte("another broker's key, 32 bytes!!")
	forged := c
	forged.Version = 3
	moved := c
	moved.Workspace = "ws2"
	payloadOf := func(tok string) string { p, _, _ := strings.Cut(tok, "."); return p }
	for name, bad := range map[string]string{
		"another version":                 payloadOf(s.Sign(forged)) + "." + mac,
		"another workspace's payload":     other.Sign(moved),
		"another broker":                  other.Sign(c),
		"a cut mac":                       payload + "." + mac[:10],
		"no mac":                          payload,
		"not base64":                      "!!!." + mac,
		"too long":                        payload + "." + mac + strings.Repeat("a", 1024),
		"empty":                           "",
		"a payload with no workspace":     s.Sign(Claim{Project: "p1", Expires: c.Expires}),
		"another workspace with this mac": payloadOf(s.Sign(moved)) + "." + mac,
	} {
		if got, err := s.Check(bad); err == nil {
			t.Errorf("%s: opened %+v", name, got)
		}
	}

	now = now.Add(time.Hour)
	if _, err := s.Check(tok); err == nil {
		t.Fatal("an expired token still opens its page")
	}
}
