// Package media is the media process: computers' QUIC links in, each watched computer's video and sound out to its
// viewers over WebRTC, an embedded TURN server, and the internal API the broker drives. It keeps nothing that
// outlives a watch and imports nothing of the broker's.
package media

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync"

	"github.com/pion/webrtc/v4"
	"github.com/quic-go/quic-go"

	"example.com/app/shared/media"
)

// Config is what the media process needs besides its sockets.
type Config struct {
	// DataDir is the broker's data folder, read for each workspace's CA and the media process's certificate.
	DataDir string
	// PublicIP is the address apps reach: it is in every offer's candidates and is the TURN relay's address.
	PublicIP net.IP
	Log      *slog.Logger
}

// Listeners are the three UDP sockets: computers' QUIC, viewers' WebRTC, TURN.
type Listeners struct {
	Computers net.PacketConn
	WebRTC    net.PacketConn
	TURN      net.PacketConn
}

// Server is the media process.
type Server struct {
	log   *slog.Logger
	ws    *workspaces
	apis  map[string]*webrtc.API
	relay *relay
	quic  *quic.Listener

	publicIP net.IP
	ports    struct{ computers, webrtc, turn int }

	mu       sync.Mutex
	sessions map[string]*session
}

// New readies the media process on its sockets; Serve takes computers' links.
func New(cfg Config, ln Listeners) (*Server, error) {
	if cfg.PublicIP == nil {
		return nil, errors.New("media: a public IP is needed for candidates and the relay")
	}
	log := cfg.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	m := &Server{
		log: log, ws: &workspaces{dir: cfg.DataDir, log: log}, apis: map[string]*webrtc.API{},
		sessions: map[string]*session{}, publicIP: cfg.PublicIP,
	}
	m.ports.computers, m.ports.webrtc, m.ports.turn = port(ln.Computers), port(ln.WebRTC), port(ln.TURN)
	se := webrtc.SettingEngine{}
	se.SetICEUDPMux(webrtc.NewICEUDPMux(nil, ln.WebRTC))
	se.SetNetworkTypes([]webrtc.NetworkType{webrtc.NetworkTypeUDP4})
	se.SetIncludeLoopbackCandidate(true)
	if err := se.SetICEAddressRewriteRules(webrtc.ICEAddressRewriteRule{
		External: []string{cfg.PublicIP.String()}, AsCandidateType: webrtc.ICECandidateTypeHost,
	}); err != nil {
		return nil, err
	}
	for _, codec := range []string{CodecH264, CodecHEVC} {
		api, err := newAPI(codec, &se)
		if err != nil {
			return nil, err
		}
		m.apis[codec] = api
	}
	r, err := newRelay(ln.TURN, cfg.PublicIP)
	if err != nil {
		return nil, fmt.Errorf("media: TURN: %w", err)
	}
	m.relay = r
	tr := &quic.Transport{Conn: ln.Computers}
	tc := &tls.Config{MinVersion: tls.VersionTLS13, NextProtos: []string{media.ALPN}, GetConfigForClient: m.ws.config}
	if m.quic, err = tr.Listen(tc, quicConfig()); err != nil {
		_ = r.close()
		return nil, err
	}
	return m, nil
}

// Serve takes computers' links until ctx ends, then closes every session.
func (m *Server) Serve(ctx context.Context) error {
	go m.serveComputers(ctx, m.quic)
	<-ctx.Done()
	_ = m.quic.Close()
	m.mu.Lock()
	ss := m.sessions
	m.sessions = map[string]*session{}
	m.mu.Unlock()
	for _, s := range ss {
		s.close()
	}
	return m.relay.close()
}

// port is a socket's own port: each is published on the same port, so it is the public one too.
func port(c net.PacketConn) int {
	if a, ok := c.LocalAddr().(*net.UDPAddr); ok {
		return a.Port
	}
	return 0
}

func (m *Server) session(id string) *session {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sessions[id]
}
