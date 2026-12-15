package host

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

func beginCopy(t *testing.T, s *Service, b tunnel.CopyBegin) {
	t.Helper()
	body, _ := json.Marshal(b)
	if _, err := s.keep(&pb.HostFrame{Kind: tunnel.KindCopyBegin, Body: body}); err != nil {
		t.Fatal(err)
	}
}

// piece is one record of a copy as the giving computer makes it.
func piece(t *testing.T, kind, stream string, body []byte) []byte {
	t.Helper()
	b, err := proto.Marshal(&pb.HostFrame{Kind: kind, Stream: stream, Body: body})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func keptMarks(t *testing.T, s *Service) map[string]tunnel.CopyBegin {
	t.Helper()
	raw, err := s.keep(&pb.HostFrame{Kind: tunnel.KindCopyList})
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]tunnel.CopyBegin
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestACopyIsListedOnlyOnceItIsCommittedAndHoldsItsHeadThenItsPieces(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	begin := tunnel.CopyBegin{Project: "p1", Schema: 7, Mark: "m1", From: "mac_a"}
	beginCopy(t, s, begin)
	rows := piece(t, tunnel.KindMoveRows, "threads", []byte(`[{"id":"t1"}]`))
	if _, err := s.keep(&pb.HostFrame{Kind: tunnel.KindCopyPiece, Body: rows}); err != nil {
		t.Fatal(err)
	}
	if m := keptMarks(t, s); len(m) != 0 {
		t.Fatalf("a copy still on its way is listed: %v", m)
	}
	if _, err := s.keep(frame(tunnel.KindCopyCommit, "p1")); err != nil {
		t.Fatal(err)
	}
	if m := keptMarks(t, s); m["p1"] != begin || len(m) != 1 {
		t.Fatalf("listed %v, want %v", m, begin)
	}
	raw, err := keptCopy(t, s, "p1")
	if err != nil {
		t.Fatal(err)
	}
	got := unpacked(t, raw)
	if len(got) != 2 || got[0].Kind != tunnel.KindCopyHead || got[1].Kind != tunnel.KindMoveRows || got[1].Stream != "threads" {
		t.Fatalf("the copy holds %v", got)
	}
	var head tunnel.CopyBegin
	if json.Unmarshal(got[0].Body, &head) != nil || head != begin {
		t.Fatalf("the head says %s", got[0].Body)
	}
}

func TestAKeptCopyTellsTheDaemonToKeepTheProjectsClone(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	var kept []string
	s.Kept = func(p string) { kept = append(kept, p) }
	beginCopy(t, s, tunnel.CopyBegin{Project: "p1", Schema: 7, Mark: "m1"})
	if len(kept) != 0 {
		t.Fatalf("told of a copy still on its way: %v", kept)
	}
	if _, err := s.keep(frame(tunnel.KindCopyCommit, "p1")); err != nil {
		t.Fatal(err)
	}
	beginCopy(t, s, tunnel.CopyBegin{Project: "p2", Schema: 7, Mark: "m2"})
	if _, err := s.keep(&pb.HostFrame{Kind: tunnel.KindCopyAbort}); err != nil {
		t.Fatal(err)
	}
	if len(kept) != 1 || kept[0] != "p1" {
		t.Fatalf("told %v, want p1 alone", kept)
	}
}

func TestACopyGivenUpLeavesTheOneKeptBefore(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"abort", "another begins and is aborted"} {
		t.Run(how, func(t *testing.T) {
			s, _ := newService(t)
			first := tunnel.CopyBegin{Project: "p1", Schema: 7, Mark: "old"}
			beginCopy(t, s, first)
			if _, err := s.keep(frame(tunnel.KindCopyCommit, "p1")); err != nil {
				t.Fatal(err)
			}
			before, _ := keptCopy(t, s, "p1")
			beginCopy(t, s, tunnel.CopyBegin{Project: "p1", Schema: 7, Mark: "new"})
			if _, err := s.keep(&pb.HostFrame{Kind: tunnel.KindCopyPiece, Body: piece(t, tunnel.KindMoveRows, "threads", []byte("[]"))}); err != nil {
				t.Fatal(err)
			}
			if how == "another begins and is aborted" {
				beginCopy(t, s, tunnel.CopyBegin{Project: "p1", Schema: 7, Mark: "newer"})
			}
			if _, err := s.keep(frame(tunnel.KindCopyAbort, "p1")); err != nil {
				t.Fatal(err)
			}
			if m := keptMarks(t, s); m["p1"] != first {
				t.Fatalf("listed %v, want the copy kept before", m)
			}
			after, err := keptCopy(t, s, "p1")
			if err != nil || !bytes.Equal(before, after) {
				t.Fatalf("the copy kept before changed (err %v)", err)
			}
			_, err = s.keep(frame(tunnel.KindCopyCommit, "p1"))
			wantCode(t, err, "failed_precondition")
		})
	}
}

func TestKeepingACopyIsRefused(t *testing.T) {
	t.Parallel()
	head := piece(t, tunnel.KindMoveRows, "threads", []byte("[]"))
	cases := []struct {
		name string
		// begun says a copy of p1 is on its way when the frame comes.
		begun bool
		f     *pb.HostFrame
		want  string
	}{
		{"a piece with no copy begun", false, &pb.HostFrame{Kind: tunnel.KindCopyPiece, Body: head}, "failed_precondition"},
		{"a backup piece with no backup begun", false, &pb.HostFrame{Kind: tunnel.KindBackupPiece, Body: head}, "failed_precondition"},
		{"a commit with no copy begun", false, frame(tunnel.KindCopyCommit, "p1"), "failed_precondition"},
		{"a begin that is not JSON", false, frame(tunnel.KindCopyBegin, "p1"), "bad_request"},
		{"a begin cut short", false, frame(tunnel.KindCopyBegin, `{"project":"p1","sch`), "bad_request"},
		{"a begin that names no project", false, frame(tunnel.KindCopyBegin, `{"schema":7}`), "bad_request"},
		{"a begin whose project is a path", false, frame(tunnel.KindCopyBegin, `{"project":"../p1"}`), "internal"},
		{"a commit of another project", true, frame(tunnel.KindCopyCommit, "p2"), "failed_precondition"},
		{"a backup's piece inside a copy", true, &pb.HostFrame{Kind: tunnel.KindBackupPiece, Body: head}, "failed_precondition"},
		{"a restore with no box key", false, frame(tunnel.KindBackupInBegin, `{"project":"p1","machine":"m","key":"AAAA"}`), "failed_precondition"},
		{"a kind that is not a step", true, frame("copy.unknown", ""), "bad_request"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := newService(t)
			if c.begun {
				beginCopy(t, s, tunnel.CopyBegin{Project: "p1", Schema: 7})
			}
			_, err := s.keep(c.f)
			wantCode(t, err, c.want)
			if (s.copies.keeping != nil) != c.begun {
				t.Fatalf("a copy on its way: %v, want %v", s.copies.keeping != nil, c.begun)
			}
			if m := keptMarks(t, s); len(m) != 0 {
				t.Fatalf("a refused step kept a copy: %v", m)
			}
			s.keepDrop()
		})
	}
}

func TestACommitOfTheWrongProjectLeavesTheCopyOnItsWay(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	beginCopy(t, s, tunnel.CopyBegin{Project: "p1", Schema: 7})
	if _, err := s.keep(frame(tunnel.KindCopyCommit, "p2")); code(err) != "failed_precondition" {
		t.Fatal(err)
	}
	if _, err := s.keep(frame(tunnel.KindCopyCommit, "p1")); err != nil {
		t.Fatal(err)
	}
	if m := keptMarks(t, s); len(m) != 1 {
		t.Fatalf("listed %v", m)
	}
}

func TestDroppingACopyRemovesItAndOnlyIt(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	for _, p := range []string{"p1", "p2"} {
		beginCopy(t, s, tunnel.CopyBegin{Project: p, Schema: 7})
		if _, err := s.keep(frame(tunnel.KindCopyCommit, p)); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{"p1", "p1", "never-kept"} {
		if _, err := s.keep(frame(tunnel.KindCopyDrop, p)); err != nil {
			t.Fatalf("drop %s: %v", p, err)
		}
	}
	if m := keptMarks(t, s); len(m) != 1 || m["p2"].Project != "p2" {
		t.Fatalf("listed %v, want only p2", m)
	}
	if _, err := keptCopy(t, s, "p1"); err == nil {
		t.Fatal("the dropped copy still opens")
	}
	if _, err := keptCopy(t, s, "p2"); err != nil {
		t.Fatalf("the other copy is gone: %v", err)
	}
}

func TestAPieceLargerThanOneTunnelPieceIsKeptWhole(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	beginCopy(t, s, tunnel.CopyBegin{Project: "p1"})
	big := bytes.Repeat([]byte("0123456789abcdef"), 200_000)
	if _, err := s.keep(&pb.HostFrame{Kind: tunnel.KindCopyPiece, Body: piece(t, tunnel.KindMoveBlob, "b1", big)}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.keep(frame(tunnel.KindCopyCommit, "p1")); err != nil {
		t.Fatal(err)
	}
	raw, err := keptCopy(t, s, "p1")
	if err != nil {
		t.Fatal(err)
	}
	if got := unpacked(t, raw); len(got) != 2 || !bytes.Equal(got[1].Body, big) {
		t.Fatalf("the copy holds %d records and not the piece", len(got))
	}
}

func TestAListOfCopiesThatDoesNotParseReadsAsNone(t *testing.T) {
	t.Parallel()
	for _, body := range []string{"", "{", `["p1"]`, `{"p1":{"project":"p1","schema":"seven"}`} {
		s, _ := newService(t)
		if err := os.MkdirAll(filepath.Dir(s.marksPath()), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(s.marksPath(), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if m := keptMarks(t, s); len(m) != 0 {
			t.Fatalf("%q read as %v", body, m)
		}
	}
}

func TestARecordIsItsLengthThenItsBytes(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	if err := record(&out, []byte("abc")); err != nil {
		t.Fatal(err)
	}
	if err := record(&out, nil); err != nil {
		t.Fatal(err)
	}
	if want := []byte{0, 0, 0, 3, 'a', 'b', 'c', 0, 0, 0, 0}; !bytes.Equal(out.Bytes(), want) {
		t.Fatalf("% x, want % x", out.Bytes(), want)
	}
}
