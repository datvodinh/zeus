package update

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

var newBinary = []byte("the new daemon binary")

func goodFiles() map[string]string { return map[string]string{binaryName(): sumOf(newBinary)} }

func TestOfferOfANewerSignedReleaseDownloadsItAndHandsItOver(t *testing.T) {
	t.Parallel()
	f := newFixture(t, newBinary)
	f.u.Offer(ctx(t), f.offer(t, "1.3.0", goodFiles()))
	r, ok := f.taken()
	if !ok {
		t.Fatal("the release was not handed over")
	}
	if r.version != "1.3.0" || r.path != f.self+".new" {
		t.Fatalf("release %+v", r)
	}
	if b, _ := os.ReadFile(r.path); !bytes.Equal(b, newBinary) {
		t.Fatalf("the downloaded file holds %q", b)
	}
	if b, _ := os.ReadFile(f.self); string(b) != "the current daemon" {
		t.Fatal("the running binary was touched before the trial")
	}
}

func TestOfferRefusesWithoutDownloading(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		offer func(t *testing.T, f *fixture) *pb.DaemonUpdate
	}{
		{"the same version", func(t *testing.T, f *fixture) *pb.DaemonUpdate { return f.offer(t, "1.2.0", goodFiles()) }},
		{"the same version written with a v", func(t *testing.T, f *fixture) *pb.DaemonUpdate { return f.offer(t, "v1.2.0", goodFiles()) }},
		{"an older patch", func(t *testing.T, f *fixture) *pb.DaemonUpdate { return f.offer(t, "1.1.9", goodFiles()) }},
		{"an older major", func(t *testing.T, f *fixture) *pb.DaemonUpdate { return f.offer(t, "0.9.0", goodFiles()) }},
		{"a version that is not a release", func(t *testing.T, f *fixture) *pb.DaemonUpdate { return f.offer(t, "nightly", goodFiles()) }},
		{"a pre-release tag", func(t *testing.T, f *fixture) *pb.DaemonUpdate { return f.offer(t, "1.3.0-rc1", goodFiles()) }},
		{"no version", func(t *testing.T, f *fixture) *pb.DaemonUpdate { return f.offer(t, "", goodFiles()) }},
		{"no binary for this machine", func(t *testing.T, f *fixture) *pb.DaemonUpdate {
			return f.offer(t, "1.3.0", map[string]string{"daemon-plan9-mips": sumOf(newBinary)})
		}},
		{"no files at all", func(t *testing.T, f *fixture) *pb.DaemonUpdate { return f.offer(t, "1.3.0", nil) }},
		{"a version that failed here before", func(t *testing.T, f *fixture) *pb.DaemonUpdate {
			refuse(f.dir, "1.3.0")
			return f.offer(t, "1.3.0", goodFiles())
		}},
		{"a manifest changed after signing", func(t *testing.T, f *fixture) *pb.DaemonUpdate {
			u := f.offer(t, "1.3.0", goodFiles())
			u.Manifest = bytes.Replace(u.Manifest, []byte("1.3.0"), []byte("1.9.0"), 1)
			return u
		}},
		{"a manifest cut short", func(t *testing.T, f *fixture) *pb.DaemonUpdate {
			u := f.offer(t, "1.3.0", goodFiles())
			u.Manifest = u.Manifest[:len(u.Manifest)/2]
			return u
		}},
		{"a signature by another key", func(t *testing.T, f *fixture) *pb.DaemonUpdate {
			u := f.offer(t, "1.3.0", goodFiles())
			_, other, _ := ed25519.GenerateKey(nil)
			u.Signature = []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(other, u.Manifest)))
			return u
		}},
		{"a signature that is not base64", func(t *testing.T, f *fixture) *pb.DaemonUpdate {
			u := f.offer(t, "1.3.0", goodFiles())
			u.Signature = []byte("!!! not base64 !!!")
			return u
		}},
		{"a signature cut short", func(t *testing.T, f *fixture) *pb.DaemonUpdate {
			u := f.offer(t, "1.3.0", goodFiles())
			u.Signature = u.Signature[:20]
			return u
		}},
		{"no signature", func(t *testing.T, f *fixture) *pb.DaemonUpdate {
			u := f.offer(t, "1.3.0", goodFiles())
			u.Signature = nil
			return u
		}},
		{"an empty offer", func(*testing.T, *fixture) *pb.DaemonUpdate { return &pb.DaemonUpdate{} }},
		{"a signed manifest that is not JSON", func(_ *testing.T, f *fixture) *pb.DaemonUpdate { return f.sign([]byte("version: 1.3.0")) }},
		{"a signed manifest of the wrong shape", func(_ *testing.T, f *fixture) *pb.DaemonUpdate {
			return f.sign([]byte(`{"version":130,"files":["x"]}`))
		}},
		{"a signed empty manifest", func(_ *testing.T, f *fixture) *pb.DaemonUpdate { return f.sign(nil) }},
		{"a signed oversized manifest of junk", func(_ *testing.T, f *fixture) *pb.DaemonUpdate {
			return f.sign(bytes.Repeat([]byte("["), 4<<20))
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, newBinary)
			f.u.Offer(ctx(t), c.offer(t, f))
			if _, ok := f.taken(); ok {
				t.Fatal("the release was handed over")
			}
			if n := f.dl.hits.Load(); n != 0 {
				t.Fatalf("%d downloads for a refused offer", n)
			}
			if fileExists(f.self + ".new") {
				t.Fatal("a file was left beside the binary")
			}
		})
	}
}

func TestOfferIsIgnoredWhenNoReleaseKeyWasPinned(t *testing.T) {
	t.Parallel()
	f := newFixture(t, newBinary)
	u := f.offer(t, "1.3.0", goodFiles())
	if err := os.Remove(filepath.Join(f.dir, "release.pub")); err != nil {
		t.Fatal(err)
	}
	f.u.Offer(ctx(t), u)
	if _, ok := f.taken(); ok || f.dl.hits.Load() != 0 {
		t.Fatal("an update was taken with self-update off")
	}
}

func TestOfferRefusesADownloadThatIsNotTheSignedBinary(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		served []byte
		status int
	}{
		{"other bytes", []byte("a binary someone swapped in"), http.StatusOK},
		{"the binary cut short", newBinary[:len(newBinary)-1], http.StatusOK},
		{"the binary with a byte added", append(append([]byte{}, newBinary...), 0), http.StatusOK},
		{"nothing", nil, http.StatusOK},
		{"an error page", newBinary, http.StatusNotFound},
		{"a server error", newBinary, http.StatusInternalServerError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, c.served)
			f.dl.status = c.status
			offer := f.offer(t, "1.3.0", goodFiles())
			f.u.Offer(ctx(t), offer)
			if _, ok := f.taken(); ok {
				t.Fatal("the release was handed over")
			}
			if fileExists(f.self + ".new") {
				t.Fatal("the bad download was left beside the binary")
			}
			// A failed download does not block the next offer.
			f.dl.body, f.dl.status = newBinary, http.StatusOK
			f.u.Offer(ctx(t), offer)
			if _, ok := f.taken(); !ok {
				t.Fatal("a good offer after a failed download was not taken")
			}
		})
	}
}

func TestOfferFailsCleanlyWhenTheBrokerIsUnreachable(t *testing.T) {
	t.Parallel()
	f := newFixture(t, newBinary)
	f.dl.srv.Close()
	f.u.Offer(ctx(t), f.offer(t, "1.3.0", goodFiles()))
	if _, ok := f.taken(); ok || fileExists(f.self+".new") {
		t.Fatal("an update was taken without a download")
	}
}

func TestASecondOfferWhileOneIsTakenIsIgnoredUntilReset(t *testing.T) {
	t.Parallel()
	f := newFixture(t, newBinary)
	offer := f.offer(t, "1.3.0", goodFiles())
	f.u.Offer(ctx(t), offer)
	f.u.Offer(ctx(t), offer)
	if n := f.dl.hits.Load(); n != 1 {
		t.Fatalf("%d downloads, want 1", n)
	}
	if _, ok := f.taken(); !ok {
		t.Fatal("the first offer was not taken")
	}
	f.u.Reset()
	f.u.Offer(ctx(t), offer)
	if _, ok := f.taken(); !ok || f.dl.hits.Load() != 2 {
		t.Fatal("an offer after Reset was not taken")
	}
}

func TestOfferWaitsWhileRunsAreGoingAndGivesUpWhenTheDaemonStops(t *testing.T) {
	t.Parallel()
	f := newFixture(t, newBinary)
	c, cancel := context.WithCancel(ctx(t))
	asked := make(chan struct{}, 1)
	f.u.busy = func() int {
		select {
		case asked <- struct{}{}:
		default:
		}
		return 1
	}
	done := make(chan struct{})
	go func() { f.u.Offer(c, f.offer(t, "1.3.0", goodFiles())); close(done) }()
	<-asked
	if _, ok := f.taken(); ok {
		t.Fatal("a release was handed over while a run is going")
	}
	cancel()
	<-done
	if _, ok := f.taken(); ok || fileExists(f.self+".new") {
		t.Fatal("the download was kept after the daemon stopped")
	}
	f.u.busy = func() int { return 0 }
	f.u.Offer(ctx(t), f.offer(t, "1.3.0", goodFiles()))
	if _, ok := f.taken(); !ok {
		t.Fatal("the next offer was not taken")
	}
}
