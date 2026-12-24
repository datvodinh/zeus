// Package link is this computer's connection to the broker. The daemon embeds one Link and hands the same pointer
// to every part that talks to the broker, so none of them needs an interface back to the daemon.
package link

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"net/http"
	"slices"
	"sync"
	"time"

	"example.com/app/shared/common/reach"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// Link holds the current broker connection, the daemon's lifetime and how to reach the broker over HTTP.
type Link struct {
	url string
	tls func() (*tls.Config, error)

	mu     sync.Mutex
	conn   *wire.Conn
	connCh chan struct{} // closed and replaced on each new connection
	life   context.Context
	// web is what requests beside the socket go through, with the certificate it shows.
	web   *http.Transport
	shows *tls.Config
}

// New makes a link to the broker at url; tlsConfig presents the machine certificate.
func New(url string, tlsConfig func() (*tls.Config, error)) *Link {
	return &Link{url: url, tls: tlsConfig, connCh: make(chan struct{})}
}

// Connected makes conn the one calls go out on, and wakes the calls waiting for one. What was open beside the last one
// may lead nowhere as well.
func (l *Link) Connected(conn *wire.Conn) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.conn = conn
	close(l.connCh)
	l.connCh = make(chan struct{})
	l.forget()
}

func (l *Link) forget() {
	if l.web != nil {
		l.web.CloseIdleConnections()
		l.web = nil
	}
}

// Dropped forgets conn if it is still the current one.
func (l *Link) Dropped(conn *wire.Conn) {
	l.mu.Lock()
	if l.conn == conn {
		l.conn = nil
	}
	l.mu.Unlock()
}

// Up says whether there is a connection to the broker now.
func (l *Link) Up() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.conn != nil
}

// ErrMaybeDone answers an agent's tool call whose connection ended before the answer. Sent again it could start a
// second thread or ask the person twice, so the agent is told instead.
var ErrMaybeDone = errors.New("the connection to the broker ended before it answered, so this may be done already: look before you do it again")

// Call sends a request on the current connection, waiting for one if the broker is away. A request whose connection
// ends before the answer goes out again on the next one, except a tool call nobody would know again (ErrMaybeDone).
func (l *Link) Call(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	for {
		l.mu.Lock()
		c, ch := l.conn, l.connCh
		l.mu.Unlock()
		if c != nil {
			// Every connection numbers its own requests: the number this one had before may be another call's now.
			req.Id = ""
			res, err := c.Call(ctx, req)
			var we *wire.Error
			if err == nil || errors.As(err, &we) || ctx.Err() != nil {
				return res, err
			}
			if onceOnly(req) && errors.Is(err, wire.ErrUnanswered) {
				return nil, ErrMaybeDone
			}
			// Connection dropped mid-call: wait for the next one and retry.
		}
		select {
		case <-ch:
		case <-time.After(5 * time.Second):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// onceOnly says whether a request could be carried out twice when it is sent twice: a tool call of an agent or of a
// coordinator without what its project side knows it by.
func onceOnly(req *pb.Request) bool {
	return req.GetAgentTool() != nil && req.GetAgentTool().GetCall() == "" || req.GetCoordTool() != nil && req.GetCoordTool().GetCall() == 0
}

// HTTPClient talks to the broker's daemon port with this machine's certificate; the string is the base URL. All of them
// share their connections, as long as the certificate is the same.
func (l *Link) HTTPClient() (*http.Client, string, error) {
	tc, err := l.tls()
	if err != nil {
		return nil, "", err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if !same(tc, l.shows) {
		l.forget()
	}
	if l.web == nil {
		l.web, l.shows = reach.Web(l.url, tc), tc
	}
	return &http.Client{Transport: l.web, Timeout: 10 * time.Minute}, reach.Base(l.url), nil
}

// same says that two show the same certificate to the same broker.
func same(a, b *tls.Config) bool {
	if a == nil || b == nil || len(a.Certificates) == 0 || len(b.Certificates) == 0 {
		return a == nil && b == nil
	}
	return a.ServerName == b.ServerName && slices.EqualFunc(a.Certificates[0].Certificate, b.Certificates[0].Certificate, bytes.Equal)
}

// SetLife gives the context that ends when the daemon stops.
func (l *Link) SetLife(ctx context.Context) {
	l.mu.Lock()
	l.life = ctx
	l.mu.Unlock()
}

// Life is that context, or the background one before the daemon runs.
func (l *Link) Life() context.Context {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.life == nil {
		return context.Background()
	}
	return l.life
}
