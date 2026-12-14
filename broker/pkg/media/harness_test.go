package media

import (
	"context"
	"crypto/tls"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/quic-go/quic-go"

	"example.com/app/shared/common"
	"example.com/app/shared/media"
)

// rig is a media process on loopback with two workspaces in its data folder.
type rig struct {
	m         *Server
	a, b      *workspaceCA
	computers string
	turn      string
}

func listenUDP(t *testing.T) net.PacketConn {
	t.Helper()
	c, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func newRig(t *testing.T) *rig {
	t.Helper()
	dir := t.TempDir()
	r := &rig{a: newWorkspaceCA(t, dir), b: newWorkspaceCA(t, filepath.Join(dir, "ws-b"))}
	ln := Listeners{Computers: listenUDP(t), WebRTC: listenUDP(t), TURN: listenUDP(t)}
	r.computers, r.turn = ln.Computers.LocalAddr().String(), ln.TURN.LocalAddr().String()
	m, err := New(Config{DataDir: dir, PublicIP: net.IPv4(127, 0, 0, 1)}, ln)
	if err != nil {
		t.Fatal(err)
	}
	r.m = m
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { _ = m.Serve(ctx); close(done) }()
	t.Cleanup(func() {
		cancel()
		<-done
		_ = ln.Computers.Close()
		_ = ln.WebRTC.Close()
		_ = ln.TURN.Close()
	})
	return r
}

// fakeComputer is a daemon's end of the media link: it sends frames and keeps what the media process sends down.
type fakeComputer struct {
	conn  *quic.Conn
	video *quic.SendStream
	audio *quic.SendStream
	down  chan media.Record
}

func dialComputer(ctx context.Context, addr string, pin string, cert tls.Certificate, session string) (*fakeComputer, error) {
	tc := &tls.Config{
		MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}, NextProtos: []string{media.ALPN},
		ServerName:         common.ServerName(pin),
		InsecureSkipVerify: true, // the daemon checks the media process; this test checks the other way
	}
	conn, err := quic.DialAddr(ctx, addr, tc, &quic.Config{MaxIdleTimeout: 5 * time.Second})
	if err != nil {
		return nil, err
	}
	c := &fakeComputer{conn: conn, down: make(chan media.Record, 1024)}
	ctl, err := conn.OpenStreamSync(ctx)
	if err == nil {
		err = media.WriteHello(ctl, media.Hello{Stream: media.StreamControl, Session: session})
	}
	if err == nil {
		c.video, err = conn.OpenUniStreamSync(ctx)
	}
	if err == nil {
		err = media.WriteHello(c.video, media.Hello{Stream: media.StreamVideo, Session: session})
	}
	if err == nil {
		c.audio, err = conn.OpenUniStreamSync(ctx)
	}
	if err == nil {
		err = media.WriteHello(c.audio, media.Hello{Stream: media.StreamAudio, Session: session})
	}
	if err != nil {
		_ = conn.CloseWithError(0, "")
		return nil, err
	}
	go func() {
		rd := media.NewReader(ctl)
		for {
			r, err := rd.Next()
			if err != nil {
				return
			}
			c.down <- r
		}
	}()
	return c, nil
}

func (c *fakeComputer) close() { _ = c.conn.CloseWithError(0, "") }

// IDR and non-IDR slices in Annex B, enough for the packetiser to tell them apart.
var (
	idrSlice = []byte{0, 0, 0, 1, 0x65, 0x88, 0x84, 0x00, 0x33}
	pSlice   = []byte{0, 0, 0, 1, 0x41, 0x9a, 0x02, 0x04}
	opusPkt  = []byte{0xfc, 0xff, 0xfe}
)

// stream plays the computer's encoder: a frame each 16 ms, a keyframe only when the media process asks for one,
// and a sound packet each 20 ms, until ctx ends. It returns how many keyframes were asked for.
func (c *fakeComputer) stream(ctx context.Context, asked chan<- media.Record) {
	tick := time.NewTicker(16 * time.Millisecond)
	defer tick.Stop()
	idx, wantKey := uint64(0), false
	for {
		select {
		case <-ctx.Done():
			return
		case r := <-c.down:
			if r.Kind == media.KindControl && r.Control.Op == media.OpKeyframe {
				wantKey = true
			}
			if asked != nil {
				asked <- r
			}
		case <-tick.C:
			idx++
			f := media.Frame{Index: idx, Duration: 1500, Payload: pSlice}
			if wantKey {
				f.Flags, f.Payload, wantKey = media.FlagKeyframe, idrSlice, false
			}
			if media.Write(c.video, media.Record{Kind: media.KindVideo, Frame: f}) != nil {
				return
			}
			if media.Write(c.audio, media.Record{Kind: media.KindAudio, Frame: media.Frame{Index: idx, Duration: 1800, Payload: opusPkt}}) != nil {
				return
			}
		}
	}
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
