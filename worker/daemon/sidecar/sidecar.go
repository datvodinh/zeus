package sidecar

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
)

// Client is one sandbox screen: a sidecar process of its own, or the line to one that another process has.
type Client struct {
	cmd     *exec.Cmd // nil for one of another process
	in      io.WriteCloser
	wmu     sync.Mutex
	next    atomic.Int64
	pmu     sync.Mutex
	pending map[int64]chan reply
	done    chan struct{}
	W, H    int
}

type reply struct {
	Result json.RawMessage `json:"result"`
	Error  string          `json:"error"`
}

// Start launches the sidecar command (e.g. `uv run --project worker/sandbox python -m sandbox cua`) and its sandbox.
func Start(ctx context.Context, command []string) (*Client, error) {
	if len(command) == 0 {
		return nil, errors.New("no sidecar command configured")
	}
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Env = append(os.Environ(), "CUA_TELEMETRY=0")
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	c := newClient(stdin, stdout)
	c.cmd = cmd
	if err := c.start(ctx); err != nil {
		c.Close()
		return nil, fmt.Errorf("sandbox did not start: %w", err)
	}
	return c, nil
}

// Dial is the screen of a sidecar that another process has and serves at a unix socket, once it is up.
func Dial(ctx context.Context, socket string) (*Client, error) {
	conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "unix", socket)
	if err != nil {
		return nil, err
	}
	c := newClient(conn, conn)
	if err := c.start(ctx); err != nil {
		c.Leave()
		return nil, err
	}
	return c, nil
}

func newClient(in io.WriteCloser, out io.Reader) *Client {
	c := &Client{in: in, pending: map[int64]chan reply{}, done: make(chan struct{})}
	go c.read(out)
	return c
}

func (c *Client) start(ctx context.Context) error {
	var dims struct{ Width, Height int }
	err := c.Call(ctx, "start", nil, &dims)
	c.W, c.H = dims.Width, dims.Height
	return err
}

func (c *Client) read(r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var m struct {
			ID int64 `json:"id"`
			reply
		}
		if json.Unmarshal(sc.Bytes(), &m) != nil {
			continue
		}
		c.pmu.Lock()
		ch := c.pending[m.ID]
		delete(c.pending, m.ID)
		c.pmu.Unlock()
		if ch != nil {
			ch <- m.reply
		}
	}
	close(c.done)
}

// Call runs one method.
func (c *Client) Call(ctx context.Context, method string, params any, out any) error {
	res, err := c.Ask(ctx, method, params)
	if err != nil || out == nil {
		return err
	}
	return json.Unmarshal(res, out)
}

// Ask is Call with the answer as it came.
func (c *Client) Ask(ctx context.Context, method string, params any) (json.RawMessage, error) {
	id := c.next.Add(1)
	ch := make(chan reply, 1)
	c.pmu.Lock()
	c.pending[id] = ch
	c.pmu.Unlock()
	b, _ := json.Marshal(map[string]any{"id": id, "method": method, "params": params})
	c.wmu.Lock()
	_, err := c.in.Write(append(b, '\n'))
	c.wmu.Unlock()
	if err != nil {
		return nil, err
	}
	select {
	case r := <-ch:
		if r.Error != "" {
			return nil, errors.New(r.Error)
		}
		return r.Result, nil
	case <-c.done:
		return nil, errors.New("sandbox exited")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Screenshot returns a JPEG and the screen size.
func (c *Client) Screenshot(ctx context.Context, quality, maxWidth int) ([]byte, int, int, error) {
	var r struct {
		JPEG          string `json:"jpeg"`
		Width, Height int
	}
	if err := c.Call(ctx, "screenshot", map[string]int{"quality": quality, "max_width": maxWidth}, &r); err != nil {
		return nil, 0, 0, err
	}
	b, err := base64.StdEncoding.DecodeString(r.JPEG)
	return b, r.Width, r.Height, err
}

// Done is closed when nothing answers any more.
func (c *Client) Done() <-chan struct{} { return c.done }

// Close stops the sandbox, and the process where it is ours.
func (c *Client) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_ = c.Call(ctx, "stop", nil, nil)
	c.Leave()
	if c.cmd != nil {
		_ = c.cmd.Wait()
	}
}

// Leave has nothing more to do with the sandbox. One that another process has stays as it is.
func (c *Client) Leave() { _ = c.in.Close() }
