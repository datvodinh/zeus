package update

import (
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"example.com/app/shared/common"
	"example.com/app/worker/daemon/utils/keystore"
)

const stateVar = "UPDATE_TEST_STATE"

// folderStore is a keystore two processes share: one file per secret in its own folder.
type folderStore struct{ dir string }

func (folderStore) Name() string { return "the test keystore" }

func (f folderStore) Get(name string) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(f.dir, name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, keystore.ErrNotFound
	}
	return b, err
}

func (f folderStore) Put(name string, b []byte) error {
	if err := os.MkdirAll(f.dir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(f.dir, name), b, 0o600)
}

// standInWithKeys is a new daemon on trial that moves the keys at start, as the real one does, and settles them only
// when MarkHealthy says this version took.
func standInWithKeys(healthy bool) int {
	dir, state := os.Getenv(dirVar), os.Getenv(stateVar)
	s := keystore.New(state, folderStore{dir: filepath.Join(state, "store")})
	if _, err := s.MachineKey(); err != nil {
		return 4
	}
	if healthy {
		// This process is the version on trial.
		common.Version = os.Getenv(trialEnv)
		u := New(dir, "", time.Minute, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, func() int { return 0 })
		if u.MarkHealthy() {
			if _, err := s.Settle(); err != nil {
				return 5
			}
		}
	}
	waitForStop(dir)
	return 0
}

// The key file stays while a new version is on trial, so a rollback to the old binary, which reads only the file,
// still finds the machine key; it goes once the new version reports healthy.
func TestKeyFileStaysUntilTheTrialPasses(t *testing.T) {
	skipOnWindows(t)
	for _, c := range []struct {
		role      string
		want      error
		fileStays bool
	}{
		{"keys-hang", nil, true},
		{"keys-healthy", ErrUpdated, false},
	} {
		t.Run(c.role, func(t *testing.T) {
			f := newFixture(t, nil)
			f.u.healthAfter = 3 * time.Second
			state := t.TempDir()
			before, err := keystore.New(state, nil).MachineKey()
			if err != nil {
				t.Fatal(err)
			}
			t.Setenv(stateVar, state)
			rel := f.standIn(t, c.role)
			if err := f.u.Trial(ctx(t), rel); !errors.Is(err, c.want) {
				t.Fatalf("Trial = %v, want %v", err, c.want)
			}
			_, statErr := os.Stat(filepath.Join(state, "machine.key"))
			if stays := statErr == nil; stays != c.fileStays {
				t.Fatalf("machine.key on disk = %v, want %v", stays, c.fileStays)
			}
			if c.fileStays {
				f.selfIsCurrent(t)
				if k, err := keystore.New(state, nil).MachineKey(); err != nil || !k.Equal(before) {
					t.Fatal("the rolled-back daemon reads another machine key")
				}
				return
			}
			moved, err := keystore.New(state, folderStore{dir: filepath.Join(state, "store")}).MachineKey()
			if err != nil || !moved.Equal(before) {
				t.Fatal("the key in the keystore is not the machine key")
			}
		})
	}
}

// MarkHealthy says a version took only when it is not on trial, or is the version on trial.
func TestMarkHealthyReportsWhetherThisVersionTook(t *testing.T) {
	f := newFixture(t, nil)
	t.Setenv(trialEnv, "")
	if !f.u.MarkHealthy() {
		t.Error("a daemon not on trial is not healthy")
	}
	t.Setenv(trialEnv, "9.9.9")
	if f.u.MarkHealthy() || fileExists(filepath.Join(f.dir, "update-healthy")) {
		t.Error("a daemon on trial for another version reported healthy")
	}
	t.Setenv(trialEnv, "1.2.0")
	if !f.u.MarkHealthy() || !fileExists(filepath.Join(f.dir, "update-healthy")) {
		t.Error("the version on trial did not report healthy")
	}
}
