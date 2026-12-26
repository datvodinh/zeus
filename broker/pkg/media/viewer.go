package media

import (
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/rtcp"
	"github.com/pion/webrtc/v4"
	pmedia "github.com/pion/webrtc/v4/pkg/media"

	"example.com/app/shared/media"
)

// The codecs a session's video is in, as the broker names them; the computer's encoder makes one of them.
const (
	CodecH264 = "h264"
	CodecHEVC = "hevc"
)

// The data channels a viewer's offer opens, by label; each message is one RemoteInput.
const (
	labelMoves = "moves"
	labelInput = "input"
)

var (
	videoH264 = webrtc.RTPCodecCapability{
		MimeType: webrtc.MimeTypeH264, ClockRate: 90000,
		SDPFmtpLine:  "level-asymmetry-allowed=1;packetization-mode=1;profile-level-id=42e01f",
		RTCPFeedback: feedback,
	}
	videoH265 = webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeH265, ClockRate: 90000, RTCPFeedback: feedback}
	opus      = webrtc.RTPCodecCapability{
		MimeType: webrtc.MimeTypeOpus, ClockRate: 48000, Channels: 2, SDPFmtpLine: "minptime=10;useinbandfec=1",
	}
	feedback = []webrtc.RTCPFeedback{{Type: "nack"}, {Type: "nack", Parameter: "pli"}, {Type: "ccm", Parameter: "fir"}}
)

func videoCodec(codec string) (webrtc.RTPCodecCapability, error) {
	switch codec {
	case CodecH264:
		return videoH264, nil
	case CodecHEVC:
		return videoH265, nil
	}
	return webrtc.RTPCodecCapability{}, fmt.Errorf("media: no codec %q", codec)
}

// newAPI makes the WebRTC stack for one video codec: an offer names only the codec the computer encodes.
func newAPI(codec string, se *webrtc.SettingEngine) (*webrtc.API, error) {
	vc, err := videoCodec(codec)
	if err != nil {
		return nil, err
	}
	me := &webrtc.MediaEngine{}
	if err := me.RegisterCodec(webrtc.RTPCodecParameters{RTPCodecCapability: vc, PayloadType: 102}, webrtc.RTPCodecTypeVideo); err != nil {
		return nil, err
	}
	if err := me.RegisterCodec(webrtc.RTPCodecParameters{RTPCodecCapability: opus, PayloadType: 111}, webrtc.RTPCodecTypeAudio); err != nil {
		return nil, err
	}
	ir := &interceptor.Registry{}
	if err := webrtc.RegisterDefaultInterceptors(me, ir); err != nil {
		return nil, err
	}
	return webrtc.NewAPI(webrtc.WithMediaEngine(me), webrtc.WithSettingEngine(*se), webrtc.WithInterceptorRegistry(ir)), nil
}

// viewer is one app's peer connection to a session. Until it is connected it gets nothing, and then nothing until a
// keyframe, so its first picture is whole.
type viewer struct {
	id       string
	turnUser string
	pc       *webrtc.PeerConnection
	video    *webrtc.TrackLocalStaticSample
	audio    *webrtc.TrackLocalStaticSample
	live     atomic.Bool
	waiting  atomic.Bool
}

// ticks turns a frame's 90 kHz duration into time, with a default for a frame that does not say.
func ticks(d uint64, unsaid time.Duration) time.Duration {
	if d == 0 {
		return unsaid
	}
	return time.Duration(d) * time.Second / 90000
}

func (v *viewer) sendVideo(f media.Frame) {
	if !v.live.Load() {
		return
	}
	if v.waiting.Load() {
		if !f.Keyframe() {
			return
		}
		v.waiting.Store(false)
	}
	_ = v.video.WriteSample(pmedia.Sample{Data: f.Payload, Duration: ticks(f.Duration, time.Second/60)})
}

func (v *viewer) sendAudio(f media.Frame) {
	if v.live.Load() {
		_ = v.audio.WriteSample(pmedia.Sample{Data: f.Payload, Duration: ticks(f.Duration, 20*time.Millisecond)})
	}
}

// newViewer builds a viewer's peer connection and its offer, gathered whole so it goes in one round trip.
func newViewer(api *webrtc.API, s *session, id string) (*viewer, string, error) {
	vc, err := videoCodec(s.codec)
	if err != nil {
		return nil, "", err
	}
	pc, err := api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		return nil, "", err
	}
	v := &viewer{id: id, pc: pc}
	if err := v.build(s, vc); err != nil {
		_ = pc.Close()
		return nil, "", err
	}
	offer, err := pc.CreateOffer(nil)
	if err != nil {
		_ = pc.Close()
		return nil, "", err
	}
	gathered := webrtc.GatheringCompletePromise(pc)
	if err := pc.SetLocalDescription(offer); err != nil {
		_ = pc.Close()
		return nil, "", err
	}
	<-gathered
	return v, pc.LocalDescription().SDP, nil
}

func (v *viewer) build(s *session, vc webrtc.RTPCodecCapability) error {
	var err error
	if v.video, err = webrtc.NewTrackLocalStaticSample(vc, "video", "remote-desktop"); err != nil {
		return err
	}
	if v.audio, err = webrtc.NewTrackLocalStaticSample(opus, "audio", "remote-desktop"); err != nil {
		return err
	}
	for _, track := range []*webrtc.TrackLocalStaticSample{v.video, v.audio} {
		sender, err := v.pc.AddTrack(track)
		if err != nil {
			return err
		}
		go readRTCP(sender, s.wantKeyframe)
	}
	unordered, none := false, uint16(0)
	moves, err := v.pc.CreateDataChannel(labelMoves, &webrtc.DataChannelInit{Ordered: &unordered, MaxRetransmits: &none})
	if err != nil {
		return err
	}
	input, err := v.pc.CreateDataChannel(labelInput, nil)
	if err != nil {
		return err
	}
	moves.OnMessage(func(m webrtc.DataChannelMessage) { s.input(v.id, channelMoves, m.Data) })
	input.OnMessage(func(m webrtc.DataChannelMessage) { s.input(v.id, channelInput, m.Data) })
	v.pc.OnConnectionStateChange(func(st webrtc.PeerConnectionState) {
		switch st {
		case webrtc.PeerConnectionStateConnected:
			v.waiting.Store(true)
			v.live.Store(true)
			s.wantKeyframe()
		case webrtc.PeerConnectionStateFailed, webrtc.PeerConnectionStateClosed:
			v.live.Store(false)
		case webrtc.PeerConnectionStateUnknown, webrtc.PeerConnectionStateNew,
			webrtc.PeerConnectionStateConnecting, webrtc.PeerConnectionStateDisconnected:
		}
	})
	return nil
}

// readRTCP asks for a keyframe whenever the viewer reports a lost picture; the session holds the asks to one a second.
func readRTCP(sender *webrtc.RTPSender, want func()) {
	for {
		pkts, _, err := sender.ReadRTCP()
		if err != nil {
			return
		}
		for _, p := range pkts {
			switch p.(type) {
			case *rtcp.PictureLossIndication, *rtcp.FullIntraRequest:
				want()
			}
		}
	}
}

// errAnswered is a second answer for one offer.
var errAnswered = errors.New("media: the viewer has answered already")

func (v *viewer) answer(sdp string) error {
	if v.pc.RemoteDescription() != nil {
		return errAnswered
	}
	return v.pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: sdp})
}

func (v *viewer) close() {
	v.live.Store(false)
	_ = v.pc.Close()
}
