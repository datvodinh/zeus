package media

import (
	"bytes"
	"strings"
	"testing"
)

func TestHelloRoundTrip(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	if err := WriteHello(&buf, Hello{Stream: StreamControl, Session: "rs_01h"}); err != nil {
		t.Fatal(err)
	}
	if err := WriteHello(&buf, Hello{Stream: StreamVideo, Session: "rs_01h"}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []StreamKind{StreamControl, StreamVideo} {
		h, err := ReadHello(&buf)
		if err != nil || h.Stream != want || h.Session != "rs_01h" {
			t.Fatalf("got %+v, %v; want %d", h, err, want)
		}
	}
}

func TestRefusedHellos(t *testing.T) {
	t.Parallel()
	for _, h := range []Hello{{Stream: 0, Session: "s"}, {Stream: StreamAudio + 1, Session: "s"}, {Stream: StreamVideo}, {Stream: StreamVideo, Session: strings.Repeat("s", MaxSession+1)}} {
		if err := WriteHello(&bytes.Buffer{}, h); err == nil {
			t.Errorf("wrote %+v", h)
		}
	}
	for _, b := range [][]byte{{}, {linkVersion}, {linkVersion + 1, byte(StreamVideo), 1, 's'}, {linkVersion, 9, 1, 's'}, {linkVersion, byte(StreamVideo), 0}, {linkVersion, byte(StreamVideo), 3, 's'}} {
		if _, err := ReadHello(bytes.NewReader(b)); err == nil {
			t.Errorf("read % x", b)
		}
	}
}
