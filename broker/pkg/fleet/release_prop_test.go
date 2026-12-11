package fleet

import (
	"crypto/ed25519"
	"encoding/base64"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

var propNames = []string{"daemon-linux-amd64", "daemon-darwin-arm64", "daemon-windows-amd64.exe", "notes.txt", "daemon-plan9-x"}

// Bug: the broker served whatever its downloads folder held and the scripts ran it (H1); fixed by the release check.
// Property: whatever the folder holds, every binary served has the sha256 its scripts carry, and without
// -unsigned-downloads it is the one a release signed by the release key names.
func TestOnlyCheckedFilesAreServed(t *testing.T) {
	t.Parallel()
	base, runs := t.TempDir(), 0
	rapid.Check(t, func(rt *rapid.T) {
		dir := filepath.Join(base, strconv.Itoa(runs))
		runs++
		if err := os.Mkdir(dir, 0o700); err != nil {
			rt.Fatal(err)
		}
		bins := map[string]string{}
		for _, n := range propNames {
			if rapid.Bool().Draw(rt, "has "+n) {
				bins[n] = rapid.StringN(0, 40, -1).Draw(rt, "body "+n)
			}
		}
		signer := rapid.SampledFrom([]string{"none", "release", "other"}).Draw(rt, "signer")
		// signedBy is what a release signed by the release key says each binary must be.
		signedBy := map[string]string{}
		writeBins(rt, dir, bins)
		listed := map[string]string{}
		for n, b := range bins {
			if downloadName.MatchString(n) {
				listed[n] = b
			}
		}
		if signer != "none" && len(listed) > 0 {
			key := otherKey
			if signer == "release" {
				key = releaseKey
				for n, b := range listed {
					signedBy[n] = sum([]byte(b))
				}
			}
			signFolder(rt, dir, key, "1.0.0", listed)
		}
		for _, n := range propNames {
			if _, ok := bins[n]; ok && rapid.IntRange(0, 5).Draw(rt, "change "+n) == 0 {
				appendTo(rt, filepath.Join(dir, n), "changed")
			}
		}
		if rapid.IntRange(0, 9).Draw(rt, "change the manifest") == 0 {
			if _, err := os.Stat(filepath.Join(dir, "release.json")); err == nil {
				appendTo(rt, filepath.Join(dir, "release.json"), " ")
			}
		}
		var key ed25519.PublicKey
		if rapid.IntRange(0, 4).Draw(rt, "broker has the key") > 0 {
			key = releasePub
		}
		unsigned := rapid.Bool().Draw(rt, "unsigned allowed")
		s := installs(InstallConfig{PublicURL: "https://app.example.com", DownloadDir: dir, ReleaseKey: key, Unsigned: unsigned})
		sh, ps1 := script(s.Script), script(s.PowerShell)

		for _, n := range append(propNames, "release.json", "release.json.sig", "../release.json") {
			w := download(s, n)
			if w.Code != http.StatusOK {
				continue
			}
			body := w.Body.Bytes()
			switch n {
			case "release.json":
				sig, _ := os.ReadFile(filepath.Join(dir, "release.json.sig"))
				raw, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
				if !ed25519.Verify(releasePub, body, raw) {
					rt.Fatalf("served a manifest the release key did not sign")
				}
				continue
			case "release.json.sig":
				continue
			}
			got := sum(body)
			osArch, exe := strings.CutSuffix(strings.TrimPrefix(n, "daemon-"), ".exe")
			carried := strings.Contains(sh, "  "+osArch+") sum="+got+" ;;")
			if exe {
				carried = strings.Contains(ps1, "'"+strings.TrimPrefix(osArch, "windows-")+"' = '"+got+"'")
			}
			if !carried {
				rt.Fatalf("%s served with a sha256 its script does not carry", n)
			}
			if !unsigned && signedBy[n] != got {
				rt.Fatalf("%s served without -unsigned-downloads, and not as a release signed by the release key names it", n)
			}
		}
	})
}
