// Package toolsock is the line-JSON unix socket between a harness's helper subprocesses (hook, MCP server) and the
// process that owns the session (daemon or coordinator). Only the owner's user can open it.
package toolsock

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"time"
)

// Request is one hook check or tool call.
type Request struct {
	// hook | tool
	Op   string          `json:"op"`
	Tool string          `json:"tool,omitempty"`
	Args json.RawMessage `json:"args,omitempty"`
	Hook json.RawMessage `json:"hook,omitempty"`
}

// Response answers a Request.
type Response struct {
	Text  string          `json:"text,omitempty"`
	Image []byte          `json:"image,omitempty"`
	Error string          `json:"error,omitempty"`
	Hook  json.RawMessage `json:"hook,omitempty"`
}

// Handler answers requests.
type Handler func(ctx context.Context, r Request) Response

// Server listens on one socket path.
type Server struct {
	l    net.Listener
	path string
}

// Listen starts serving. Close removes the socket.
func Listen(ctx context.Context, path string, h Handler) (*Server, error) {
	_ = os.Remove(path)
	l, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	_ = os.Chmod(path, 0o600)
	s := &Server{l: l, path: path}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go serve(ctx, c, h)
		}
	}()
	return s, nil
}

func serve(ctx context.Context, c net.Conn, h Handler) {
	defer func() { _ = c.Close() }()
	r := bufio.NewReader(c)
	enc := json.NewEncoder(c)
	for {
		line, err := r.ReadBytes('\n')
		if err != nil {
			return
		}
		var req Request
		if err := json.Unmarshal(line, &req); err != nil {
			_ = enc.Encode(Response{Error: "bad request"})
			continue
		}
		_ = enc.Encode(h(ctx, req))
	}
}

// Path is the socket path.
func (s *Server) Path() string { return s.path }

// Close stops serving.
func (s *Server) Close() {
	_ = s.l.Close()
	_ = os.Remove(s.path)
}

// Call sends one request and waits up to timeout (approvals can wait on you for a long time).
func Call(path string, req Request, timeout time.Duration) (Response, error) {
	c, err := net.DialTimeout("unix", path, 5*time.Second)
	if err != nil {
		return Response{}, err
	}
	defer func() { _ = c.Close() }()
	_ = c.SetDeadline(time.Now().Add(timeout))
	if err := json.NewEncoder(c).Encode(req); err != nil {
		return Response{}, err
	}
	line, err := bufio.NewReader(c).ReadBytes('\n')
	if err != nil {
		return Response{}, err
	}
	var res Response
	if err := json.Unmarshal(line, &res); err != nil {
		return Response{}, errors.New("bad response")
	}
	return res, nil
}
