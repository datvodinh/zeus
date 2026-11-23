package codex

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
)

// The app-server speaks JSON-RPC 2.0 without the "jsonrpc" member, one message per line on stdio.
type message struct {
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

// conn is one app-server connection. Notifications are handled in order on the reading goroutine; requests from
// the server (approvals) each get their own goroutine, since an answer can wait on the Inbox.
type conn struct {
	w       io.Writer
	wmu     sync.Mutex
	mu      sync.Mutex
	next    int64
	pending map[int64]chan reply
	closed  bool
	onNote  func(method string, params json.RawMessage)
	onReq   func(id json.RawMessage, method string, params json.RawMessage)
}

func newConn(w io.Writer) *conn {
	return &conn{w: w, pending: map[int64]chan reply{}}
}

var errClosed = errors.New("the Codex app-server exited")

func (c *conn) write(m any) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	c.wmu.Lock()
	defer c.wmu.Unlock()
	_, err = c.w.Write(append(b, '\n'))
	return err
}

func (c *conn) call(ctx context.Context, method string, params any, out any) error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return errClosed
	}
	c.next++
	id := c.next
	ch := make(chan reply, 1)
	c.pending[id] = ch
	c.mu.Unlock()
	p, _ := json.Marshal(params)
	if err := c.write(map[string]any{"id": id, "method": method, "params": json.RawMessage(p)}); err != nil {
		c.drop(id)
		return err
	}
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

func (c *conn) drop(id int64) {
	c.mu.Lock()
	delete(c.pending, id)
	c.mu.Unlock()
}

func (c *conn) notify(method string, params any) error {
	m := map[string]any{"method": method}
	if params != nil {
		m["params"] = params
	}
	return c.write(m)
}

func (c *conn) respond(id json.RawMessage, result any) {
	_ = c.write(map[string]any{"id": id, "result": result})
}

func (c *conn) refuse(id json.RawMessage, msg string) {
	_ = c.write(map[string]any{"id": id, "error": rpcError{Code: -32601, Message: msg}})
}

// read dispatches every line until the server's stdout closes.
func (c *conn) read(r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var m message
		if json.Unmarshal(sc.Bytes(), &m) != nil {
			continue
		}
		switch {
		case m.Method != "" && len(m.ID) > 0:
			if c.onReq != nil {
				go c.onReq(m.ID, m.Method, m.Params)
			} else {
				c.refuse(m.ID, "not supported")
			}
		case m.Method != "":
			if c.onNote != nil {
				c.onNote(m.Method, m.Params)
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
		ch <- reply{err: errClosed}
		delete(c.pending, id)
	}
	c.mu.Unlock()
}
