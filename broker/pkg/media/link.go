package media

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/quic-go/quic-go"

	"example.com/app/shared/common"
	"example.com/app/shared/media"
)

// The reasons the media process closes a computer's link, as QUIC application error codes.
const (
	codeClosed   quic.ApplicationErrorCode = 0
	codeRefused  quic.ApplicationErrorCode = 1
	codeReplaced quic.ApplicationErrorCode = 2
	codeBehind   quic.ApplicationErrorCode = 3
)

const (
	// helloWait is how long a computer has to name its session once connected.
	helloWait = 10 * time.Second
	keepAlive = 5 * time.Second
	idleAfter = 20 * time.Second
)

func quicConfig() *quic.Config {
	return &quic.Config{KeepAlivePeriod: keepAlive, MaxIdleTimeout: idleAfter, MaxIncomingStreams: 4, MaxIncomingUniStreams: 4}
}

// serveComputers takes computers' links until ctx ends.
func (m *Server) serveComputers(ctx context.Context, ln *quic.Listener) {
	for {
		conn, err := ln.Accept(ctx)
		if err != nil {
			return
		}
		go m.computer(ctx, conn)
	}
}

// computer serves one computer's link: its control stream names the session, which must be one the broker opened
// for this machine in this workspace; then its video and sound streams feed the session.
func (m *Server) computer(ctx context.Context, conn *quic.Conn) {
	tlsState := conn.ConnectionState().TLS
	if len(tlsState.PeerCertificates) == 0 {
		_ = conn.CloseWithError(codeRefused, "no machine certificate")
		return
	}
	machine := tlsState.PeerCertificates[0].Subject.CommonName
	pin := common.FingerprintOf(tlsState.ServerName)
	hctx, cancel := context.WithTimeout(ctx, helloWait)
	ctl, err := conn.AcceptStream(hctx)
	cancel()
	if err != nil {
		_ = conn.CloseWithError(codeRefused, "no control stream")
		return
	}
	_ = ctl.SetReadDeadline(time.Now().Add(helloWait))
	h, err := media.ReadHello(ctl)
	_ = ctl.SetReadDeadline(time.Time{})
	s := m.session(h.Session)
	if err != nil || h.Stream != media.StreamControl || s == nil || s.machine != machine || s.workspace != pin {
		m.log.Warn("media: refused a computer's link", "machine", machine, "session", h.Session, "err", err)
		_ = conn.CloseWithError(codeRefused, "not this computer's session")
		return
	}
	c := &computer{conn: conn, box: newOutbox()}
	if !s.attach(c) {
		_ = conn.CloseWithError(codeRefused, "session closed")
		return
	}
	s.log.Info("media: the computer is linked", "machine", machine)
	go c.write(ctl)
	go drain(ctl)
	for {
		up, err := conn.AcceptUniStream(ctx)
		if err != nil {
			break
		}
		go s.up(up)
	}
	s.detach(c)
	c.box.close()
}

// write sends the session's asks and the driver's input down the control stream, in order.
func (c *computer) write(w io.Writer) {
	for {
		select {
		case <-c.conn.Context().Done():
			return
		case <-c.box.ready:
		}
		for _, r := range c.box.take() {
			if err := media.Write(w, r); err != nil {
				_ = c.conn.CloseWithError(codeClosed, "")
				return
			}
		}
	}
}

// drain reads what the computer sends on the control stream after its hello: nothing yet, kept for later records.
func drain(r io.Reader) { _, _ = io.Copy(io.Discard, r) }

// up feeds a video or sound stream of the session's computer into the session.
func (s *session) up(r *quic.ReceiveStream) {
	_ = r.SetReadDeadline(time.Now().Add(helloWait))
	h, err := media.ReadHello(r)
	_ = r.SetReadDeadline(time.Time{})
	if err != nil || h.Session != s.id || (h.Stream != media.StreamVideo && h.Stream != media.StreamAudio) {
		r.CancelRead(quic.StreamErrorCode(codeRefused))
		return
	}
	rd := media.NewReader(r)
	for {
		rec, err := rd.Next()
		if err != nil {
			if !errors.Is(err, io.EOF) {
				r.CancelRead(quic.StreamErrorCode(codeRefused))
			}
			return
		}
		switch {
		case rec.Kind == media.KindVideo && h.Stream == media.StreamVideo:
			s.video(rec.Frame)
		case rec.Kind == media.KindAudio && h.Stream == media.StreamAudio:
			s.audio(rec.Frame)
		}
	}
}
