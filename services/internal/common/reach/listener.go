package reach

import (
	"errors"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// maxOpen is how many connections a Listener carries at once. Each is a computer's socket or one of its transfers.
const maxOpen = 4096

// Listener hands the connections that arrive as WebSockets on the app listener to the daemon listener's server,
// which runs TLS on each as on a connection to its own port.
type Listener struct {
	conns chan net.Conn
	done  chan struct{}
	once  sync.Once
	open  chan struct{}
}

func NewListener() *Listener {
	return &Listener{conns: make(chan net.Conn), done: make(chan struct{}), open: make(chan struct{}, maxOpen)}
}

// ServeHTTP takes one connection. It asks for no sign-in: what comes through is a TLS connection to the daemon
// listener, which checks the computer's certificate as it does on its own port.
func (l *Listener) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	select {
	case l.open <- struct{}{}:
		defer func() { <-l.open }()
	default:
		http.Error(w, "too many connections", http.StatusServiceUnavailable)
		return
	}
	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	closed := make(chan struct{})
	c := newStream(ws, func() { close(closed) })
	wait := time.NewTimer(10 * time.Second)
	defer wait.Stop()
	select {
	case l.conns <- c:
	case <-l.done:
		_ = c.Close()
		return
	case <-wait.C:
		_ = c.Close()
		return
	}
	select {
	case <-closed:
	case <-l.done:
		_ = c.Close()
	}
}

func (l *Listener) Accept() (net.Conn, error) {
	select {
	case c := <-l.conns:
		return c, nil
	case <-l.done:
		return nil, errors.New("listener closed")
	}
}

func (l *Listener) Close() error {
	l.once.Do(func() { close(l.done) })
	return nil
}

func (l *Listener) Addr() net.Addr { return addr{} }
