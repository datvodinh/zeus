package media

import (
	"bytes"
	"sync"
	"testing"

	"github.com/pion/webrtc/v4"

	"example.com/app/shared/media"
)

// testViewer is an app's end of a watch: a pion peer that answers the media process's offer.
type testViewer struct {
	pc    *webrtc.PeerConnection
	video chan []byte
	audio chan []byte

	mu       sync.Mutex
	channels map[string]*webrtc.DataChannel
	open     chan string
}

type viewerOpts struct {
	turnUser, turnPassword string
	relayOnly              bool
}

func joinViewer(t *testing.T, r *rig, id string, o viewerOpts) *testViewer {
	t.Helper()
	const session = "s1"
	if o.turnUser == "" {
		o.turnUser, o.turnPassword = "u-"+session+"-"+id, "p-"+id
	}
	offer, err := r.m.Offer(session, id, o.turnUser, o.turnPassword)
	if err != nil {
		t.Fatal(err)
	}
	me := &webrtc.MediaEngine{}
	if err := me.RegisterDefaultCodecs(); err != nil {
		t.Fatal(err)
	}
	se := webrtc.SettingEngine{}
	se.SetIncludeLoopbackCandidate(true)
	se.SetNetworkTypes([]webrtc.NetworkType{webrtc.NetworkTypeUDP4})
	cfg := webrtc.Configuration{}
	if o.relayOnly {
		cfg.ICEServers = []webrtc.ICEServer{{URLs: []string{"turn:" + r.turn}, Username: o.turnUser, Credential: o.turnPassword}}
		cfg.ICETransportPolicy = webrtc.ICETransportPolicyRelay
	}
	pc, err := webrtc.NewAPI(webrtc.WithMediaEngine(me), webrtc.WithSettingEngine(se)).NewPeerConnection(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pc.Close() })
	v := &testViewer{
		pc: pc, video: make(chan []byte, 4096), audio: make(chan []byte, 4096),
		channels: map[string]*webrtc.DataChannel{}, open: make(chan string, 4),
	}
	pc.OnTrack(func(tr *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		out := v.video
		if tr.Kind() == webrtc.RTPCodecTypeAudio {
			out = v.audio
		}
		for {
			pkt, _, err := tr.ReadRTP()
			if err != nil {
				return
			}
			select {
			case out <- append([]byte(nil), pkt.Payload...):
			default:
			}
		}
	})
	pc.OnDataChannel(func(dc *webrtc.DataChannel) {
		v.mu.Lock()
		v.channels[dc.Label()] = dc
		v.mu.Unlock()
		dc.OnOpen(func() { v.open <- dc.Label() })
	})
	if err := pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: offer}); err != nil {
		t.Fatal(err)
	}
	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		t.Fatal(err)
	}
	gathered := webrtc.GatheringCompletePromise(pc)
	if err := pc.SetLocalDescription(answer); err != nil {
		t.Fatal(err)
	}
	<-gathered
	if err := r.m.Answer(session, id, pc.LocalDescription().SDP); err != nil {
		t.Fatal(err)
	}
	return v
}

// channel waits for both data channels to open and returns the one labelled.
func (v *testViewer) channel(t *testing.T, label string) *webrtc.DataChannel {
	t.Helper()
	waitFor(t, "the data channels", func() bool {
		v.mu.Lock()
		defer v.mu.Unlock()
		for _, dc := range v.channels {
			if dc.ReadyState() != webrtc.DataChannelStateOpen {
				return false
			}
		}
		return len(v.channels) == 2
	})
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.channels[label]
}

func (v *testViewer) send(t *testing.T, label string, in media.Input) {
	t.Helper()
	var b bytes.Buffer
	if err := media.Write(&b, media.Record{Kind: media.KindInput, Input: in}); err != nil {
		t.Fatal(err)
	}
	if err := v.channel(t, label).Send(b.Bytes()); err != nil {
		t.Fatal(err)
	}
}

// firstVideo is the first video packet's payload: an H.264 NAL unit, whose type says whether it starts a keyframe.
func (v *testViewer) firstVideo(t *testing.T) []byte {
	t.Helper()
	var p []byte
	waitFor(t, "video", func() bool {
		select {
		case p = <-v.video:
			return true
		default:
			return false
		}
	})
	return p
}

func nalType(p []byte) byte { return p[0] & 0x1f }
