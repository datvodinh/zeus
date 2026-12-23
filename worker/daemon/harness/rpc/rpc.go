// Package rpc is the JSON-RPC over stdio that harness protocols use: the Codex app-server (no "jsonrpc" member) and
// ACP (JSON-RPC 2.0).
package rpc

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
)

type message struct {
	V      string          `json:"jsonrpc,omitempty"`
	ID     json.RawMessage `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *rpcError) Error() string { return e.Message }

type reply struct {
	result json.RawMessage
	err    error
}

// Conn is one connection. Notifications are handled in order on the reading goroutine; requests from
// the server (approvals) each get their own goroutine, since an answer can wait on the Inbox.
type Conn struct {
	v2      bool
	w       io.Writer
	wmu     sync.Mutex
	mu      sync.Mutex
	next    int64
	pending map[int64]chan reply
	closed  bool
	// OnNote handles notifications; OnRequest handles requests from the other side.
	OnNote    func(method string, params json.RawMessage)
	OnRequest func(id json.RawMessage, method string, params json.RawMessage)
}

// New writes to w; v2 adds "jsonrpc": "2.0" to every message.
func New(w io.Writer, v2 bool) *Conn {
	return &Conn{w: w, v2: v2, pending: map[int64]chan reply{}}
}

// ErrClosed: the other side's output ended.
var ErrClosed = errors.New("the agent process exited")

func (c *Conn) write(m map[string]any) error {
	if c.v2 {
		m["jsonrpc"] = "2.0"
	}
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	c.wmu.Lock()
	defer c.wmu.Unlock()
	_, err = c.w.Write(append(b, '\n'))
	return err
}

// Call sends a request and waits for its result, decoded into out.
func (c *Conn) Call(ctx context.Context, method string, params any, out any) error {
	return c.Ask(method, params)(ctx, out)
}

// Ask sends a request and returns once it is written; what it returns waits for the result, as Call does.
func (c *Conn) Ask(method string, params any) (wait func(ctx context.Context, out any) error) {
	failed := func(err error) func(context.Context, any) error {
		return func(context.Context, any) error { return err }
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return failed(ErrClosed)
	}
	c.next++
	id := c.next
	ch := make(chan reply, 1)
	c.pending[id] = ch
	c.mu.Unlock()
	p, _ := json.Marshal(params)
	if err := c.write(map[string]any{"id": id, "method": method, "params": json.RawMessage(p)}); err != nil {
		c.drop(id)
		// A request that cannot be written reaches nobody: the other side is gone even if its output has not ended yet.
		return failed(fmt.Errorf("%w: %w", ErrClosed, err))
	}
	return func(ctx context.Context, out any) error {
		select {
		case r := <-ch:
			if r.err != nil {
				return fmt.Errorf("%s: %w", method, r.err)
			}
			if out != nil {
				return json.Unmarshal(r.result, out)
			}
			return nil
		case <-ctx.Done():
			c.drop(id)
			return ctx.Err()
		}
	}
}

func (c *Conn) drop(id int64) {
	c.mu.Lock()
	delete(c.pending, id)
	c.mu.Unlock()
}

// Notify sends a notification.
func (c *Conn) Notify(method string, params any) error {
	m := map[string]any{"method": method}
	if params != nil {
		m["params"] = params
	}
	return c.write(m)
}

// Respond answers a request.
func (c *Conn) Respond(id json.RawMessage, result any) {
	_ = c.write(map[string]any{"id": id, "result": result})
}

// Refuse answers a request with an error.
func (c *Conn) Refuse(id json.RawMessage, msg string) {
	_ = c.write(map[string]any{"id": id, "error": rpcError{Code: -32601, Message: msg}})
}

// Read dispatches every line until r ends.
func (c *Conn) Read(r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var m message
		if json.Unmarshal(sc.Bytes(), &m) != nil {
			continue
		}
		switch {
		case m.Method != "" && len(m.ID) > 0:
			if c.OnRequest != nil {
				go c.OnRequest(m.ID, m.Method, m.Params)
			} else {
				c.Refuse(m.ID, "not supported")
			}
		case m.Method != "":
			if c.OnNote != nil {
				c.OnNote(m.Method, m.Params)
			}
		case len(m.ID) > 0:
			var id int64
			if json.Unmarshal(m.ID, &id) != nil {
				continue
			}
			c.mu.Lock()
			ch := c.pending[id]
			delete(c.pending, id)
			c.mu.Unlock()
			if ch == nil {
				continue
			}
			if m.Error != nil {
				ch <- reply{err: m.Error}
			} else {
				ch <- reply{result: m.Result}
			}
		}
	}
	c.mu.Lock()
	c.closed = true
	for id, ch := range c.pending {
		ch <- reply{err: ErrClosed}
		delete(c.pending, id)
	}
	c.mu.Unlock()
}
