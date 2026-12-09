package host

import (
	"bytes"
	"strings"
	"testing"

	"example.com/app/project/blob"
	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

func newRestore(t *testing.T) (*restore, *blob.Store) {
	t.Helper()
	blobs, err := blob.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return &restore{ctx: t.Context(), blobs: blobs, project: "p1"}, blobs
}

func blobOf(t *testing.T, blobs *blob.Store, name string) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := blobs.Get("p1", name, &out); err != nil {
		t.Fatalf("blob %s: %v", name, err)
	}
	return out.Bytes()
}

func TestOpeningACopyPutsEachBlobBackHoweverTheCopyIsCutIntoWrites(t *testing.T) {
	t.Parallel()
	big := bytes.Repeat([]byte("blob"), 50_000)
	all := packed(t,
		headRecord(t, tunnel.CopyBegin{Project: "p1"}),
		&pb.HostFrame{Kind: tunnel.KindMoveBlob, Stream: "b1", Body: big[:70_000]},
		&pb.HostFrame{Kind: tunnel.KindMoveBlob, Stream: "b1", Body: big[70_000:]},
		&pb.HostFrame{Kind: tunnel.KindMoveBlobEnd, Stream: "b1"},
		&pb.HostFrame{Kind: tunnel.KindMoveBlobEnd, Stream: "empty"},
		&pb.HostFrame{Kind: tunnel.KindMoveBlob, Stream: "b2", Body: []byte("second")},
		&pb.HostFrame{Kind: tunnel.KindMoveBlobEnd, Stream: "b2"},
	)
	for _, n := range []int{1, 7, 4096, len(all)} {
		r, blobs := newRestore(t)
		for at := 0; at < len(all); at += n {
			if _, err := r.Write(all[at:min(at+n, len(all))]); err != nil {
				t.Fatalf("writes of %d: %v", n, err)
			}
		}
		r.drop()
		if len(r.buf) != 0 {
			t.Fatalf("writes of %d: %d bytes left over", n, len(r.buf))
		}
		if !bytes.Equal(blobOf(t, blobs, "b1"), big) || string(blobOf(t, blobs, "b2")) != "second" || len(blobOf(t, blobs, "empty")) != 0 {
			t.Fatalf("writes of %d: the blobs are not what the copy held", n)
		}
	}
}

func TestACopyThatIsNotRecordsOfACopyStopsTheRestore(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		body func(t *testing.T) []byte
		want string
	}{
		{"a record that is not a frame", func(*testing.T) []byte { return []byte{0, 0, 0, 2, 0xff, 0xff} }, ""},
		{"a record of a kind a copy never holds", func(t *testing.T) []byte {
			return packed(t, &pb.HostFrame{Kind: tunnel.KindMoveCommit, Body: []byte("p1")})
		}, "move.commit"},
		{"a piece of one blob inside another", func(t *testing.T) []byte {
			return packed(t, &pb.HostFrame{Kind: tunnel.KindMoveBlob, Stream: "b1", Body: []byte("x")}, &pb.HostFrame{Kind: tunnel.KindMoveBlob, Stream: "b2", Body: []byte("y")})
		}, "b2 inside b1"},
		{"a blob whose name is a path", func(t *testing.T) []byte {
			return packed(t, &pb.HostFrame{Kind: tunnel.KindMoveBlobEnd, Stream: "../b1"})
		}, "bad blob name"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, _ := newRestore(t)
			_, err := r.Write(c.body(t))
			r.drop()
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err %v, want one that says %q", err, c.want)
			}
		})
	}
}

func TestACopyThatEndsInsideARecordLeavesTheRestToTellBy(t *testing.T) {
	t.Parallel()
	all := packed(t, &pb.HostFrame{Kind: tunnel.KindMoveBlob, Stream: "b1", Body: []byte("half")}, &pb.HostFrame{Kind: tunnel.KindMoveBlobEnd, Stream: "b1"})
	r, _ := newRestore(t)
	if _, err := r.Write(all[:len(all)-3]); err != nil {
		t.Fatal(err)
	}
	r.drop()
	if len(r.buf) == 0 {
		t.Fatal("a copy that ends inside a record left nothing over to tell by")
	}
}

func TestTakingAProjectOverIsRefused(t *testing.T) {
	t.Parallel()
	stopped, _ := newService(t)
	halfway, _ := runningService(t)
	take := `{"project":"p1","machine":"mac_b","for":"mac_a"}`
	cases := []struct {
		name string
		s    *Service
		f    *pb.HostFrame
		want string
	}{
		{"a take that is not JSON", stopped, frame(tunnel.KindCopyTake, "p1"), "bad_request"},
		{"a take cut short", stopped, frame(tunnel.KindCopyTake, take[:20]), "bad_request"},
		{"a take that names no project", stopped, frame(tunnel.KindCopyTake, `{"machine":"mac_b"}`), "bad_request"},
		{"a take that names no computer", stopped, frame(tunnel.KindCopyTake, `{"project":"p1"}`), "bad_request"},
		{"a return that names no computer", stopped, frame(tunnel.KindCopyReturn, `{"project":"p1"}`), "bad_request"},
		{"a take with no project side", stopped, frame(tunnel.KindCopyTake, take), "unavailable"},
		{"a return with no project side", stopped, frame(tunnel.KindCopyReturn, take), "unavailable"},
		{"rows put aside with no project side", stopped, frame(tunnel.KindCopyAside, "p1"), "unavailable"},
		{"a take with no records open", halfway, frame(tunnel.KindCopyTake, take), "unavailable"},
		{"a return with no records open", halfway, frame(tunnel.KindCopyReturn, take), "unavailable"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := c.s.serve(t.Context(), c.f)
			wantCode(t, err, c.want)
		})
	}
}
