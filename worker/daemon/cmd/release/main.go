// Command release makes the offline release key and signs a folder of daemon binaries for self-update.
//
//	release keygen -out release.key          writes the private key (keep it offline) and prints the public key
//	release sign -key release.key -version 1.2.0 <downloads>
//	                                          writes release.json (version, sha256 per daemon-<os>-<arch>) and its signature
//
// Daemons pin the public key when they are installed (built in with -ldflags, or `daemon pair -release-key`); the
// broker only serves the signed files and can never sign one itself.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	binName = regexp.MustCompile(`^daemon-[a-z]+-[a-z0-9]+(\.exe)?$`)
	semver  = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	switch os.Args[1] {
	case "keygen":
		out := fs.String("out", "release.key", "where to write the private key")
		_ = fs.Parse(os.Args[2:])
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		check(err)
		check(os.WriteFile(*out, []byte(base64.StdEncoding.EncodeToString(priv.Seed())+"\n"), 0o600))
		fmt.Println(base64.StdEncoding.EncodeToString(pub))
	case "sign":
		keyFile := fs.String("key", "release.key", "the private key from keygen")
		version := fs.String("version", "", "the version these binaries report, e.g. 1.2.0")
		_ = fs.Parse(os.Args[2:])
		if fs.NArg() != 1 || !semver.MatchString(*version) {
			usage()
		}
		raw, err := os.ReadFile(*keyFile)
		check(err)
		seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
		check(err)
		if len(seed) != ed25519.SeedSize {
			check(fmt.Errorf("%s is not a release key", *keyFile))
		}
		dir := fs.Arg(0)
		ents, err := os.ReadDir(dir)
		check(err)
		files := map[string]string{}
		for _, e := range ents {
			if e.IsDir() || !binName.MatchString(e.Name()) {
				continue
			}
			f, err := os.Open(filepath.Join(dir, e.Name()))
			check(err)
			h := sha256.New()
			_, err = io.Copy(h, f)
			_ = f.Close()
			check(err)
			files[e.Name()] = hex.EncodeToString(h.Sum(nil))
		}
		if len(files) == 0 {
			check(fmt.Errorf("no daemon-<os>-<arch> binaries in %s", dir))
		}
		manifest, _ := json.MarshalIndent(map[string]any{"version": *version, "files": files}, "", "  ")
		sig := ed25519.Sign(ed25519.NewKeyFromSeed(seed), manifest)
		check(os.WriteFile(filepath.Join(dir, "release.json"), manifest, 0o644))                                                //nolint:gosec // G306: published with the downloads
		check(os.WriteFile(filepath.Join(dir, "release.json.sig"), []byte(base64.StdEncoding.EncodeToString(sig)+"\n"), 0o644)) //nolint:gosec // G306: published with the downloads
		fmt.Printf("signed %d binaries as %s\n", len(files), *version)
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  release keygen -out release.key
  release sign -key release.key -version 1.2.0 <downloads folder>`)
	os.Exit(2)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
