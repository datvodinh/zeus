package daemon

import (
	"bufio"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

func snapshotBroker(t *testing.T) (*pb.DaemonHello, *tlsBroker, func(on bool)) {
	t.Helper()
	alone(t)
	a := newAuthority(t)
	st := pairedState(t, a)
	b := newTLSBroker(t, a, "/v1/daemon", func(c *wire.Conn) { challenge(c, "nonce-1") }, func(_ *wire.Conn, req *pb.Request) (*pb.Response, error) {
		if req.GetDaemonHello() != nil {
			return &pb.Response{Ok: true, Result: &pb.Response_Hello{Hello: &pb.HelloResult{HeartbeatS: 1}}}, nil
		}
		return nil, nil
	})
	runningWith(t, st, b, Config{RecordsURL: noRecords})
	hello := b.await(t, "the hello", 1, isHello).GetDaemonHello()
	conn := b.connections()[0]
	return hello, b, func(on bool) {
		t.Helper()
		if err := conn.Push(t.Context(), &pb.Event{Kind: &pb.Event_SnapshotSwitch{SnapshotSwitch: &pb.SnapshotSwitch{On: on}}}); err != nil {
			t.Fatal(err)
		}
	}
}

func snapshotReport(state, reason string) func(*pb.Request) bool {
	return func(r *pb.Request) bool {
		return r.GetSnapshotReport() != nil && r.GetSnapshotReport().State == state && r.GetSnapshotReport().Reason == reason
	}
}

// A daemon with no X display says so in its hello and when the pictures are turned on, and sends none.
func TestSnapshotsWithoutADisplaySayDisplay(t *testing.T) {
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("XDG_SESSION_TYPE", "tty")
	hello, b, push := snapshotBroker(t)
	if s := hello.GetFacts().GetScreen().GetSnapshots(); s.GetState() != "unavailable" || s.GetReason() != "display" {
		t.Fatalf("the hello's pictures = %v", s)
	}
	push(true)
	b.await(t, "unavailable with display", 1, snapshotReport("unavailable", "display"))
	for _, r := range b.all() {
		if r.GetScreenFrame() != nil {
			t.Fatal("a picture came from a computer with no display")
		}
	}
}

// With a real X server in use, the daemon says pictures are off, sends one as snapshot:<machine> when they are
// turned on, and none after they are turned off.
func TestSnapshotsFromAnXServer(t *testing.T) {
	path, err := exec.LookPath("Xvfb")
	if err != nil {
		t.Skip("no Xvfb")
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), path, "-displayfd", "3", "-screen", "0", "800x600x24", "-nolisten", "tcp", "-noreset")
	cmd.ExtraFiles = []*os.File{w}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Wait() })
	_ = w.Close()
	// It takes a number that is free, and says it once it takes connections.
	display, err := bufio.NewReader(r).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DISPLAY", ":"+strings.TrimSpace(display))
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("XDG_SESSION_TYPE", "x11")
	t.Setenv("XDG_SESSION_ID", "")
	hello, b, push := snapshotBroker(t)
	if s := hello.GetFacts().GetScreen().GetSnapshots(); s.GetState() != "off" {
		t.Fatalf("the hello's pictures = %v", s)
	}
	push(true)
	f := b.await(t, "a picture", 1, func(r *pb.Request) bool { return r.GetScreenFrame() != nil }).GetScreenFrame()
	if f.GetCover() || f.GetWidth() != 800 || len(f.GetJpeg()) == 0 || f.GetDesktop() == "" {
		t.Fatalf("picture = %v", f.GetDesktop())
	}
	push(false)
	pictures := func() int {
		n := 0
		for _, r := range b.all() {
			if r.GetScreenFrame() != nil {
				n++
			}
		}
		return n
	}
	time.Sleep(200 * time.Millisecond)
	n := pictures()
	time.Sleep(600 * time.Millisecond)
	if pictures() != n {
		t.Fatal("a picture came after pictures were turned off")
	}
}
