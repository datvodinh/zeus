package disk

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"example.com/app/worker/daemon/agents/agent"
)

func opened(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(t.Context(), path, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

// begun is a store with one stay that has a line.
func begun(t *testing.T, path string) *Store {
	t.Helper()
	s := opened(t, path)
	d := s.Agent("a")
	d.Begins(&Stay{Project: "p", Run: "r1", Assigned: []byte("it")})
	if err := d.Replace(0, []agent.Line{{N: 1, Stay: "r1", Kind: agent.KindStay}}); err != nil {
		t.Fatal(err)
	}
	return s
}

// A file that cannot be read is put aside, so that the next stay gets its journal from the project side.
func TestAFileThatCannotBeRead(t *testing.T) {
	t.Parallel()
	for what, spoil := range map[string]func(raw []byte) []byte{
		"no database":        func([]byte) []byte { return []byte("this is no database, whatever its name says") },
		"a hole in the file": func(raw []byte) []byte { clear(raw[4096:]); return raw },
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "agents.db")
			begun(t, path).Close()
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, spoil(raw), 0o600); err != nil {
				t.Fatal(err)
			}
			s := opened(t, path)
			if all, err := s.Stays(); err != nil || len(all) > 0 {
				t.Errorf("it has %v (%v)", all, err)
			}
			if _, err := os.Stat(path + ".broken"); err != nil {
				t.Errorf("the file is gone: %v", err)
			}
		})
	}
}

// A file of an earlier daemon lacks what came later. Everything in it is there, and that daemon can still use it.
func TestAFileOfAnEarlierDaemon(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "agents.db")
	s := begun(t, path)
	for name := range later {
		if _, err := s.db.Exec(`ALTER TABLE stays DROP COLUMN ` + name); err != nil {
			t.Fatal(err)
		}
	}
	s.Close()
	for range 2 {
		s = opened(t, path)
		d := s.Agent("a")
		saved, err := d.Saved()
		if all, serr := s.Stays(); serr != nil || len(all) != 1 || all[0].Run != "r1" || saved != 0 || err != nil {
			t.Errorf("it has %+v (%v), saved after %d (%v)", all, serr, saved, err)
		}
		_, err = s.db.Exec(`INSERT INTO stays (agent, project, run, assigned, at) VALUES ('b', 'p', 'r2', '', 1)`)
		if _, derr := s.db.Exec(`DELETE FROM stays WHERE agent = 'b'`); err != nil || derr != nil {
			t.Errorf("the earlier one cannot use it any more: %v, %v", err, derr)
		}
		s.Close()
	}
}

// The next daemon waits until the one before it has let go of the file.
func TestOneDaemonAtATime(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "agents.db")
	s := begun(t, path)
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	if _, err := Open(ctx, path, slog.New(slog.DiscardHandler)); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("two daemons have the file: %v", err)
	}
	time.AfterFunc(100*time.Millisecond, s.Close)
	all, err := opened(t, path).Stays()
	if err != nil || len(all) != 1 || all[0].Run != "r1" {
		t.Errorf("the next one finds %+v (%v)", all, err)
	}
	if err := s.Agent("a").Append([]agent.Line{{N: 2}}); !errors.Is(err, ErrClosed) {
		t.Errorf("the one before still writes: %v", err)
	}
}

// Nobody else on the computer reads what is said to an agent.
func TestTheFileIsNobodyElses(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "agents.db")
	begun(t, path)
	for _, end := range []string{"", "-wal", "-shm"} {
		info, err := os.Stat(path + end)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s has the rights %v", filepath.Base(path+end), info.Mode().Perm())
		}
	}
}
