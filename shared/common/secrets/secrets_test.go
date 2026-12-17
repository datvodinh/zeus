package secrets

import (
	"slices"
	"strings"
	"testing"
)

func TestMatchRecognisesEachSecretShape(t *testing.T) {
	t.Parallel()
	a20 := strings.Repeat("a", 20)
	cases := map[string]string{
		"rsa private key":     "-----BEGIN RSA PRIVATE KEY-----\nMIIE",
		"openssh private key": "-----BEGIN OPENSSH PRIVATE KEY-----",
		"bare private key":    "-----BEGIN PRIVATE KEY-----",
		"anthropic":           "key sk-ant-api03-abcdEFGH",
		"openrouter":          "sk-or-v1-abcdefgh",
		"openai":              "sk-" + a20,
		"openai project":      "sk-proj-" + a20,
		"github token":        "ghp_" + a20,
		"github server token": "ghs_" + a20,
		"github fine grained": "github_pat_" + a20,
		"aws key id":          "AKIAIOSFODNN7EXAMPLE",
		"slack":               "xoxb-1234567890",
		"google":              "AIza" + strings.Repeat("b", 35),
		"inside other text":   "export TOKEN=\"ghp_" + a20 + "\" # do not share",
	}
	for name, in := range cases {
		if !Match([]byte(in)) {
			t.Errorf("%s: %q was not recognised", name, in)
		}
	}
}

func TestMatchLetsOrdinaryTextThrough(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"empty":                  "",
		"prose":                  "the secret to good tests is small cases",
		"public key":             "-----BEGIN PUBLIC KEY-----",
		"certificate":            "-----BEGIN CERTIFICATE-----",
		"anthropic too short":    "sk-ant-abc",
		"openai too short":       "sk-" + strings.Repeat("a", 19),
		"github unknown letter":  "ghx_" + strings.Repeat("a", 20),
		"github too short":       "ghp_" + strings.Repeat("a", 19),
		"aws lower case":         "AKIAiosfodnn7example",
		"aws too short":          "AKIAIOSFODNN7EXAMPL",
		"slack unknown letter":   "xoxz-1234567890",
		"google too short":       "AIza" + strings.Repeat("b", 34),
		"the word sk and a dash": "task-list of things",
	}
	for name, in := range cases {
		if Match([]byte(in)) {
			t.Errorf("%s: %q was taken for a secret", name, in)
		}
	}
}

func TestMatchTakesBinaryAndLargeInput(t *testing.T) {
	t.Parallel()
	big := make([]byte, 256<<10)
	for i := range big {
		big[i] = byte(i)
	}
	if Match(big[:256]) {
		t.Fatal("the byte values 0..255 were taken for a secret")
	}
	if !Match(slices.Concat(big, []byte("ghp_"+strings.Repeat("Z", 20)))) {
		t.Fatal("a token after 256 KB of bytes was missed")
	}
}

func TestIndexIsWhereTheFirstSecretStarts(t *testing.T) {
	t.Parallel()
	in := []byte("line one\nkey = ghp_" + strings.Repeat("a", 20) + "\n")
	if got := Index(in); got != len("line one\nkey = ") {
		t.Errorf("Index = %d, want %d", got, len("line one\nkey = "))
	}
	if got := Index([]byte("nothing here")); got != -1 {
		t.Errorf("Index of clean text = %d, want -1", got)
	}
}
