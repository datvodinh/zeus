//go:build integration

package backup

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/broker/internal/gateway/homes/homestest"
	"example.com/app/shared/common/sealstream"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/db/dbtest"
	pb "example.com/app/shared/gen/protocolv1"
)

type script map[string]homestest.Answer

func (s script) answer(f *pb.HostFrame) ([]byte, error) {
	if a := s[f.Kind]; a != nil {
		return a(f)
	}
	return nil, nil
}

func says(body string) homestest.Answer {
	return func(*pb.HostFrame) ([]byte, error) { return []byte(body), nil }
}

// pieces answers move.out.next with a frame of the kind for each body in turn, then with nothing; again starts over.
type pieces struct {
	mu     sync.Mutex
	kind   string
	bodies [][]byte
	next   int
}

func (p *pieces) answer(*pb.HostFrame) ([]byte, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.next == len(p.bodies) {
		return nil, nil
	}
	p.next++
	return proto.Marshal(&pb.HostFrame{Kind: p.kind, Body: p.bodies[p.next-1]})
}

func (p *pieces) again(bodies ...string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.next, p.bodies = 0, nil
	for _, b := range bodies {
		p.bodies = append(p.bodies, []byte(b))
	}
}

// taken records what the Take hook was asked.
type taken struct {
	mu   sync.Mutex
	held []homes.Held
	made []int64
	err  error
}

func (k *taken) take(_ context.Context, p homes.Held, madeMs int64) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.held, k.made = append(k.held, p), append(k.made, madeMs)
	return k.err
}

type world struct {
	s     *Service
	fl    *homestest.Fleet
	taken *taken
	open  chan string
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{fl: homestest.New(dbtest.Pool(t)), taken: &taken{}, open: make(chan string, 8)}
	w.s = New(w.fl.Pool, w.fl.Homes, filepath.Join(t.TempDir(), "backups"), time.Hour, Hooks{
		Online: w.fl.Online.Is,
		Open:   func(_ context.Context, machine string) { w.open <- machine },
		Take:   w.taken.take,
	}, slog.New(slog.DiscardHandler))
	return w
}

func boxKey(t *testing.T) (raw []byte, b64 string) {
	t.Helper()
	k, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw = k.PublicKey().Bytes()
	return raw, base64.StdEncoding.EncodeToString(raw)
}

func (w *world) on(t *testing.T) []byte {
	t.Helper()
	raw, b64 := boxKey(t)
	if err := w.s.SetKey(t.Context(), b64); err != nil {
		t.Fatalf("SetKey: %v", err)
	}
	return raw
}

type row struct {
	Machine, Mark, KeyID string
	Bytes                int64
}

func (w *world) row(t *testing.T) (row, bool) {
	t.Helper()
	var r row
	err := w.fl.Pool.QueryRow(t.Context(), `SELECT machine_id, mark, key_id, bytes FROM project_backups WHERE project_id = $1`, "p1").Scan(&r.Machine, &r.Mark, &r.KeyID, &r.Bytes)
	return r, err == nil
}

func project(id, coordinator string) *pb.Project {
	return &pb.Project{Id: id, CoordinatorMachine: coordinator}
}

func TestSetKeyKeepsTheKeyAndListShowsItWithProjectsThatWait(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	list, err := w.s.List(t.Context())
	if err != nil || list.PublicKey != "" || len(list.Backups) != 0 {
		t.Fatalf("List with backups off = %v, %v", list, err)
	}
	w.fl.Run(t, "m1", nil)
	w.fl.Hold(t, "m1", project("p1", "m1"))
	w.fl.Hold(t, "m9", project("p2", "m9"))
	list, err = w.s.List(t.Context())
	if err != nil || len(list.Backups) != 0 {
		t.Fatalf("List with backups off lists projects: %v, %v", list, err)
	}

	_, b64 := boxKey(t)
	if err := w.s.SetKey(t.Context(), b64); err != nil {
		t.Fatalf("SetKey: %v", err)
	}
	list, err = w.s.List(t.Context())
	if err != nil || list.PublicKey != b64 {
		t.Fatalf("List = %v, %v; want the key that was set", list, err)
	}
	if len(list.Backups) != 2 || list.Backups[0].Project != "p1" || list.Backups[1].Project != "p2" {
		t.Fatalf("backups = %v, want both projects in order", list.Backups)
	}
	if list.Backups[0].WaitsFor != "" || list.Backups[1].WaitsFor != "m9" {
		t.Fatalf("waits for = %q, %q; want only the project whose computer is away to wait", list.Backups[0].WaitsFor, list.Backups[1].WaitsFor)
	}
}

func TestPassKeepsTheSealedPiecesAndRecordsTheBackup(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	key := w.on(t)
	var sealed bytes.Buffer
	sw, err := sealstream.NewWriter(&sealed, key, tunnel.BackupInfo("p1"))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = sw.Write([]byte("the project"))
	if err := sw.Close(); err != nil {
		t.Fatal(err)
	}
	all := sealed.Bytes()
	out := &pieces{kind: tunnel.KindBackupPiece, bodies: [][]byte{all[:10], all[10:]}}
	m := w.fl.Run(t, "m1", script{tunnel.KindCopyMark: says("mark-1"), tunnel.KindBackupOutBegin: says("mark-1"), tunnel.KindMoveOutNext: out.answer}.answer)
	w.fl.Hold(t, "m1", project("p1", "m1"))

	w.s.Pass(t.Context())

	got, err := os.ReadFile(filepath.Join(w.s.dir, "p1"))
	if err != nil || !bytes.Equal(got, all) {
		t.Fatalf("kept %d bytes (%v), want the %d the computer sent", len(got), err, len(all))
	}
	r, ok := w.row(t)
	if want := (row{Machine: "m1", Mark: "mark-1", KeyID: KeyID(key), Bytes: int64(len(all))}); !ok || r != want {
		t.Fatalf("row = %+v (%v), want %+v", r, ok, want)
	}
	var begin tunnel.BackupBegin
	if b := m.Frames(tunnel.KindBackupOutBegin); len(b) != 1 || json.Unmarshal(b[0].Body, &begin) != nil || begin.Project != "p1" || !bytes.Equal(begin.Key, key) {
		t.Fatalf("backup.out.begin = %v", b)
	}
	if n := len(m.Frames(tunnel.KindMoveOutAbort)); n != 1 {
		t.Fatalf("the snapshot was let go %d times, want once", n)
	}
	left, _ := filepath.Glob(filepath.Join(w.s.dir, ".make-*"))
	if len(left) != 0 {
		t.Fatalf("temporary files left: %v", left)
	}
	list, err := w.s.List(t.Context())
	if err != nil || len(list.Backups) != 1 {
		t.Fatalf("List = %v, %v", list, err)
	}
	head, _ := sealstream.ReadHead(bytes.NewReader(all))
	if b := list.Backups[0]; b.Project != "p1" || b.Bytes != int64(len(all)) || b.KeyId != KeyID(key) || b.AtMs == 0 || !bytes.Equal(b.SealedKey, head.Sealed) || b.WaitsFor != "" {
		t.Fatalf("listed backup = %v", b)
	}
}

func TestPassMakesABackupAgainOnlyWhenTheMarkOrTheKeyChanged(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.on(t)
	mark := "mark-1"
	var mu sync.Mutex
	current := func(*pb.HostFrame) ([]byte, error) {
		mu.Lock()
		defer mu.Unlock()
		return []byte(mark), nil
	}
	out := &pieces{kind: tunnel.KindBackupPiece}
	out.again("one")
	m := w.fl.Run(t, "m1", script{tunnel.KindCopyMark: current, tunnel.KindBackupOutBegin: current, tunnel.KindMoveOutNext: out.answer}.answer)
	w.fl.Hold(t, "m1", project("p1", "m1"))
	made := func() int { return len(m.Frames(tunnel.KindBackupOutBegin)) }

	w.s.Pass(t.Context())
	// The pass after a backup leaves the project alone for a while; the tests below ask about the mark and the key.
	delete(w.s.later, "p1")
	w.s.Pass(t.Context())
	if made() != 1 {
		t.Fatalf("%d backups made of a project that did not change, want 1", made())
	}

	mu.Lock()
	mark = "mark-2"
	mu.Unlock()
	out.again("two!")
	w.s.Pass(t.Context())
	if r, _ := w.row(t); made() != 2 || r.Mark != "mark-2" || r.Bytes != 4 {
		t.Fatalf("after a change: %d backups, row %+v", made(), r)
	}

	w.s.Pass(t.Context())
	if made() != 2 {
		t.Fatal("a project just backed up was backed up again before its turn")
	}

	delete(w.s.later, "p1")
	key := w.on(t)
	out.again("three")
	w.s.Pass(t.Context())
	if r, _ := w.row(t); made() != 3 || r.KeyID != KeyID(key) {
		t.Fatalf("after a new key: %d backups, row %+v", made(), r)
	}
}

func TestPassDoesNothingWhileBackupsAreOffOrTheComputerDoesNotRun(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	m := w.fl.Run(t, "m1", script{tunnel.KindCopyMark: says("mark")}.answer)
	w.fl.Hold(t, "m1", project("p1", "m1"))
	w.s.Pass(t.Context())
	if n := len(m.Frames(tunnel.KindCopyMark)); n != 0 {
		t.Fatal("a computer was asked for a backup while backups are off")
	}
	w.on(t)
	other := w.fl.Connect(t, "m2", nil)
	w.fl.Hold(t, "m2", project("p2", "m2"))
	m.Leave()
	w.s.Pass(t.Context())
	if n := len(m.Frames(tunnel.KindCopyMark)) + len(other.Frames(tunnel.KindCopyMark)); n != 0 {
		t.Fatal("a computer that is away or does not run was asked for a backup")
	}
}

func TestABackupWithAPieceOfAnotherKindKeepsTheBackupBefore(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.on(t)
	out := &pieces{kind: tunnel.KindBackupPiece}
	out.again("good")
	m := w.fl.Run(t, "m1", script{tunnel.KindCopyMark: says("mark-1"), tunnel.KindBackupOutBegin: says("mark-1"), tunnel.KindMoveOutNext: out.answer}.answer)
	w.fl.Hold(t, "m1", project("p1", "m1"))
	w.s.Pass(t.Context())

	delete(w.s.later, "p1")
	w.on(t)
	out.again("rows")
	out.mu.Lock()
	out.kind = tunnel.KindMoveRows
	out.mu.Unlock()
	w.s.Pass(t.Context())

	if got, _ := os.ReadFile(filepath.Join(w.s.dir, "p1")); string(got) != "good" {
		t.Fatalf("the backup is now %q, want the one before", got)
	}
	left, _ := filepath.Glob(filepath.Join(w.s.dir, ".make-*"))
	if len(left) != 0 {
		t.Fatalf("temporary files left: %v", left)
	}
	w.s.Pass(t.Context())
	if n := len(m.Frames(tunnel.KindBackupOutBegin)); n != 2 {
		t.Fatalf("%d backups begun, want the failed one not tried again at once", n)
	}
}

func TestTurningBackupsOffDeletesEveryBackup(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.on(t)
	out := &pieces{kind: tunnel.KindBackupPiece}
	out.again("sealed")
	w.fl.Run(t, "m1", script{tunnel.KindCopyMark: says("mark"), tunnel.KindBackupOutBegin: says("mark"), tunnel.KindMoveOutNext: out.answer}.answer)
	w.fl.Hold(t, "m1", project("p1", "m1"))
	w.s.Pass(t.Context())
	if _, ok := w.row(t); !ok {
		t.Fatal("no backup was made")
	}

	if err := w.s.SetKey(t.Context(), ""); err != nil {
		t.Fatalf("SetKey off: %v", err)
	}
	if _, ok := w.row(t); ok {
		t.Fatal("the backup's row is still there")
	}
	if _, err := os.Stat(filepath.Join(w.s.dir, "p1")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the sealed backup is still on disk (%v)", err)
	}
	list, err := w.s.List(t.Context())
	if err != nil || list.PublicKey != "" || len(list.Backups) != 0 {
		t.Fatalf("List after off = %v, %v", list, err)
	}
}

func (w *world) backedUp(t *testing.T, body string) {
	t.Helper()
	if err := os.MkdirAll(w.s.dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(w.s.dir, "p1"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := w.fl.Pool.Exec(t.Context(), `INSERT INTO project_backups (project_id, machine_id, mark, key_id, bytes, made_at) VALUES ('p1', 'm1', 'mark', 'kid', $1, '2026-01-02T03:04:05Z')`, len(body)); err != nil {
		t.Fatal(err)
	}
}

func TestRestoreRefusals(t *testing.T) {
	t.Parallel()
	key := []byte("sealed key")
	t.Run("a project on none of your computers", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		wantCode(t, w.s.Restore(t.Context(), "p1", "m2", key), "not_found")
	})
	t.Run("onto the computer that holds it", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		w.fl.Hold(t, "m1", project("p1", "m1"))
		wantCode(t, w.s.Restore(t.Context(), "p1", "m1", key), "failed_precondition")
	})
	t.Run("while its computer is connected", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		w.fl.Hold(t, "m1", project("p1", "m1"))
		w.fl.Connect(t, "m1", nil)
		w.fl.Connect(t, "m2", nil)
		wantCode(t, w.s.Restore(t.Context(), "p1", "m2", key), "failed_precondition")
	})
	t.Run("onto a computer that is not connected", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		w.fl.Hold(t, "m1", project("p1", "m1"))
		wantCode(t, w.s.Restore(t.Context(), "p1", "m2", key), "failed_precondition")
	})
	t.Run("with no backup recorded", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		w.fl.Hold(t, "m1", project("p1", "m1"))
		w.fl.Run(t, "m2", nil)
		wantCode(t, w.s.Restore(t.Context(), "p1", "m2", key), "not_found")
	})
	t.Run("with the backup's file gone", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		w.fl.Hold(t, "m1", project("p1", "m1"))
		m := w.fl.Run(t, "m2", nil)
		w.backedUp(t, "x")
		_ = os.Remove(filepath.Join(w.s.dir, "p1"))
		wantCode(t, w.s.Restore(t.Context(), "p1", "m2", key), "not_found")
		if n := len(m.Frames(tunnel.KindBackupInBegin)); n != 0 {
			t.Fatal("a restore was begun with no backup to send")
		}
	})
}

func TestRestoreCarriesTheBackupInPiecesAndHasTheComputerTakeTheProject(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	pr := project("p1", "m0")
	w.fl.Hold(t, "m1", pr)
	m := w.fl.Run(t, "m2", nil)
	body := bytes.Repeat([]byte("0123456789abcdef"), (piece+piece/2)/16)
	w.backedUp(t, string(body))

	if err := w.s.Restore(t.Context(), "p1", "m2", []byte("sealed key")); err != nil {
		t.Fatalf("Restore: %v", err)
	}

	var in tunnel.BackupIn
	if b := m.Frames(tunnel.KindBackupInBegin); len(b) != 1 || json.Unmarshal(b[0].Body, &in) != nil {
		t.Fatalf("backup.in.begin = %v", b)
	}
	if in.Project != "p1" || in.Machine != "m2" || string(in.Key) != "sealed key" {
		t.Fatalf("backup.in.begin = %+v", in)
	}
	sent := m.Frames(tunnel.KindBackupPiece)
	if len(sent) != 2 || len(sent[0].Body) != piece {
		t.Fatalf("%d pieces, want a full one and the rest", len(sent))
	}
	if got := append(append([]byte(nil), sent[0].Body...), sent[1].Body...); !bytes.Equal(got, body) {
		t.Fatal("the pieces are not the backup")
	}
	order := m.Frames(tunnel.KindBackupInBegin, tunnel.KindBackupPiece, tunnel.KindCopyCommit, tunnel.KindCopyAbort)
	if len(order) != 4 || order[0].Kind != tunnel.KindBackupInBegin || order[3].Kind != tunnel.KindCopyCommit || string(order[3].Body) != "p1" {
		t.Fatalf("frames = %v, want begin, the pieces, commit and no abort", order)
	}
	want := homes.Held{Project: "p1", Machine: "m1", Coordinator: "m0", Standby: "m2"}
	if len(w.taken.held) != 1 || w.taken.held[0] != want {
		t.Fatalf("Take = %+v, want %+v", w.taken.held, want)
	}
	if at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC).UnixMilli(); w.taken.made[0] != at {
		t.Fatalf("Take was told the backup was made at %d, want %d", w.taken.made[0], at)
	}
}

func TestARestoreTheComputerRefusesIsAbortedThere(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.fl.Hold(t, "m1", project("p1", "m1"))
	m := w.fl.Run(t, "m2", script{tunnel.KindBackupPiece: func(*pb.HostFrame) ([]byte, error) { return nil, errors.New("disk full") }}.answer)
	w.backedUp(t, "sealed")

	if err := w.s.Restore(t.Context(), "p1", "m2", []byte("k")); err == nil {
		t.Fatal("Restore succeeded though the computer refused a piece")
	}
	if a := m.Frames(tunnel.KindCopyAbort); len(a) != 1 || string(a[0].Body) != "p1" {
		t.Fatalf("aborts = %v, want one for p1", a)
	}
	if n := len(m.Frames(tunnel.KindCopyCommit)) + len(w.taken.held); n != 0 {
		t.Fatal("a refused restore was committed or taken")
	}
}

func TestARestoreWhoseTakeFailsReportsItAndAborts(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.taken.err = errors.New("the computer is back")
	w.fl.Hold(t, "m1", project("p1", "m1"))
	m := w.fl.Run(t, "m2", nil)
	w.backedUp(t, "sealed")

	if err := w.s.Restore(t.Context(), "p1", "m2", []byte("k")); !errors.Is(err, w.taken.err) {
		t.Fatalf("Restore = %v, want the take's error", err)
	}
	if n := len(m.Frames(tunnel.KindCopyAbort)); n != 1 {
		t.Fatalf("%d aborts, want 1", n)
	}
}

func TestRestoreAsksAComputerThatDoesNotRunToOpenItsRecordsAndWaits(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.fl.Hold(t, "m1", project("p1", "m1"))
	m := w.fl.Connect(t, "m2", nil)
	w.backedUp(t, "sealed")

	done := make(chan error, 1)
	go func() { done <- w.s.Restore(t.Context(), "p1", "m2", []byte("k")) }()
	if got := <-w.open; got != "m2" {
		t.Fatalf("asked %q to open its records, want m2", got)
	}
	m.Open(t, 1)
	if err := <-done; err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if len(w.taken.held) != 1 {
		t.Fatal("the project was not taken once the computer ran")
	}
}
