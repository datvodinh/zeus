// Package holder has an agent's desktop in a process of its own, so that no daemon that is updated, restarted or killed
// takes it from the agent. The next one finds it as it was.
package holder

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync"
	"time"

	"example.com/app/worker/daemon/keeper/apart"
	"example.com/app/worker/daemon/sidecar"
)

// Box is where a holder lives.
type Box struct {
	apart.Box
	// Run is whose desktop it has, and Command what starts that.
	Run     string   `json:"run"`
	Command []string `json:"command"`
}

// Make starts a holder apart from this daemon, with a box of its own under root, and it boots the desktop. argv is its
// command up to the folder.
func Make(ctx context.Context, root, run string, command []string, argv ...string) (*Box, error) {
	b, err := create(root, run, command)
	if err == nil {
		err = b.Start(ctx, argv)
	}
	if err != nil {
		return nil, fmt.Errorf("start a desktop: %w", err)
	}
	return b, nil
}

func create(root, run string, command []string) (b *Box, err error) {
	b = &Box{Run: run, Command: command}
	if b.Box, err = apart.NewBox(root); err != nil {
		return nil, err
	}
	err = b.Save(b)
	return b, err
}

// Boxes are all that are under root, also those whose holder is gone.
func Boxes(root string) (all []*Box, err error) {
	dirs, err := apart.Folders(root)
	for _, dir := range dirs {
		b := &Box{}
		_ = b.Load(dir, b) // a daemon that ended while it made one left nothing to read
		all = append(all, b)
	}
	return all, err
}

// Desktop is the one it has, once that is up. To leave it is not to close it.
func (b *Box) Desktop(ctx context.Context) (*sidecar.Client, error) {
	return sidecar.Dial(ctx, b.Socket)
}

// patience is how long a desktop has to close. One that is only just booted is first up, and that can take long.
const patience = 10 * time.Minute

// End has the desktop closed, and with it the holder. wait returns when both are gone.
func (b *Box) End() (wait func()) { return b.Box.End(&call{Method: "stop"}, patience) }

// call is one of the sidecar's own: the daemon asks a holder as it asks a sidecar.
type call struct {
	ID     int64           `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params,omitempty"`
}

type answer struct {
	ID     int64           `json:"id"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  string          `json:"error,omitempty"`
}

type holder struct {
	b   *Box
	log *slog.Logger
	// It ends when nobody was there for so many of these. Until the first daemon comes that is less: nobody knows of it.
	beat           time.Duration
	unknown, alone int

	end  context.CancelFunc // of the desktop, and with it of all
	up   chan struct{}      // closed when it is known what became of the start
	desk *sidecar.Client
	err  error

	mu    sync.Mutex
	lines map[net.Conn]bool
}

// Keep is the life of a holder whose box is dir. It returns when the desktop is closed or ended by itself, when ctx ends,
// or when nobody comes.
func Keep(ctx context.Context, dir string, log *slog.Logger) error {
	b := &Box{}
	if err := b.Load(dir, b); err != nil {
		return err
	}
	den, err := apart.Here(b.ID)
	if err != nil {
		return err
	}
	mark := den.Mark()
	return newHolder(b, log).keep(ctx, &mark)
}

func newHolder(b *Box, log *slog.Logger) *holder {
	return &holder{b: b, log: log, beat: time.Second, unknown: 60, alone: 3600, up: make(chan struct{}), lines: map[net.Conn]bool{}}
}

func (h *holder) keep(ctx context.Context, mark *apart.Mark) error {
	l, leave, err := h.b.Take(mark)
	if err != nil {
		return err
	}
	defer leave()
	ctx, h.end = context.WithCancel(ctx)
	defer h.end()
	go h.boot(ctx)
	go h.accept(ctx, l)
	h.live(ctx)
	h.end()
	if <-h.up; h.desk != nil {
		h.desk.Close()
	}
	_ = l.Close()
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.lines {
		_ = c.Close()
	}
	h.lines = nil
	return nil
}

func (h *holder) boot(ctx context.Context) {
	h.desk, h.err = sidecar.Start(ctx, h.b.Command)
	close(h.up)
	if h.err != nil {
		h.log.Error("the desktop does not start", "err", h.err) // whoever asks is told why
		return
	}
	<-h.desk.Done()
	h.end()
}

// live returns when the holder has to end.
func (h *holder) live(ctx context.Context) {
	t := time.NewTicker(h.beat)
	defer t.Stop()
	for quiet, limit := 0, h.unknown; quiet < limit && h.b.There(); quiet++ {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		h.mu.Lock()
		if len(h.lines) > 0 {
			quiet, limit = 0, h.alone
		}
		h.mu.Unlock()
	}
	h.log.Info("nobody comes")
}

func (h *holder) accept(ctx context.Context, l net.Listener) {
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		go h.serve(ctx, c)
	}
}

// serve does what a daemon asks for. More than one can be there: the last one goes when the next has come.
func (h *holder) serve(ctx context.Context, c net.Conn) {
	defer func() { _ = c.Close() }()
	h.mu.Lock()
	if h.lines != nil {
		h.lines[c] = true
	}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.lines, c)
		h.mu.Unlock()
	}()
	var one sync.Mutex
	says := json.NewEncoder(c)
	for r := bufio.NewReader(c); ; {
		line, err := r.ReadBytes('\n')
		if err != nil {
			return
		}
		var q call
		if err := json.Unmarshal(line, &q); err != nil {
			h.log.Warn("a line that is not understood", "err", err)
			continue
		}
		if q.Method == "stop" {
			h.end()
			continue
		}
		go func() {
			a := answer{ID: q.ID}
			res, err := h.do(ctx, &q)
			if a.Result = res; err != nil {
				a.Error = err.Error()
			}
			one.Lock()
			defer one.Unlock()
			_ = says.Encode(&a)
		}()
	}
}

func (h *holder) do(ctx context.Context, q *call) (json.RawMessage, error) {
	select {
	case <-h.up:
	case <-ctx.Done():
	}
	if ctx.Err() != nil {
		return nil, errors.New("the desktop is closed")
	}
	if h.err != nil {
		return nil, h.err
	}
	if q.Method == "start" {
		return json.Marshal(map[string]int{"width": h.desk.W, "height": h.desk.H})
	}
	return h.desk.Ask(ctx, q.Method, q.Params)
}
