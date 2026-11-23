package sidecar

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
)

// Client is one sidecar process: one sandbox screen.
type Client struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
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

// Start launches the sidecar command (e.g. `uv run --project sidecars/sandbox python -m sandbox cua`) and its sandbox.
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
	c := &Client{cmd: cmd, stdin: stdin, pending: map[int64]chan reply{}, done: make(chan struct{})}
	go c.read(stdout)
	var dims struct{ Width, Height int }
	if err := c.Call(ctx, "start", nil, &dims); err != nil {
		c.Close()
		return nil, fmt.Errorf("sandbox did not start: %w", err)
	}
	c.W, c.H = dims.Width, dims.Height
	return c, nil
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
	id := c.next.Add(1)
	ch := make(chan reply, 1)
	c.pmu.Lock()
	c.pending[id] = ch
	c.pmu.Unlock()
	b, _ := json.Marshal(map[string]any{"id": id, "method": method, "params": params})
	c.wmu.Lock()
	_, err := c.stdin.Write(append(b, '\n'))
	c.wmu.Unlock()
	if err != nil {
		return err
	}
	select {
	case r := <-ch:
		if r.Error != "" {
			return errors.New(r.Error)
		}
		if out != nil {
			return json.Unmarshal(r.Result, out)
		}
		return nil
	case <-c.done:
		return errors.New("sandbox exited")
	case <-ctx.Done():
		return ctx.Err()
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

// Close stops the sandbox and the process.
func (c *Client) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_ = c.Call(ctx, "stop", nil, nil)
	_ = c.stdin.Close()
	_ = c.cmd.Wait()
}
