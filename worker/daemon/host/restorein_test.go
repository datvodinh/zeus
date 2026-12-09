package host

import (
	"bytes"
	"crypto/ecdh"
	"encoding/binary"
	"encoding/json"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/sealbox"
	"example.com/app/shared/common/sealstream"
	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// backup seals the records of project p1's backup, to be restored on mac_b, for a recovery key, as the computer that holds the project does, and
// returns the sealed stream with its data key resealed for box, as the app that holds the recovery phrase does.
func backup(t *testing.T, box *ecdh.PrivateKey, plain []byte) (sealed, key []byte) {
	t.Helper()
	recovery, err := sealbox.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	w, err := sealstream.NewWriter(&out, recovery.PublicKey().Bytes(), tunnel.BackupInfo("p1"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(plain); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	head, err := sealstream.ReadHead(bytes.NewReader(out.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	data, err := sealbox.Open(recovery, tunnel.BackupInfo("p1"), head.Sealed)
	if err != nil {
		t.Fatal(err)
	}
	key, err = sealbox.Seal(box.PublicKey().Bytes(), tunnel.RestoreInfo("p1", "mac_b"), data)
	if err != nil {
		t.Fatal(err)
	}
	return out.Bytes(), key
}

func boxed(t *testing.T, s *Service) *ecdh.PrivateKey {
	t.Helper()
	box, err := sealbox.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	s.Box = func() *ecdh.PrivateKey { return box }
	return box
}

func headRecord(t *testing.T, b tunnel.CopyBegin) *pb.HostFrame {
	t.Helper()
	body, _ := json.Marshal(b)
	return &pb.HostFrame{Kind: tunnel.KindCopyHead, Body: body}
}

// restoreIn sends a sealed backup in as the broker does, in pieces of n bytes, and returns how the commit went.
func restoreIn(t *testing.T, s *Service, in tunnel.BackupIn, sealed []byte, n int) error {
	t.Helper()
	body, _ := json.Marshal(in)
	if _, err := s.keep(&pb.HostFrame{Kind: tunnel.KindBackupInBegin, Body: body}); err != nil {
		t.Fatal(err)
	}
	for at := 0; at < len(sealed); at += n {
		if _, err := s.keep(&pb.HostFrame{Kind: tunnel.KindBackupPiece, Body: sealed[at:min(at+n, len(sealed))]}); err != nil {
			break
		}
	}
	_, err := s.keep(frame(tunnel.KindCopyCommit, in.Project))
	return err
}

func TestARestoredBackupIsKeptOpenedAsACopyWithItsHeadsSchemaAndMark(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	box := boxed(t, s)
	plain := packed(t, headRecord(t, tunnel.CopyBegin{Project: "p1", Schema: 9, Mark: "m9"}),
		&pb.HostFrame{Kind: tunnel.KindMoveRows, Stream: "threads", Body: bytes.Repeat([]byte("r"), 700_000)})
	sealed, key := backup(t, box, plain)
	if err := restoreIn(t, s, tunnel.BackupIn{Project: "p1", Machine: "mac_b", Key: key}, sealed, 1000); err != nil {
		t.Fatal(err)
	}
	if m := keptMarks(t, s); m["p1"] != (tunnel.CopyBegin{Project: "p1", Schema: 9, Mark: "m9"}) {
		t.Fatalf("listed %v", m)
	}
	got, err := keptCopy(t, s, "p1")
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("the kept copy is not the backup's records (err %v, %d bytes of %d)", err, len(got), len(plain))
	}
}

func TestABackupThatIsNotWhatWasAskedForIsNotKept(t *testing.T) {
	t.Parallel()
	good := func(t *testing.T) []byte {
		return packed(t, headRecord(t, tunnel.CopyBegin{Project: "p1", Schema: 9}), &pb.HostFrame{Kind: tunnel.KindMoveRows, Stream: "threads"})
	}
	cases := []struct {
		name  string
		plain func(t *testing.T) []byte
		// cut drops that many bytes off the sealed stream's end; flip changes one byte in its middle.
		cut  int
		flip bool
		want string
	}{
		{"another project's backup", func(t *testing.T) []byte {
			return packed(t, headRecord(t, tunnel.CopyBegin{Project: "p2", Schema: 9}))
		}, 0, false, "another project's"},
		{"records with no head first", func(t *testing.T) []byte {
			return packed(t, &pb.HostFrame{Kind: tunnel.KindMoveRows, Stream: "threads"})
		}, 0, false, "does not start with a head"},
		{"a first record that is not a frame", func(*testing.T) []byte { return []byte{0, 0, 0, 3, 0xff, 0xff, 0xff} }, 0, false, "does not start with a head"},
		{"a first record of an impossible length", func(*testing.T) []byte { return []byte{0x7f, 0xff, 0xff, 0xff, 1, 2, 3} }, 0, false, "does not start with a head"},
		{"an empty backup", func(*testing.T) []byte { return nil }, 0, false, "no head"},
		{"a head cut short", func(t *testing.T) []byte { return good(t)[:10] }, 0, false, "no head"},
		{"a sealed stream cut short", good, 20, false, "cut short"},
		{"a sealed stream that was changed", good, 0, true, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := newService(t)
			box := boxed(t, s)
			sealed, key := backup(t, box, c.plain(t))
			sealed = sealed[:len(sealed)-c.cut]
			if c.flip {
				sealed[len(sealed)-5] ^= 1
			}
			err := restoreIn(t, s, tunnel.BackupIn{Project: "p1", Machine: "mac_b", Key: key}, sealed, 64)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err %v, want one that says %q", err, c.want)
			}
			if m := keptMarks(t, s); len(m) != 0 {
				t.Fatalf("the backup was kept: %v", m)
			}
			if _, err := keptCopy(t, s, "p1"); err == nil {
				t.Fatal("the backup opens as a copy")
			}
		})
	}
}

func TestARestoreIsRefusedBeforeAnythingArrives(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	box := boxed(t, s)
	_, key := backup(t, box, nil)
	raw := func(in tunnel.BackupIn) string {
		b, _ := json.Marshal(in)
		return string(b)
	}
	cases := []struct{ name, body, want string }{
		{"not JSON", "p1", "bad_request"},
		{"cut short", `{"project":"p1","machine":"mac_b","key":"AA`, "bad_request"},
		{"no project", raw(tunnel.BackupIn{Machine: "mac_b", Key: key}), "bad_request"},
		{"no computer", raw(tunnel.BackupIn{Project: "p1", Key: key}), "bad_request"},
		{"no key", raw(tunnel.BackupIn{Project: "p1", Machine: "mac_b"}), "bad_request"},
		{"a key that is not a sealed one", raw(tunnel.BackupIn{Project: "p1", Machine: "mac_b", Key: []byte("0123456789")}), "permission_denied"},
		{"a key sealed for another project", raw(tunnel.BackupIn{Project: "p2", Machine: "mac_b", Key: key}), "permission_denied"},
		{"a key sealed for another computer", raw(tunnel.BackupIn{Project: "p1", Machine: "mac_c", Key: key}), "permission_denied"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := s.keep(frame(tunnel.KindBackupInBegin, c.body))
			wantCode(t, err, c.want)
			if s.copies.keeping != nil {
				t.Fatal("a refused restore is on its way")
			}
		})
	}
}

func TestACopysPieceInsideARestoreIsRefused(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	box := boxed(t, s)
	_, key := backup(t, box, nil)
	body, _ := json.Marshal(tunnel.BackupIn{Project: "p1", Machine: "mac_b", Key: key})
	if _, err := s.keep(&pb.HostFrame{Kind: tunnel.KindBackupInBegin, Body: body}); err != nil {
		t.Fatal(err)
	}
	_, err := s.keep(&pb.HostFrame{Kind: tunnel.KindCopyPiece, Body: []byte("x")})
	wantCode(t, err, "failed_precondition")
	s.keepDrop()
}

func TestTheHeadIsReadHoweverTheBackupIsCutIntoWrites(t *testing.T) {
	t.Parallel()
	head := headRecord(t, tunnel.CopyBegin{Project: "p1", Schema: 3, Mark: "m"})
	all := packed(t, head, &pb.HostFrame{Kind: tunnel.KindMoveRows, Stream: "threads", Body: []byte("[]")})
	for _, n := range []int{1, 3, 4, 5, 17, len(all)} {
		var out bytes.Buffer
		h := &copyHead{w: &out, project: "p1"}
		for at := 0; at < len(all); at += n {
			b := all[at:min(at+n, len(all))]
			if got, err := h.Write(b); err != nil || got != len(b) {
				t.Fatalf("pieces of %d: wrote %d of %d, %v", n, got, len(b), err)
			}
		}
		if !h.read || h.begin.Schema != 3 || h.begin.Mark != "m" || !bytes.Equal(out.Bytes(), all) {
			t.Fatalf("pieces of %d: read %v, head %+v, %d bytes passed on of %d", n, h.read, h.begin, out.Len(), len(all))
		}
	}
}

func TestAHeadLongerThanAHeadMayBeIsRefusedBeforeItIsHeld(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	h := &copyHead{w: &out, project: "p1"}
	if _, err := h.Write(binary.BigEndian.AppendUint32(nil, 1<<16+1)); err == nil {
		t.Fatal("a head of more than 64 KiB was waited for")
	}
	body, _ := proto.Marshal(&pb.HostFrame{Kind: tunnel.KindCopyHead, Body: []byte(`{"project":"p1"`)})
	h = &copyHead{w: &out, project: "p1"}
	if _, err := h.Write(append(binary.BigEndian.AppendUint32(nil, uint32(len(body))), body...)); err == nil || out.Len() != 0 {
		t.Fatalf("a head whose JSON is cut short was passed on (err %v)", err)
	}
}
