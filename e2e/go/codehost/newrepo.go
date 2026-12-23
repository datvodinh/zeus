package codehost

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// NewRepo makes owner/name on the host with one commit on main, as GitHub's "add a README" does. It writes the
// repository's files itself: every test makes one, git takes a dozen processes for it, and on a hosted Mac under the
// iPhone's simulator starting one can take seconds.
func (g *Host) NewRepo(name string) string {
	g.t.Helper()
	if err := seedRepo(filepath.Join(g.Root, g.Owner, name+".git"), "# "+name+"\n"); err != nil {
		g.t.Fatalf("make %s/%s: %v", g.Owner, name, err)
	}
	return g.Owner + "/" + name
}

// seedRepo writes a bare repository at dir whose main has one commit with this README.md.
func seedRepo(dir, readme string) error {
	for _, d := range []string{"objects/info", "objects/pack", "refs/heads", "refs/tags"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
			return err
		}
	}
	blob, err := putObject(dir, "blob", []byte(readme))
	if err != nil {
		return err
	}
	tree, err := putObject(dir, "tree", append([]byte("100644 README.md\x00"), blob...))
	if err != nil {
		return err
	}
	who := fmt.Sprintf("seed <seed@example.com> %d +0000", time.Now().Unix())
	commit, err := putObject(dir, "commit", fmt.Appendf(nil, "tree %x\nauthor %s\ncommitter %s\n\nfirst\n", tree, who, who))
	if err != nil {
		return err
	}
	// HEAD is last: git takes the folder for a repository once it is there.
	for _, f := range [][2]string{
		{"config", "[core]\n\trepositoryformatversion = 0\n\tfilemode = true\n\tbare = true\n[http]\n\treceivepack = true\n"},
		{"refs/heads/main", hex.EncodeToString(commit) + "\n"},
		{"HEAD", "ref: refs/heads/main\n"},
	} {
		if err := os.WriteFile(filepath.Join(dir, f[0]), []byte(f[1]), 0o600); err != nil {
			return err
		}
	}
	return nil
}

// putObject writes a loose object and returns its name, which git takes from its SHA-1.
func putObject(dir, kind string, body []byte) ([]byte, error) {
	raw := append(fmt.Appendf(nil, "%s %d\x00", kind, len(body)), body...)
	sum := sha1.Sum(raw)
	var packed bytes.Buffer
	z := zlib.NewWriter(&packed)
	if _, err := z.Write(raw); err != nil {
		return nil, err
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	id := hex.EncodeToString(sum[:])
	if err := os.MkdirAll(filepath.Join(dir, "objects", id[:2]), 0o700); err != nil {
		return nil, err
	}
	return sum[:], os.WriteFile(filepath.Join(dir, "objects", id[:2], id[2:]), packed.Bytes(), 0o600)
}
