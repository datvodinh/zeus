// Package wire frames protocol.v1 messages as protojson over one WebSocket and correlates requests with responses.
// The broker, daemon and coordinator all use it.
package wire

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"google.golang.org/protobuf/encoding/protojson"

	pb "example.com/app/shared/gen/protocolv1"
)

// Handler answers a request. Returning a nil result with nil error answers with Ok.
type Handler func(ctx context.Context, req *pb.Request) (*pb.Response, error)

// EventHandler receives pushed events.
type EventHandler func(ctx context.Context, ev *pb.Event)

// Error is a request failure with a protocol error code.
type Error struct {
	Code    string
	Message string
	// Reason and Counts say exactly why, for refusals the apps word themselves.
	Reason string
	Counts map[string]int32
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// ErrUnanswered is a request that was sent on a socket that ended before the answer: it may have been carried out.
var ErrUnanswered = errors.New("connection closed")

// Errf builds an Error.
func Errf(code, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

var (
	marshal   = protojson.MarshalOptions{}
	unmarshal = protojson.UnmarshalOptions{DiscardUnknown: true}
)

// Conn is one socket. Reads run in Serve; writes are serialized.
type Conn struct {
	ws      *websocket.Conn
	wmu     sync.Mutex
	nextID  atomic.Uint64
	pmu     sync.Mutex
	pending map[string]chan *pb.Response
	closed  chan struct{}
	once    sync.Once
	// OnRequest and OnEvent are set before Serve.
	OnRequest Handler
	OnEvent   EventHandler
	// InOrder, when set, picks the requests that are handled one after another in the order they came, before
	// the next frame is read. Their handler must not wait on this connection. Set before Serve.
	InOrder func(*pb.Request) bool
}

// New wraps an accepted or dialed WebSocket.
func New(ws *websocket.Conn) *Conn {
	ws.SetReadLimit(32 << 20)
	return &Conn{ws: ws, pending: map[string]chan *pb.Response{}, closed: make(chan struct{})}
}

// Closed is closed when the socket ends.
func (c *Conn) Closed() <-chan struct{} { return c.closed }

// Close ends the socket.
func (c *Conn) Close(reason string) {
	c.once.Do(func() {
		close(c.closed)
		_ = c.ws.Close(websocket.StatusNormalClosure, reason)
	})
}

// Drop ends the socket without a goodbye, which a peer that is gone would never answer.
func (c *Conn) Drop() {
	c.once.Do(func() {
		close(c.closed)
		_ = c.ws.CloseNow()
	})
}

// Ping waits until the peer shows it is there. Serve must run.
func (c *Conn) Ping(ctx context.Context) error { return c.ws.Ping(ctx) }

// Write sends one frame.
func (c *Conn) Write(ctx context.Context, f *pb.Frame) error {
	b, err := marshal.Marshal(f)
	if err != nil {
		return err
	}
	c.wmu.Lock()
	defer c.wmu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	// The socket library closes the socket when a write's context ends, so a caller that stops waiting (an app's
	// stream pump replaced by a new subscribe) would cut the whole socket: only a peer stuck for 30 seconds does.
	wctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	return c.ws.Write(wctx, websocket.MessageText, b)
}

// Push sends an event.
func (c *Conn) Push(ctx context.Context, ev *pb.Event) error {
	return c.Write(ctx, &pb.Frame{Kind: &pb.Frame_Event{Event: ev}})
}

// Call sends a request and waits for its response.
func (c *Conn) Call(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	if req.Id == "" {
		req.Id = "r" + strconv.FormatUint(c.nextID.Add(1), 10)
	}
	if req.Method == "" {
		req.Method = MethodName(req)
	}
	ch := make(chan *pb.Response, 1)
	c.pmu.Lock()
	c.pending[req.Id] = ch
	c.pmu.Unlock()
	defer func() {
		c.pmu.Lock()
		delete(c.pending, req.Id)
		c.pmu.Unlock()
	}()
	if err := c.Write(ctx, &pb.Frame{Kind: &pb.Frame_Req{Req: req}}); err != nil {
		return nil, err
	}
	select {
	case res := <-ch:
		if !res.Ok {
			e := res.GetError()
			if e == nil {
				return res, &Error{Code: "internal", Message: "request failed"}
			}
			return res, &Error{Code: e.Code, Message: e.Message, Reason: e.Reason, Counts: e.Counts}
		}
		return res, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-c.closed:
		return nil, ErrUnanswered
	}
}

// Serve reads frames until the socket closes. Requests are handled concurrently.
func (c *Conn) Serve(ctx context.Context) error {
	defer c.Close("done")
	for {
		_, b, err := c.ws.Read(ctx)
		if err != nil {
			return err
		}
		f := &pb.Frame{}
		if err := unmarshal.Unmarshal(b, f); err != nil {
			continue
		}
		switch k := f.Kind.(type) {
		case *pb.Frame_Res:
			c.pmu.Lock()
			ch := c.pending[k.Res.Id]
			c.pmu.Unlock()
			if ch != nil {
				ch <- k.Res
			}
		case *pb.Frame_Req:
			if c.InOrder != nil && c.InOrder(k.Req) {
				c.handle(ctx, k.Req)
				continue
			}
			go c.handle(ctx, k.Req)
		case *pb.Frame_Event:
			if c.OnEvent != nil {
				c.OnEvent(ctx, k.Event)
			}
		}
	}
}

func (c *Conn) handle(ctx context.Context, req *pb.Request) {
	var res *pb.Response
	var err error
	if c.OnRequest == nil {
		err = Errf("bad_request", "no handler")
	} else {
		res, err = c.OnRequest(ctx, req)
	}
	if res == nil {
		res = &pb.Response{}
	}
	res.Id = req.Id
	if err != nil {
		var we *Error
		if !errors.As(err, &we) {
			we = &Error{Code: "internal", Message: err.Error()}
		}
		res.Ok = false
		res.Error = &pb.ErrorInfo{Code: we.Code, Message: we.Message, Reason: we.Reason, Counts: we.Counts}
		res.Result = nil
	} else {
		res.Ok = true
		if res.Result == nil {
			res.Result = &pb.Response_Done{Done: &pb.Ok{}}
		}
	}
	_ = c.Write(ctx, &pb.Frame{Kind: &pb.Frame_Res{Res: res}})
}
