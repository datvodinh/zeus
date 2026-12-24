// Package proxy stands between a computer and the broker, so a test can lose the line and keep both ends running.
package proxy

import (
	"fmt"
	"io"
	"net"
	"sync"
	"testing"
)

// Proxy passes the connections to one port on to another, until it is told to lose them.
type Proxy struct {
	mu    sync.Mutex
	lines map[*line]bool
}

// line is one connection through the proxy; held says it carries nothing any more, and neither end is told, and mute
// the same of what comes back.
type line struct {
	down, up   net.Conn
	held, mute chan struct{}
}

// Start passes what connects to port on to target, both on this computer.
func Start(t testing.TB, port, target int) *Proxy {
	t.Helper()
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Fatal(err)
	}
	p := &Proxy{lines: map[*line]bool{}}
	t.Cleanup(func() { _ = l.Close(); p.Cut() })
	go func() {
		for {
			down, err := l.Accept()
			if err != nil {
				return
			}
			up, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", target))
			if err != nil {
				// The broker is down: the computer is told at once, as a closed port tells it.
				_ = down.Close()
				continue
			}
			ln := &line{down: down, up: up, held: make(chan struct{}), mute: make(chan struct{})}
			p.mu.Lock()
			p.lines[ln] = true
			p.mu.Unlock()
			go p.carry(ln, down, up, ln.held)
			go p.carry(ln, up, down, ln.mute)
		}
	}()
	return p
}

func (p *Proxy) carry(ln *line, from, to net.Conn, until chan struct{}) {
	buf := make([]byte, 32<<10)
	for {
		n, err := from.Read(buf)
		select {
		case <-until:
			_, _ = io.Copy(io.Discard, from)
			return
		default:
		}
		if n > 0 {
			if _, werr := to.Write(buf[:n]); werr != nil {
				err = werr
			}
		}
		if err != nil {
			_ = from.Close()
			_ = to.Close()
			p.mu.Lock()
			delete(p.lines, ln)
			p.mu.Unlock()
			return
		}
	}
}

// Cut ends every connection there is, as a restarted router does. New ones work at once.
func (p *Proxy) Cut() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for ln := range p.lines {
		_ = ln.down.Close()
		_ = ln.up.Close()
	}
	clear(p.lines)
}

// Lose stops carrying what is on every connection there is and tells neither end, as leaving a Wi-Fi does. New
// connections work at once.
func (p *Proxy) Lose() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for ln := range p.lines {
		stop(ln.held)
		stop(ln.mute)
		delete(p.lines, ln)
	}
}

// Mute loses what comes back on every connection there is: what the computer says arrives, and it hears no answer.
func (p *Proxy) Mute() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for ln := range p.lines {
		stop(ln.mute)
	}
}

func stop(c chan struct{}) {
	select {
	case <-c:
	default:
		close(c)
	}
}
