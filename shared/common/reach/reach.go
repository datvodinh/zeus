// Package reach runs a computer's TLS 1.3 connection to the daemon listener inside a WebSocket on the broker's public
// address, for a broker reachable only there (docs/product/infrastructure/run-a-broker.md). Both certificates are
// still checked, and whatever carries the WebSocket sees only the inner connection's ciphertext.
package reach

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/coder/websocket"
)

const (
	// Prefix marks a daemon URL that goes through the public address: "via+https://agents.example.com".
	Prefix = "via+"
	// Path is where the app listener takes these connections.
	Path = "/v1/via"
	// idle closes a kept connection before a proxy in front of the broker drops it unseen.
	idle = time.Minute
	// quiet is how long nothing comes on a connection of Web before the broker is asked whether it is there, and how long
	// it has to answer then.
	quiet = 10 * time.Second
)

// Split takes a daemon URL apart: the URL with no prefix, and whether it goes through the public address.
func Split(daemonURL string) (string, bool) {
	u, via := strings.CutPrefix(strings.TrimRight(daemonURL, "/"), Prefix)
	return u, via
}

// Base is the https (or http) form of a daemon URL, with no prefix and no trailing slash. Through the public address
// it is always https: the connection inside is TLS whatever carries it.
func Base(daemonURL string) string {
	u, via := Split(daemonURL)
	if r, ok := strings.CutPrefix(u, "wss://"); ok {
		u = "https://" + r
	}
	if r, ok := strings.CutPrefix(u, "ws://"); ok {
		u = "http://" + r
	}
	if r, ok := strings.CutPrefix(u, "http://"); ok && via {
		u = "https://" + r
	}
	return u
}

// SocketURL is the wss (or ws) form of a daemon URL.
func SocketURL(daemonURL string) string {
	b := Base(daemonURL)
	if r, ok := strings.CutPrefix(b, "https://"); ok {
		return "wss://" + r
	}
	if r, ok := strings.CutPrefix(b, "http://"); ok {
		return "ws://" + r
	}
	return b
}

// Transport is the transport a computer talks to the daemon listener with. With a plain daemon URL it connects
// straight to it. With a "via+" one every connection is a WebSocket to the public address, and the TLS connection
// with tc runs inside it.
func Transport(daemonURL string, tc *tls.Config) *http.Transport {
	t := &http.Transport{TLSClientConfig: tc, IdleConnTimeout: idle}
	if base, via := Split(daemonURL); via {
		outer := base + Path
		if r, ok := strings.CutPrefix(base, "https://"); ok {
			outer = "wss://" + r + Path
		} else if r, ok := strings.CutPrefix(base, "http://"); ok {
			outer = "ws://" + r + Path
		}
		t.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dial(ctx, outer)
		}
	}
	return t
}

// Web is the transport for requests beside a computer's socket. They share one connection (HTTP/2): to a broker that is
// far away a new one takes longer than most requests. When the connection leads nowhere any more, as after a computer
// was moved to another network, every request on it ends soon.
func Web(daemonURL string, tc *tls.Config) *http.Transport {
	t := Transport(daemonURL, tc)
	t.ForceAttemptHTTP2 = true
	t.HTTP2 = &http.HTTP2Config{SendPingTimeout: quiet, PingTimeout: quiet}
	return t
}

func dial(ctx context.Context, outer string) (net.Conn, error) {
	// The connection outlives the dial, so ctx only ends the handshake.
	life, end := context.WithCancel(context.Background())
	stop := context.AfterFunc(ctx, end)
	ws, _, err := websocket.Dial(life, outer, nil) //nolint:bodyclose // the websocket owns the response body
	if !stop() || err != nil {
		end()
		if err == nil {
			_ = ws.CloseNow()
			err = context.Cause(ctx)
		}
		return nil, err
	}
	return newStream(ws, end), nil
}
