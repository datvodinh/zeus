package policy

import (
	"bytes"
	"strings"
	"testing"
)

func TestPolicyFileRoundTrips(t *testing.T) {
	f := File{
		Mode:    "ask_installs",
		Network: Network{ListedOnly: true, Blocked: []string{"evil.example"}},
		Rules:   []Rule{{Effect: Allow, Action: []string{"shell"}, Cmd: "npm test", Harness: []string{"claude-code"}, ExpiresMs: 1_800_000_000_000, ID: "rule_1", CreatedBy: "Ann"}},
	}
	body := f.Render()
	for _, want := range []string{"mode: ask_installs", "only_listed_hosts: true", "- evil.example", "cmd: npm test", "expires: \"2027-01-15T"} {
		if !strings.Contains(string(body), want) {
			t.Fatalf("no %q in:\n%s", want, body)
		}
	}
	got, err := ParseFile(body)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Render(), body) {
		t.Fatalf("not the same file again:\n%s\nvs\n%s", got.Render(), body)
	}
}

func TestPolicyFileCannotLoosenTheShortList(t *testing.T) {
	f, err := ParseFile([]byte("mode: auto\nnetwork:\n  only_listed_hosts: false\nrules:\n  - effect: allow\n    firm: true\n    action: [shell]\n    cmd: \"git push --force*\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	res := Decide(ForFile(f), Request{Action: "shell", Detail: "git push --force origin main"})
	if res.Effect != Deny {
		t.Fatalf("a force push under a file that allows it: %s", res.Effect)
	}
	if _, err := ParseFile([]byte("rules:\n  - effect: maybe\n")); err == nil {
		t.Fatal("an unknown effect was taken")
	}
	if f, _ := ParseFile([]byte("mode: whatever\n")); f.Mode != "auto" {
		t.Fatalf("an unknown mode is %q", f.Mode)
	}
}
