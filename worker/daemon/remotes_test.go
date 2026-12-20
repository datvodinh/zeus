package daemon

import (
	"bufio"
	"io"
	"os"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/media"
)

const fakeHelperEnv = "DAEMON_FAKE_CAPTURE_HELPER"

func TestMain(m *testing.M) {
	if os.Getenv(fakeHelperEnv) != "" {
		fakeCaptureHelper()
		return
	}
	os.Exit(m.Run())
}

// fakeCaptureHelper plays the capture helper while the remote desktop is on: a still at start and every 50 ms, until
// the daemon closes its input.
func fakeCaptureHelper() {
	out := bufio.NewWriter(os.Stdout)
	still := func() {
		_ = media.Write(out, media.Record{Kind: media.KindStill, Still: media.Still{Width: 4, Height: 3, JPEG: []byte{0xFF, 0xD8, 0xFF}}})
		_ = out.Flush()
	}
	still()
	go func() {
		for range time.Tick(50 * time.Millisecond) {
			still()
		}
	}()
	_, _ = io.Copy(io.Discard, os.Stdin)
}

func remoteReport(state string) func(*pb.Request) bool {
	return func(r *pb.Request) bool { return r.GetRemoteReport().GetState() == state }
}

// TestTheRemoteDesktopFollowsTheBroker: a daemon with a capture helper offers a remote desktop, off; the broker's
// switch starts the helper, whose stills go up as the computer's remote:<machine> frames, and stops it; a watch
// whose media process does not answer is reported, not left hanging.
func TestTheRemoteDesktopFollowsTheBroker(t *testing.T) {
	alone(t)
	t.Setenv(fakeHelperEnv, "1")
	a := newAuthority(t)
	st := pairedState(t, a)
	b := newTLSBroker(t, a, "/v1/daemon", func(c *wire.Conn) { challenge(c, "nonce-1") }, func(_ *wire.Conn, req *pb.Request) (*pb.Response, error) {
		if req.GetDaemonHello() != nil {
			return &pb.Response{Ok: true, Result: &pb.Response_Hello{Hello: &pb.HelloResult{HeartbeatS: 1}}}, nil
		}
		return nil, nil
	})
	runningWith(t, st, b, Config{RecordsURL: noRecords, RemoteHelper: os.Args[0], RemoteSunshine: "unused"})
	hello := b.await(t, "the hello", 1, isHello).GetDaemonHello()
	if r := hello.GetFacts().GetScreen().GetRemote(); r.GetState() != "off" || len(r.GetCodecs()) == 0 {
		t.Fatalf("the hello's remote desktop = %v", r)
	}
	conn := b.connections()[0]
	push := func(e *pb.Event) {
		t.Helper()
		if err := conn.Push(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
	push(&pb.Event{Kind: &pb.Event_RemoteSwitch{RemoteSwitch: &pb.RemoteSwitch{On: true}}})
	still := b.await(t, "a still", 1, func(r *pb.Request) bool {
		return r.GetScreenFrame().GetDesktop() == "remote:"+st.MachineID
	}).GetScreenFrame()
	if !still.GetCover() || still.GetWidth() != 4 || still.GetHeight() != 3 || len(still.GetJpeg()) == 0 {
		t.Fatalf("still = %v", still)
	}
	b.await(t, "ready", 1, remoteReport("ready"))

	push(&pb.Event{Kind: &pb.Event_ScreenWatch{ScreenWatch: &pb.ScreenWatch{
		Desktop: "remote:" + st.MachineID, On: true, Session: "s1", MediaAddr: "127.0.0.1:1", Codec: "h264",
	}}})
	unreachable := b.await(t, "the watch's failure", 1, remoteReport("unavailable")).GetRemoteReport()
	if unreachable.GetReason() != "quic" {
		t.Fatalf("report = %v", unreachable)
	}

	push(&pb.Event{Kind: &pb.Event_RemoteSwitch{RemoteSwitch: &pb.RemoteSwitch{On: false}}})
	b.await(t, "off", 1, remoteReport("off"))
	stills := func() int {
		n := 0
		for _, r := range b.all() {
			if r.GetScreenFrame().GetDesktop() == "remote:"+st.MachineID {
				n++
			}
		}
		return n
	}
	time.Sleep(200 * time.Millisecond)
	before := stills()
	time.Sleep(300 * time.Millisecond)
	if after := stills(); after != before {
		t.Fatalf("stills went on after the switch went off: %d then %d", before, after)
	}
}
