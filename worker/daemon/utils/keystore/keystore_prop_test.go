package keystore

import (
	"bytes"
	"crypto/ed25519"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"pgregory.net/rapid"
)

// snapshot is everything a key could be kept in: the files and the keystore.
func snapshot(dir string, m *memory) map[string][]byte {
	out := m.held()
	for _, f := range []string{"machine.key", "box.key"} {
		if b, err := os.ReadFile(filepath.Join(dir, f)); err == nil {
			out["file:"+f] = b
		}
	}
	return out
}

// Bug: a machine.key that could not be read was replaced by a new key, an unpaired computer. Property: for any order
// of starts (the old daemon only until the files settle), settles, locks and unreadable files, every key handed out
// is the first one, and a start that fails changes nothing kept.
func TestTheMachineKeyIsNeverRemade(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "machine.key")
		defer func() { _ = os.Chmod(path, 0o600) }()
		m := newMemory()
		var first ed25519.PrivateKey
		// The old daemon, which reads only the file, is there to roll back to only on a computer paired before the
		// keystore, and only until the files are settled.
		paired := rapid.Bool().Draw(rt, "paired before the keystore")
		if paired {
			var err error
			if first, err = New(dir, nil).MachineKey(); err != nil {
				rt.Fatal(err)
			}
		}
		settled := !paired
		ops := []string{"new", "old", "settle", "lock", "unlock"}
		if runtime.GOOS != "windows" && os.Getuid() != 0 {
			ops = append(ops, "unreadable", "readable")
		}
		for _, op := range rapid.SliceOfN(rapid.SampledFrom(ops), 1, 30).Draw(rt, "ops") {
			before := snapshot(dir, m)
			var k ed25519.PrivateKey
			var err error
			switch op {
			case "new":
				k, err = New(dir, m).MachineKey()
			case "old":
				if settled {
					continue
				}
				k, err = New(dir, nil).MachineKey()
			case "settle":
				if _, err := New(dir, m).Settle(); err == nil {
					settled = true
				}
				continue
			case "lock", "unlock":
				m.locked = op == "lock"
				continue
			case "unreadable", "readable":
				mode := os.FileMode(0)
				if op == "readable" {
					mode = 0o600
				}
				_ = os.Chmod(path, mode)
				continue
			}
			if err != nil {
				if after := snapshot(dir, m); !maps.EqualFunc(before, after, bytes.Equal) {
					rt.Fatalf("%s failed (%v) and still changed the keys kept", op, err)
				}
				continue
			}
			if first == nil {
				first = k
			} else if !k.Equal(first) {
				rt.Fatalf("%s handed out a new machine key", op)
			}
		}
	})
}
