// Package proxy stands between a computer and the broker, so a test can lose the line and keep both ends running.
package proxy

import (
	"fmt"
	"net"
	"sync"
	"testing"
	"time"
)

// Proxy passes the connections to one port on to another, until it is told to lose them.
type Proxy struct {
	Port int // where it listens

	mu    sync.Mutex
	lines map[*line]bool
	shut  bool
	most  int           // what a connection may carry one way until it is cut, 0 for all
	cut   chan struct{} // closed when one was
	far   time.Duration // how long everything takes one way
}

// line is one connection through the proxy; held says it carries nothing any more, and neither end is told, and mute
// the same of what comes back.
type line struct {
	down, up   net.Conn
	held, mute chan struct{}
}

// Start passes what connects to a port of its own on to target, both on this computer.
func Start(t testing.TB, target int) *Proxy {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := &Proxy{Port: l.Addr().(*net.TCPAddr).Port, lines: map[*line]bool{}}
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
			shut := p.shut
			if !shut {
				p.lines[ln] = true
			}
			p.mu.Unlock()
			if shut {
				_, _ = down.Close(), up.Close()
				continue
			}
			go p.carry(ln, down, up, ln.held)
			go p.carry(ln, up, down, ln.mute)
		}
	}()
	return p
}

// parcel is what was read from one end, and when it is at the other.
type parcel struct {
	at   time.Time
	what []byte
	err  error // there is nothing after it
}

// carry puts what one end says on its way to the other.
func (p *Proxy) carry(ln *line, from, to net.Conn, until chan struct{}) {
	way := make(chan parcel, 1024)
	go p.bring(ln, from, to, way, until)
	for sum := 0; ; {
		buf := make([]byte, 32<<10)
		n, err := from.Read(buf)
		if sum += n; p.cuts(sum) {
			n, err = 0, net.ErrClosed
		}
		p.mu.Lock()
		far := p.far
		p.mu.Unlock()
		way <- parcel{at: time.Now().Add(far), what: buf[:n], err: err}
		if err != nil {
			return
		}
	}
}

// bring hands on what is on the way, until it is told to lose it or one end is gone.
func (p *Proxy) bring(ln *line, from, to net.Conn, way <-chan parcel, until chan struct{}) {
	for lost := false; ; {
		x := <-way
		if !lost {
			time.Sleep(time.Until(x.at))
		}
		select {
		case <-until:
			lost = true
		default:
		}
		if !lost {
			_, err := to.Write(x.what)
			if lost = err != nil || x.err != nil; lost {
				_ = from.Close()
				_ = to.Close()
				p.mu.Lock()
				delete(p.lines, ln)
				p.mu.Unlock()
			}
		}
		if x.err != nil {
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

// Shut ends every connection there is and lets nobody through until Open, as a network that is down.
func (p *Proxy) Shut() {
	p.mu.Lock()
	p.shut = true
	p.mu.Unlock()
	p.Cut()
}

// Open lets who comes through again.
func (p *Proxy) Open() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.shut = false
}

// Far has everything take so long one way from now on, as if the broker were on the other side of the world.
func (p *Proxy) Far(oneWay time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.far = oneWay
}

// CutAt ends the first connection that has carried so many bytes one way, and only that one. The channel is closed then.
func (p *Proxy) CutAt(most int) <-chan struct{} {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.most, p.cut = most, make(chan struct{})
	return p.cut
}

func (p *Proxy) cuts(sum int) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.most == 0 || sum < p.most {
		return false
	}
	p.most = 0
	close(p.cut)
	return true
}

func stop(c chan struct{}) {
	select {
	case <-c:
	default:
		close(c)
	}
}
