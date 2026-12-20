package media

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/pion/turn/v5"
	"github.com/pion/webrtc/v4"
	"github.com/quic-go/quic-go"

	"example.com/app/shared/media"
)

// probeWait bounds each part of a probe.
const probeWait = 10 * time.Second

// Probe is what reaching each of the media process's ports at its public address gave: "" when it answered.
type Probe struct {
	Computers string `json:"computers"`
	TURN      string `json:"turn"`
	WebRTC    string `json:"webrtc"`
}

// OK says whether every port answered.
func (p Probe) OK() bool { return p.Computers == "" && p.TURN == "" && p.WebRTC == "" }

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// Probe reaches the media process at its public address as a computer and an app would: a QUIC handshake on the
// computers' port, an allocation on TURN, then a relayed peer connection to the WebRTC port.
func (m *Server) Probe(ctx context.Context) Probe {
	p := Probe{Computers: errText(probeComputers(ctx, m.public(m.ports.computers)))}
	user, pass := randomHex(), randomHex()
	id := "probe-" + randomHex()
	if err := m.Open(id, "probe", "probe", CodecH264); err != nil {
		p.TURN, p.WebRTC = err.Error(), err.Error()
		return p
	}
	defer m.Close(id)
	offer, err := m.Offer(id, "probe", user, pass)
	if err != nil {
		p.TURN, p.WebRTC = err.Error(), err.Error()
		return p
	}
	turnAddr := m.public(m.ports.turn)
	if err := probeTURN(turnAddr, user, pass); err != nil {
		p.TURN, p.WebRTC = err.Error(), "not tried: TURN did not answer"
		return p
	}
	p.WebRTC = errText(m.probePeer(ctx, id, offer, turnAddr, user, pass))
	return p
}

func (m *Server) public(port int) string {
	return net.JoinHostPort(m.PublicIP().String(), strconv.Itoa(port))
}

func randomHex() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// probeComputers counts a refused handshake as reached: the probe has no machine certificate, only the address.
func probeComputers(ctx context.Context, addr string) error {
	ctx, cancel := context.WithTimeout(ctx, probeWait)
	defer cancel()
	tc := &tls.Config{
		MinVersion: tls.VersionTLS13, ServerName: "probe.ca.invalid", NextProtos: []string{media.ALPN},
		InsecureSkipVerify: true, //nolint:gosec // G402: nothing is sent; an answer of any kind is all the probe asks
	}
	conn, err := quic.DialAddr(ctx, addr, tc, &quic.Config{HandshakeIdleTimeout: probeWait})
	if err == nil {
		_ = conn.CloseWithError(0, "")
		return nil
	}
	if _, ok := errors.AsType[*quic.TransportError](err); ok {
		return nil
	}
	return fmt.Errorf("no answer on %s (UDP): %w", addr, err)
}

func probeTURN(addr, user, pass string) error {
	conn, err := net.ListenPacket("udp4", "0.0.0.0:0")
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	c, err := turn.NewClient(&turn.ClientConfig{TURNServerAddr: addr, Username: user, Password: pass, Realm: realm, Conn: conn, RTO: time.Second})
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Listen(); err != nil {
		return err
	}
	relayed, err := c.Allocate()
	if err != nil {
		return fmt.Errorf("no allocation on %s (UDP): %w", addr, err)
	}
	return relayed.Close()
}

// probePeer connects a relay-only peer to the probe viewer's offer, as an app behind a strict NAT would.
func (m *Server) probePeer(ctx context.Context, id, offer, turnAddr, user, pass string) error {
	me := &webrtc.MediaEngine{}
	if err := me.RegisterDefaultCodecs(); err != nil {
		return err
	}
	pc, err := webrtc.NewAPI(webrtc.WithMediaEngine(me)).NewPeerConnection(webrtc.Configuration{
		ICEServers:         []webrtc.ICEServer{{URLs: []string{"turn:" + turnAddr}, Username: user, Credential: pass}},
		ICETransportPolicy: webrtc.ICETransportPolicyRelay,
	})
	if err != nil {
		return err
	}
	defer func() { _ = pc.Close() }()
	connected := make(chan struct{})
	pc.OnConnectionStateChange(func(st webrtc.PeerConnectionState) {
		if st == webrtc.PeerConnectionStateConnected {
			close(connected)
		}
	})
	if err := pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: offer}); err != nil {
		return err
	}
	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		return err
	}
	gathered := webrtc.GatheringCompletePromise(pc)
	if err := pc.SetLocalDescription(answer); err != nil {
		return err
	}
	<-gathered
	if err := m.Answer(id, "probe", pc.LocalDescription().SDP); err != nil {
		return err
	}
	select {
	case <-connected:
		return nil
	case <-time.After(probeWait):
		return fmt.Errorf("no peer connection through TURN to %s (UDP): the media process cannot reach its own public address", m.public(m.ports.webrtc))
	case <-ctx.Done():
		return ctx.Err()
	}
}
