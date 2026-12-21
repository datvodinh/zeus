package stack

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/coder/websocket"
	"google.golang.org/protobuf/encoding/protojson"

	pb "example.com/app/shared/gen/protocolv1"
)

// conn is an independent client for the frame protocol (protojson frames over one WebSocket), written from the
// contract rather than shared with the services, so the tests check the protocol itself.
type conn struct {
	ws      *websocket.Conn
	wmu     sync.Mutex
	next    atomic.Uint64
	pmu     sync.Mutex
	pending map[string]chan *pb.Response
	closed  chan struct{}
	once    sync.Once
	onEvent func(*pb.Event)
}

// RPCError is a failed request.
type RPCError struct {
	Code, Message, Reason string
	Counts                map[string]int32
}

func (e *RPCError) Error() string { return e.Code + ": " + e.Message }

func newConn(ws *websocket.Conn, onEvent func(*pb.Event)) *conn {
	ws.SetReadLimit(64 << 20)
	return &conn{ws: ws, pending: map[string]chan *pb.Response{}, closed: make(chan struct{}), onEvent: onEvent}
}

func (c *conn) serve(ctx context.Context) {
	defer c.close()
	for {
		_, b, err := c.ws.Read(ctx)
		if err != nil {
			return
		}
		var f pb.Frame
		if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(b, &f); err != nil {
			continue
		}
		switch k := f.Kind.(type) {
		case *pb.Frame_Res:
			c.pmu.Lock()
			ch := c.pending[k.Res.Id]
			delete(c.pending, k.Res.Id)
			c.pmu.Unlock()
			if ch != nil {
				ch <- k.Res
			}
		case *pb.Frame_Event:
			c.onEvent(k.Event)
		}
	}
}

func (c *conn) call(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	req.Id = "t" + strconv.FormatUint(c.next.Add(1), 10)
	if od := req.ProtoReflect().Descriptor().Oneofs().ByName("params"); od != nil {
		if f := req.ProtoReflect().WhichOneof(od); f != nil {
			req.Method = strings.Replace(string(f.Name()), "_", ".", 1)
		}
	}
	ch := make(chan *pb.Response, 1)
	c.pmu.Lock()
	c.pending[req.Id] = ch
	c.pmu.Unlock()
	b, err := protojson.Marshal(&pb.Frame{Kind: &pb.Frame_Req{Req: req}})
	if err != nil {
		return nil, err
	}
	c.wmu.Lock()
	err = c.ws.Write(ctx, websocket.MessageText, b)
	c.wmu.Unlock()
	if err != nil {
		return nil, err
	}
	select {
	case res := <-ch:
		if e := res.GetError(); e != nil {
			return nil, &RPCError{Code: e.Code, Message: e.Message, Reason: e.Reason, Counts: e.Counts}
		}
		return res, nil
	case <-c.closed:
		return nil, errors.New("socket closed")
	case <-ctx.Done():
		return nil, fmt.Errorf("%s: %w", req.Method, ctx.Err())
	}
}

func (c *conn) close() {
	c.once.Do(func() {
		close(c.closed)
		_ = c.ws.Close(websocket.StatusNormalClosure, "bye")
	})
}

// setParams puts a oneof wrapper such as &pb.Request_ChatSend{...} into a request.
func setParams(req *pb.Request, p any) {
	reflect.ValueOf(req).Elem().FieldByName("Params").Set(reflect.ValueOf(p))
}
