package desktops

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

func unavailable(t *testing.T, err error, reason, what string) {
	t.Helper()
	var re *stack.RPCError
	if !errors.As(err, &re) || re.Code != "unavailable" || re.Reason != reason {
		t.Errorf("%s: %v, want unavailable (%s)", what, err, reason)
	}
}

func machineNamed(t *testing.T, app *stack.App, name string) *pb.Machine {
	t.Helper()
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == name {
			return m
		}
	}
	t.Fatalf("no machine %s", name)
	return nil
}

// A computer whose daemon has no capture helper lists no remote desktop and cannot turn one on or open one; an
// answer for a session nobody opened finds nothing.
func TestNoRemoteDesktopWithoutItsHelper(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	app.Subscribe("fleet")
	b.Pair(app, stack.MachineOpts{Name: "desk", Role: "computer"})
	desk := machineNamed(t, app, "desk")
	if desk.GetScreen().GetRemote() != nil {
		t.Fatalf("machine %+v", desk)
	}
	kit.StepUp(t, br)
	on := true
	_, err := app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: desk.Id, Decision: "update", RemoteDesktop: &on}})
	unavailable(t, err, "helper", "turned on")
	_, err = app.Try(&pb.Request_RemoteWatch{RemoteWatch: &pb.RemoteWatch{Machine: desk.Id, On: true, Codecs: []string{"h264"}}})
	unavailable(t, err, "helper", "opened")
	_, err = app.Try(&pb.Request_RemoteAnswer{RemoteAnswer: &pb.RemoteAnswer{Session: "s", Sdp: "v=0"}})
	var re *stack.RPCError
	if !errors.As(err, &re) || re.Code != "not_found" {
		t.Errorf("an answer for no session: %v", err)
	}
}

// A computer with a capture helper has a remote desktop, off. Turning it on takes your passkey; it is then ready with
// its first still, the thumbnail an app reads, which follows each new one. A broker with no media process cannot
// open it as video. Turning it off needs no passkey and forgets the still.
func TestRemoteDesktopSwitchAndStill(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	app.Subscribe("fleet")
	b.Pair(app, stack.MachineOpts{Name: "mac", Role: "computer", RemoteDesktop: true})
	b.SQL(`UPDATE web_sessions SET stepup_at = NULL`)
	mac := machineNamed(t, app, "mac")
	if r := mac.GetScreen().GetRemote(); r.GetState() != "off" || len(r.GetCodecs()) == 0 || r.GetStillMs() != 0 {
		t.Fatalf("remote desktop before it is on: %+v", r)
	}
	on, off := true, false
	_, err := app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: mac.Id, Decision: "update", RemoteDesktop: &on}})
	refusedFor(t, err, "passkey", "turned on without the passkey")
	kit.StepUp(t, br)
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: mac.Id, Decision: "update", RemoteDesktop: &on}})
	app.Wait("fleet", 20*time.Second, "the remote desktop ready with a still", func(ev *pb.StreamEvent) bool {
		r := ev.GetComputer().GetMachine().GetScreen().GetRemote()
		return ev.GetComputer().GetMachine().GetId() == mac.Id && r.GetState() == "ready" && r.GetStillMs() > 0
	})

	desktop := "remote:" + mac.Id
	app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Desktop: desktop, On: true, Thumb: true}})
	stills := func() int {
		n := 0
		for _, f := range app.Frames() {
			if f.Desktop == desktop && f.Thumb && len(f.Jpeg) > 0 {
				n++
			}
		}
		return n
	}
	stack.Eventually(t, 10*time.Second, "the newest still at once, then the next", func() bool { return stills() >= 2 })
	_, err = app.Try(&pb.Request_RemoteWatch{RemoteWatch: &pb.RemoteWatch{Machine: mac.Id, On: true, Codecs: []string{"h264"}}})
	unavailable(t, err, "media", "opened with no media process")

	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: mac.Id, Decision: "update", RemoteDesktop: &off}})
	app.Wait("fleet", 20*time.Second, "the remote desktop off", func(ev *pb.StreamEvent) bool {
		r := ev.GetComputer().GetMachine().GetScreen().GetRemote()
		return ev.GetComputer().GetMachine().GetId() == mac.Id && r.GetState() == "off" && r.GetStillMs() == 0
	})
}

// Opening a computer's remote desktop opens its media session, which the computer links to over QUIC and sends video
// to, and answers the app with the offer and TURN credentials for this watch only. The app can drive it and hand it
// back; a second open shares the session; leaving closes it, as does turning it off while someone watches.
func TestRemoteDesktopVideoSession(t *testing.T) {
	dir := t.TempDir()
	media := stack.StartMedia(t, dir)
	b := stack.StartBroker(t, stack.Options{DataDir: dir, Args: media.BrokerArgs()})
	br, app := b.Owner()
	app.Subscribe("fleet")
	b.Pair(app, stack.MachineOpts{Name: "mac", Role: "computer", RemoteDesktop: true})
	mac := machineNamed(t, app, "mac")
	kit.StepUp(t, br)
	on, off := true, false
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: mac.Id, Decision: "update", RemoteDesktop: &on}})
	app.Wait("fleet", 20*time.Second, "the remote desktop ready", func(ev *pb.StreamEvent) bool {
		return ev.GetComputer().GetMachine().GetId() == mac.Id && ev.GetComputer().GetMachine().GetScreen().GetRemote().GetState() == "ready"
	})

	watch := func() *pb.ScreenLive {
		t.Helper()
		return app.Do(&pb.Request_RemoteWatch{RemoteWatch: &pb.RemoteWatch{Machine: mac.Id, On: true, Codecs: []string{"h264"}}}).GetScreenLive()
	}
	desktop := "remote:" + mac.Id
	_, err := app.Try(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Desktop: desktop, TakeOver: true}})
	if re := (*stack.RPCError)(nil); !errors.As(err, &re) || re.Code != "conflict" {
		t.Errorf("driven before it was opened: %v", err)
	}
	live := watch()
	if live.GetSession() == "" || live.GetMachine() != mac.Id || live.GetCodec() != "h264" || !strings.Contains(live.GetOffer(), "m=video") {
		t.Fatalf("live = %v", live)
	}
	ice := live.GetIceServers()
	if len(ice) != 1 || len(ice[0].Urls) == 0 || !strings.HasPrefix(ice[0].Urls[0], "turn:127.0.0.1:") || ice[0].Username == "" || ice[0].Credential == "" {
		t.Fatalf("ice servers = %v", ice)
	}
	stack.Eventually(t, 20*time.Second, "the computer's video at the media process", func() bool {
		s := media.Session(live.Session)
		return s != nil && s.Computer && s.Viewers == 1 && s.Frames > 0
	})
	row := func(what string, ok func(*pb.RemoteDesktop) bool) {
		t.Helper()
		app.Wait("fleet", 10*time.Second, what, func(ev *pb.StreamEvent) bool {
			return ev.GetComputer().GetMachine().GetId() == mac.Id && ok(ev.GetComputer().GetMachine().GetScreen().GetRemote())
		})
	}
	b.SQL(`UPDATE web_sessions SET stepup_at = NULL`)
	_, err = app.Try(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Desktop: desktop, TakeOver: true}})
	refusedFor(t, err, "passkey", "taken without the passkey")
	kit.StepUp(t, br)
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Desktop: desktop, TakeOver: true}})
	row("driven by you, one app watching", func(r *pb.RemoteDesktop) bool { return r.GetDriver() == "you" && r.GetViewers() == 1 })
	other := br.Open()
	other.Do(&pb.Request_RemoteWatch{RemoteWatch: &pb.RemoteWatch{Machine: mac.Id, On: true}})
	other.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Desktop: desktop}})
	row("an app that only watches hands nothing back", func(r *pb.RemoteDesktop) bool { return r.GetDriver() == "you" && r.GetViewers() == 2 })
	other.Do(&pb.Request_RemoteWatch{RemoteWatch: &pb.RemoteWatch{Machine: mac.Id}})
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Desktop: desktop}})
	row("handed back", func(r *pb.RemoteDesktop) bool { return r.GetDriver() == "none" })
	if again := watch(); again.GetSession() != live.Session {
		t.Fatalf("a second open made session %s beside %s", again.GetSession(), live.Session)
	}
	app.Do(&pb.Request_RemoteWatch{RemoteWatch: &pb.RemoteWatch{Machine: mac.Id}})
	stack.Eventually(t, 10*time.Second, "the session closed when the app left", func() bool { return media.Session(live.Session) == nil })

	live = watch()
	stack.Eventually(t, 20*time.Second, "the computer linked again", func() bool {
		s := media.Session(live.Session)
		return s != nil && s.Computer
	})
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: mac.Id, Decision: "update", RemoteDesktop: &off}})
	stack.Eventually(t, 10*time.Second, "the session closed with the switch", func() bool { return media.Session(live.Session) == nil })
}

// A computer encodes one codec at a time, the best that everyone watching decodes: an app that opens it again with
// another codec gets a new session in it, and so does everyone when an app without HEVC joins.
func TestRemoteDesktopSwitchesItsCodec(t *testing.T) {
	dir := t.TempDir()
	media := stack.StartMedia(t, dir)
	b := stack.StartBroker(t, stack.Options{DataDir: dir, Args: media.BrokerArgs()})
	br, app := b.Owner()
	app.Subscribe("fleet")
	computer := b.Pair(app, stack.MachineOpts{Name: "pc", Role: "computer", RemoteDesktop: true})
	pc := machineNamed(t, app, "pc")
	if got := pc.GetScreen().GetRemote().GetCodecs(); !slices.Contains(got, "h264") || !slices.Contains(got, "hevc") {
		t.Fatalf("the computer offers %v", got)
	}
	kit.StepUp(t, br)
	on := true
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: pc.Id, Decision: "update", RemoteDesktop: &on}})
	app.Wait("fleet", 20*time.Second, "the remote desktop ready", func(ev *pb.StreamEvent) bool {
		return ev.GetComputer().GetMachine().GetId() == pc.Id && ev.GetComputer().GetMachine().GetScreen().GetRemote().GetState() == "ready"
	})

	opens := func(a *stack.App, want string, codecs ...string) string {
		t.Helper()
		live := a.Do(&pb.Request_RemoteWatch{RemoteWatch: &pb.RemoteWatch{Machine: pc.Id, On: true, Codecs: codecs}}).GetScreenLive()
		names := map[string]string{"h264": "H264/90000", "hevc": "H265/90000"}
		if live.GetCodec() != want || !strings.Contains(live.GetOffer(), names[want]) {
			t.Fatalf("opened with %v: codec %s, want %s with its offer", codecs, live.GetCodec(), want)
		}
		stack.Eventually(t, 20*time.Second, "video in "+want, func() bool {
			s := media.Session(live.Session)
			said, _ := os.ReadFile(filepath.Join(computer.FakeDir, "remote-codecs"))
			return s != nil && s.Computer && s.Frames > 0 && strings.HasSuffix(string(said), want+"\n")
		})
		return live.Session
	}
	first := opens(app, "hevc", "hevc", "h264")
	second := opens(app, "h264", "h264")
	if media.Session(first) != nil {
		t.Fatal("the session in the codec before is still open")
	}
	third := opens(app, "hevc", "hevc", "h264")
	other := br.Open()
	fourth := opens(other, "h264")
	if second == fourth || media.Session(third) != nil {
		t.Fatal("an app without HEVC did not start the session again")
	}
	if again := opens(app, "h264", "hevc", "h264"); again != fourth {
		t.Fatalf("the first app opened session %s beside %s", again, fourth)
	}
}
