package checkpoint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNameSecretGoesByTheFileNameWhereverTheFileIs(t *testing.T) {
	t.Parallel()
	secret := []string{
		".env", ".env.local", "app/.env.production", "deploy.pem", "tls/server.key", "cert.p12", "AuthKey.p8", "id.pfx",
		"release.keystore", "store.jks", "id_rsa", "id_rsa.pub", ".ssh/id_ed25519", "id_ecdsa-old", ".npmrc", ".pypirc",
		".netrc", "credentials.json", "aws/credentials", "prod.tfstate", "secrets.yaml", "config/secrets.json",
	}
	for _, name := range secret {
		if !NameSecret(name) {
			t.Errorf("%q is not treated as a secret", name)
		}
	}
	plain := []string{
		"main.go", "README.md", "env", "environment.ts", "x.env", "pem", "key.txt", "keys/readme.md", "my_id_rsa",
		"credentials.yaml", "secrets", "tfstate", ".env/readme.md", "",
	}
	for _, name := range plain {
		if NameSecret(name) {
			t.Errorf("%q is treated as a secret", name)
		}
	}
}

func TestScannerTextFindsSecretShapesAndKnownValuesOfEightBytesOrMore(t *testing.T) {
	t.Parallel()
	sc := Scanner{Known: [][]byte{[]byte("hunter2-long-value"), []byte("short"), nil}}
	cases := []struct {
		name, text string
		want       bool
	}{
		{"plain text", "nothing to see", false},
		{"empty", "", false},
		{"a private key", "-----BEGIN RSA PRIVATE KEY-----\nMIIE", true},
		{"a token shape", "token ghp_" + strings.Repeat("a", 20), true},
		{"a known value", "password=hunter2-long-value;", true},
		{"a known value cut short", "password=hunter2-long-valu", false},
		{"a known value under eight bytes is too common to flag", "a short word", false},
	}
	for _, c := range cases {
		if got := sc.Text([]byte(c.text)); got != c.want {
			t.Errorf("%s: Text = %v, want %v", c.name, got, c.want)
		}
	}
	if (Scanner{}).Text([]byte("hunter2-long-value")) {
		t.Error("a scanner with no known values flagged one")
	}
}

func TestScannerFileGoesByNameThenByContents(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	sc := Scanner{Known: [][]byte{[]byte("hunter2-long-value")}}
	write(t, dir, "notes.txt", "nothing")
	write(t, dir, "config.yaml", "password: hunter2-long-value")
	write(t, dir, ".env", "")
	cases := []struct {
		rel  string
		want bool
	}{
		{"notes.txt", false},
		{"config.yaml", true},
		{".env", true},
		{"missing.txt", false},
		{"missing.pem", true},
	}
	for _, c := range cases {
		if got := sc.File(filepath.Join(dir, c.rel), c.rel); got != c.want {
			t.Errorf("File(%q) = %v, want %v", c.rel, got, c.want)
		}
	}
}

func TestScannerFileReadsOnlyTheFirstFourMebibytes(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	sc := Scanner{Known: [][]byte{[]byte("hunter2-long-value")}}
	pad := strings.Repeat("x", 4<<20)
	inside := filepath.Join(dir, "inside.bin")
	if err := os.WriteFile(inside, []byte(pad[:len(pad)-18]+"hunter2-long-value"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !sc.File(inside, "inside.bin") {
		t.Error("a value ending at the 4 MiB mark was missed")
	}
	past := filepath.Join(dir, "past.bin")
	if err := os.WriteFile(past, []byte(pad+"hunter2-long-value"), 0o600); err != nil {
		t.Fatal(err)
	}
	if sc.File(past, "past.bin") {
		t.Error("a value past the 4 MiB mark was read")
	}
}
