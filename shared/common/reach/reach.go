// Package reach is how a computer reaches the broker's daemon listener when only the broker's public address is
// open (a tunnel or a proxy that ends TLS in front of it, docs/product/run-a-broker.md). The computer opens a WebSocket on
// the public address and runs the same TLS 1.3 connection inside it that it would run on the daemon port: its
// certificate is still checked by the broker and the broker's by the computer, and whatever carries the WebSocket
// sees only that inner connection's ciphertext.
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
