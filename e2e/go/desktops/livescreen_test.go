package desktops

import (
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	lksdk "github.com/livekit/server-sdk-go/v2"
	"github.com/pion/rtp/codecs"
	"github.com/pion/webrtc/v4"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const workerLongScreen = `{"rules":[
 {"match":["start: screen"],"steps":[
   {"mcp":"computer_screenshot","args":{}},
   {"mcp":"computer_type","args":{"text":"hello over WebRTC"}},
   {"sleep_ms":40000},
   {"text":"Done."}]}
]}`

type view struct {
	mime, from, source string
	width, height      int
	frames             int
	unpublished        bool
}

// viewer is a LiveKit subscriber that watches one screen track and reads its VP8 keyframe size.
type viewer struct {
	mu sync.Mutex
	view
}

func (v *viewer) snapshot() view {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.view
}

func (v *viewer) read(track *webrtc.TrackRemote) {
	var vp8 codecs.VP8Packet
	var frame []byte
	for {
		pkt, _, err := track.ReadRTP()
		if err != nil {
			return
		}
		payload, err := vp8.Unmarshal(pkt.Payload)
		if err != nil {
			continue
		}
		if vp8.S == 1 && vp8.PID == 0 {
			frame = frame[:0]
		}
		frame = append(frame, payload...)
		if !pkt.Marker {
			continue
		}
		v.mu.Lock()
		v.frames++
		// A VP8 keyframe: bit 0 of the frame tag clear, start code 9d 01 2a, then 14-bit width and height.
		if len(frame) >= 10 && frame[0]&1 == 0 && frame[3] == 0x9d && frame[4] == 0x01 && frame[5] == 0x2a {
			v.width = int(frame[6]) | int(frame[7]&0x3f)<<8
			v.height = int(frame[8]) | int(frame[9]&0x3f)<<8
		}
		v.mu.Unlock()
	}
}

func watchLive(t *testing.T, live *pb.ScreenLive) (*viewer, *lksdk.Room) {
	t.Helper()
	v := &viewer{}
	cb := lksdk.NewRoomCallback()
	cb.OnTrackSubscribed = func(track *webrtc.TrackRemote, pub *lksdk.RemoteTrackPublication, rp *lksdk.RemoteParticipant) {
		v.mu.Lock()
		v.mime, v.from, v.source = track.Codec().MimeType, rp.Identity(), pub.Source().String()
		v.mu.Unlock()
		go v.read(track)
	}
	gone := func() {
		v.mu.Lock()
		v.unpublished = true
		v.mu.Unlock()
	}
	cb.OnTrackUnpublished = func(*lksdk.RemoteTrackPublication, *lksdk.RemoteParticipant) { gone() }
	cb.OnTrackUnsubscribed = func(*webrtc.TrackRemote, *lksdk.RemoteTrackPublication, *lksdk.RemoteParticipant) { gone() }
	cb.OnParticipantDisconnected = func(*lksdk.RemoteParticipant) { gone() }
	room, err := lksdk.ConnectToRoomWithToken(live.Url, live.Token, cb, lksdk.WithAutoSubscribe(true))
	if err != nil {
		t.Fatalf("join %s: %v", live.Room, err)
	}
	t.Cleanup(room.Disconnect)
	return v, room
}

// With LiveKit set up, the live screen is a WebRTC video track: the broker hands the app a subscribe-only room token
// and the computer a publish-only one, the computer publishes its screen as VP8, no JPEG frames cross the socket
// unless the app asks for them, and taking over still goes through the broker socket.
func TestLiveScreenOverLiveKit(t *testing.T) {
	lk := stack.StartLiveKit(t)
	b := stack.StartBroker(t, stack.Options{Env: lk.Env()})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Desk")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "desk", Role: "computer", Scenario: workerLongScreen})

	th := kit.StartThread(t, app, pr.Id, "start: screen")
	app.Wait("thread:"+th.Id, 60*time.Second, "first computer step", func(ev *pb.StreamEvent) bool { return ev.GetCuStep() != nil })
	run := kit.RunsOf(t, app, th.Id)[0]

	live := app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Run: run.Id, On: true}}).GetScreenLive()
	if live == nil || live.Url != lk.URL || live.Room != "screen-"+run.Id || live.Token == "" {
		t.Fatalf("screen live %+v", live)
	}
	v, room := watchLive(t, live)
	if p := room.LocalParticipant.Permissions(); p == nil || p.CanPublish || !p.CanSubscribe {
		t.Fatalf("viewer permissions %+v", p)
	}
	stack.Eventually(t, 30*time.Second, "screen video", func() bool {
		s := v.snapshot()
		return s.frames >= 10 && s.width > 0
	})
	s := v.snapshot()
	if !strings.EqualFold(s.mime, webrtc.MimeTypeVP8) || s.width != 1280 || s.height != 800 || !strings.HasPrefix(s.from, "computer-") || s.source != "SCREEN_SHARE" {
		t.Fatalf("track %+v", s)
	}
	if n := len(app.Frames()); n != 0 {
		t.Fatalf("%d JPEG frames over the socket while LiveKit carries the screen", n)
	}

	// Input never goes through LiveKit: you take over and type over the broker socket, and the video keeps flowing.
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Run: run.Id, TakeOver: true}})
	app.Do(&pb.Request_ScreenInput{ScreenInput: &pb.ScreenInput{Run: run.Id, Action: "type", Text: " and you"}})
	before := v.snapshot().frames
	stack.Eventually(t, 10*time.Second, "video after input", func() bool { return v.snapshot().frames > before+5 })
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Run: run.Id, TakeOver: false}})

	// An app that cannot reach LiveKit asks for frames over the socket instead.
	if res := app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Run: run.Id, On: true, Frames: true}}); res.GetScreenLive() != nil {
		t.Fatal("a room token for an app that asked for frames")
	}
	stack.Eventually(t, 20*time.Second, "frames fallback", func() bool { return len(app.Frames()) >= 3 })
	if f := app.Frames()[0]; f.Width != 1280 || f.Run != run.Id {
		t.Fatalf("frame %+v", f)
	}

	// Nobody watching: the computer stops publishing.
	app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Run: run.Id, On: false}})
	stack.Eventually(t, 15*time.Second, "track unpublished", func() bool { return v.snapshot().unpublished })

}

// When the computer cannot reach LiveKit, it falls back to JPEG frames over the socket on its own.
func TestLiveScreenFallsBackWhenLiveKitIsDown(t *testing.T) {
	down := stack.FreePort(t)
	b := stack.StartBroker(t, stack.Options{Env: []string{
		"BROKER_LIVEKIT_URL=ws://127.0.0.1:" + strconv.Itoa(down), "BROKER_LIVEKIT_API_KEY=k", "BROKER_LIVEKIT_API_SECRET=e2e-livekit-secret-0123456789abcdef0123456789",
	}})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Desk")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "desk", Role: "computer", Scenario: workerLongScreen})
	th := kit.StartThread(t, app, pr.Id, "start: screen")
	app.Wait("thread:"+th.Id, 60*time.Second, "first computer step", func(ev *pb.StreamEvent) bool { return ev.GetCuStep() != nil })
	run := kit.RunsOf(t, app, th.Id)[0]
	if app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Run: run.Id, On: true}}).GetScreenLive() == nil {
		t.Fatal("no room token")
	}
	stack.Eventually(t, 40*time.Second, "frames without LiveKit", func() bool { return len(app.Frames()) >= 3 })
}
