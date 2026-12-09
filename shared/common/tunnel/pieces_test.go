package tunnel

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
)

func TestPiecesSendsFullPiecesAsTheyFillAndTheRestOnFlush(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name          string
		total, step   int
		beforeFlush   int
		afterFlush    int
		lastPieceSize int
	}{
		{"nothing", 0, 1, 0, 0, 0},
		{"less than a piece", 100, 100, 0, 1, 100},
		{"exactly a piece", HTTPPiece, HTTPPiece, 1, 1, HTTPPiece},
		{"a piece and a byte", HTTPPiece + 1, HTTPPiece + 1, 1, 2, 1},
		{"three and a half in one write", 3*HTTPPiece + HTTPPiece/2, 1 << 30, 3, 4, HTTPPiece / 2},
		{"two pieces in small writes", 2 * HTTPPiece, 7001, 2, 2, HTTPPiece},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			plain := make([]byte, tc.total)
			for i := range plain {
				plain[i] = byte(i * 7)
			}
			var sent [][]byte
			p := &Pieces{Send: func(b []byte) error { sent = append(sent, bytes.Clone(b)); return nil }}
			for rest := plain; len(rest) > 0; {
				n := min(tc.step, len(rest))
				if w, err := p.Write(rest[:n]); err != nil || w != n {
					t.Fatalf("Write = %d, %v", w, err)
				}
				rest = rest[n:]
			}
			if len(sent) != tc.beforeFlush {
				t.Fatalf("%d pieces sent before Flush, want %d", len(sent), tc.beforeFlush)
			}
			if err := p.Flush(); err != nil {
				t.Fatal(err)
			}
			if err := p.Flush(); err != nil {
				t.Fatal(err)
			}
			if len(sent) != tc.afterFlush {
				t.Fatalf("%d pieces sent after Flush, want %d", len(sent), tc.afterFlush)
			}
			for i, s := range sent {
				if len(s) > HTTPPiece || (i < len(sent)-1 && len(s) != HTTPPiece) {
					t.Fatalf("piece %d has %d bytes", i, len(s))
				}
			}
			if len(sent) > 0 && len(sent[len(sent)-1]) != tc.lastPieceSize {
				t.Fatalf("the last piece has %d bytes, want %d", len(sent[len(sent)-1]), tc.lastPieceSize)
			}
			if !bytes.Equal(bytes.Join(sent, nil), plain) {
				t.Fatal("the pieces do not join to what was written")
			}
		})
	}
}

func TestPiecesAreNotChangedByLaterWrites(t *testing.T) {
	t.Parallel()
	var sent [][]byte
	p := &Pieces{Send: func(b []byte) error { sent = append(sent, b); return nil }}
	first := bytes.Repeat([]byte{1}, HTTPPiece)
	if _, err := p.Write(first); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Write(bytes.Repeat([]byte{2}, HTTPPiece)); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(sent[0], first) {
		t.Fatal("a piece that was sent changed when more was written")
	}
}

func TestPiecesPassOnAFailedSend(t *testing.T) {
	t.Parallel()
	boom := errors.New("the other end is away")
	p := &Pieces{Send: func([]byte) error { return boom }}
	if _, err := p.Write(make([]byte, 10)); err != nil {
		t.Fatalf("a write that sends nothing failed: %v", err)
	}
	if err := p.Flush(); !errors.Is(err, boom) {
		t.Fatalf("Flush = %v", err)
	}
	if n, err := p.Write(make([]byte, HTTPPiece)); !errors.Is(err, boom) || n != 0 {
		t.Fatalf("Write = %d, %v", n, err)
	}
}

func TestSealInfosTellProjectsAndComputersApart(t *testing.T) {
	t.Parallel()
	if BackupInfo("p1") == BackupInfo("p2") {
		t.Fatal("two projects' backups share an info")
	}
	if RestoreInfo("p1", "m1") == RestoreInfo("p1", "m2") || RestoreInfo("p1", "m1") == RestoreInfo("p2", "m1") {
		t.Fatal("two restores share an info")
	}
	if BackupInfo("p1") == RestoreInfo("p1", "") {
		t.Fatal("a backup and a restore share an info")
	}
}

func TestBodiesKeepTheirWireNames(t *testing.T) {
	t.Parallel()
	for want, v := range map[string]any{
		`{"project":"p","schema":44}`:                                     MoveBegin{Project: "p", Schema: 44},
		`{"project":"p","schema":44,"mark":"m","from":"m1"}`:              CopyBegin{Project: "p", Schema: 44, Mark: "m", From: "m1"},
		`{"project":"p","machine":"m2","for":"m1"}`:                       CopyTake{Project: "p", Machine: "m2", For: "m1"},
		`{"project":"p","machine":"m2","for":"","lost":"m1","made_ms":5}`: CopyTake{Project: "p", Machine: "m2", Lost: "m1", MadeMs: 5},
		`{"project":"p","key":"AQI="}`:                                    BackupBegin{Project: "p", Key: []byte{1, 2}},
		`{"project":"p","machine":"m","key":"AQI="}`:                      BackupIn{Project: "p", Machine: "m", Key: []byte{1, 2}},
		`{"method":"GET","path":"/v1/x","length":0}`:                      HTTPOpen{Method: "GET", Path: "/v1/x"},
		`{"status":404}`:       HTTPHead{Status: 404},
		`{"after":3,"upto":9}`: Window{After: 3, Upto: 9},
		`{"op":"thread.state","thread":"th_1","state":"paused"}`: SideCall{Op: SideThreadState, Thread: "th_1", State: "paused"},
		`{"runs":2,"last_ms":7}`:                                 SideReply{Runs: 2, LastMs: 7},
	} {
		got, err := json.Marshal(v)
		if err != nil || string(got) != want {
			t.Errorf("%T encodes as %s, want %s (%v)", v, got, want, err)
		}
	}
}
