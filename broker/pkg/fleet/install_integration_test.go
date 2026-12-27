//go:build integration

package fleet

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
)

func TestReleaseTickOffersANewlyPlacedReleaseToDaemonsOnAnotherVersion(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	dir := r.installs.cfg.DownloadDir
	signFolder(t, dir, releaseKey, "1.4.0", map[string]string{"daemon-linux-arm64": "ELF-1"})
	r.installs.ReleaseTick(ctx)

	links := map[string]*link{}
	for id, version := range map[string]string{"m_old": "1.4.0", "m_new": "1.5.0"} {
		r.add(t, id, "computer", "approved", "")
		if _, err := r.pool.Exec(ctx, `UPDATE machines SET version = $2 WHERE id = $1`, id, version); err != nil {
			t.Fatal(err)
		}
		links[id] = &link{}
		r.online.Add(computers.NewMachine(id, id, links[id]))
	}
	links["m_unknown"] = &link{}
	r.online.Add(computers.NewMachine("m_unknown", "not in the records", links["m_unknown"]))

	var changed []string
	r.installs.Changed = func(_ context.Context, machines ...string) { changed = append(changed, machines...) }
	r.installs.ReleaseTick(ctx)
	for id, l := range links {
		if n := len(l.pushed()); n != 0 {
			t.Fatalf("%s was offered an unchanged release", id)
		}
	}

	manifest := signFolder(t, dir, releaseKey, "1.5.0", map[string]string{"daemon-linux-arm64": "ELF-2"})
	sig, _ := os.ReadFile(filepath.Join(dir, "release.json.sig"))
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "release.json"), later, later); err != nil {
		t.Fatal(err)
	}
	r.installs.ReleaseTick(ctx)
	got := links["m_old"].pushed()
	if len(got) != 1 || !bytes.Equal(got[0].GetDaemonUpdate().GetManifest(), manifest) || !bytes.Equal(got[0].GetDaemonUpdate().GetSignature(), sig) {
		t.Fatalf("the daemon on 1.4.0 got %v", got)
	}
	if to := computers.FactsOf(r.get(t, "m_old")).UpdateTo; to != "1.5.0" || !slices.Equal(changed, []string{"m_old"}) {
		t.Fatalf("the daemon on 1.4.0 is held back for %q, and the apps heard of %v", to, changed)
	}
	if to := computers.FactsOf(r.get(t, "m_new")).UpdateTo; to != "" {
		t.Fatalf("the daemon on the release is held back for %q", to)
	}
	if n := len(links["m_new"].pushed()); n != 0 {
		t.Fatal("a daemon already on the release was offered it")
	}
	if n := len(links["m_unknown"].pushed()); n != 0 {
		t.Fatal("a computer the records do not hold was offered a release")
	}

	r.installs.ReleaseTick(ctx)
	if n := len(links["m_old"].pushed()); n != 1 {
		t.Fatalf("the same release was offered %d times", n)
	}

	r.installs.offers["m_old"] = time.Now().Add(-offerAgain)
	r.installs.ReleaseTick(ctx)
	if n := len(links["m_old"].pushed()); n != 2 {
		t.Fatalf("a daemon that stays behind was offered the release %d times, want once more", n)
	}
}

// What a computer is held back for follows the release and the computer, however they came to be apart.
func TestReleaseTickHoldsBackAndFreesWhatIsConnected(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	dir := r.installs.cfg.DownloadDir
	signFolder(t, dir, releaseKey, "1.5.0", map[string]string{"daemon-linux-arm64": "ELF"})
	freed := 0
	r.installs.Freed = func(context.Context) { freed++ }
	r.installs.ReleaseTick(ctx)
	on := func(version string) {
		t.Helper()
		if _, err := r.pool.Exec(ctx, `UPDATE machines SET version = $1 WHERE id = 'm_1'`, version); err != nil {
			t.Fatal(err)
		}
	}
	held := func(want string, frees int) {
		t.Helper()
		if to := computers.FactsOf(r.get(t, "m_1")).UpdateTo; to != want || freed != frees {
			t.Fatalf("held back for %q and freed %d times, want %q and %d", to, freed, want, frees)
		}
	}
	r.add(t, "m_1", "computer", "approved", "")
	on("1.4.0")
	r.online.Add(computers.NewMachine("m_1", "box", &link{}))
	r.installs.ReleaseTick(ctx)
	held("1.5.0", 0)

	// It said hello on the new version between the look at its row and the write.
	before := r.get(t, "m_1")
	on("1.5.0")
	r.installs.ReleaseTick(ctx)
	held("", 1)
	if r.installs.mark(ctx, &before, "") || r.installs.mark(ctx, &store.Machine{ID: "m_1", Version: "1.4.0"}, "1.5.0") {
		t.Fatal("what an older look found was written over the hello")
	}
	held("", 1)

	on("1.4.0")
	r.installs.ReleaseTick(ctx)
	held("1.5.0", 1)
	for _, name := range []string{"release.json", "release.json.sig"} {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	r.installs.ReleaseTick(ctx)
	held("", 2)
}
