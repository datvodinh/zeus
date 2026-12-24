package link

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"pgregory.net/rapid"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// slowBroker answers a step with its own detail and a tool call with its own arguments, each only after a while, so
// a connection often ends with answers still owed.
type slowBroker struct {
	url  string
	mu   sync.Mutex
	runs map[string]int // how often each tool call came
}

func newSlowBroker(t *testing.T) *slowBroker {
	t.Helper()
	b := &slowBroker{runs: map[string]int{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		c := wire.New(ws)
		c.OnRequest = b.answer
		_ = c.Serve(r.Context())
	}))
	t.Cleanup(srv.Close)
	b.url = "ws" + strings.TrimPrefix(srv.URL, "http")
	return b
}

func (b *slowBroker) answer(_ context.Context, req *pb.Request) (*pb.Response, error) {
	args := req.GetAgentTool().GetArgsJson() + req.GetCoordTool().GetArgsJson()
	if args != "" {
		b.mu.Lock()
		b.runs[args]++
		b.mu.Unlock()
	}
	time.Sleep(2 * time.Millisecond)
	if args != "" {
		return &pb.Response{Result: &pb.Response_AgentToolResult{AgentToolResult: &pb.AgentToolResult{ResultJson: args}}}, nil
	}
	return &pb.Response{Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Reason: req.GetApprovalAsk().GetApproval().GetDetail()}}}, nil
}

func (b *slowBroker) came(call string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.runs[call]
}

// Bug: a request sent again on a new connection kept its number, which could be another call's: they swapped answers.
// Property: whenever connections end, each call gets the answer to its own request; a tool call without a number of its
// own reaches the broker at most once and its caller is told, and a call with one is always answered.
func TestACallGetsItsOwnAnswerWhateverConnectionsEnd(t *testing.T) {
	t.Parallel()
	b := newSlowBroker(t)
	calls := 0
	rapid.Check(t, func(rt *rapid.T) {
		l := New("", nil)
		connect := func() (end func()) {
			ws, _, err := websocket.Dial(t.Context(), b.url, nil)
			if err != nil {
				rt.Fatal(err)
			}
			c := wire.New(ws)
			go func() { _ = c.Serve(t.Context()) }()
			l.Connected(c)
			return func() { l.Dropped(c); c.Close("ended") }
		}
		var end func()
		var all sync.WaitGroup
		wrong := make(chan string, 100)
		ask := func(what string) {
			calls++
			name := strconv.Itoa(calls)
			req := &pb.Request{Params: &pb.Request_ApprovalAsk{ApprovalAsk: &pb.ApprovalAsk{Approval: &pb.Approval{Detail: name}}}}
			tool := what == "agent's call" || what == "call without a number"
			switch what {
			case "agent's call":
				req = &pb.Request{Params: &pb.Request_AgentTool{AgentTool: &pb.AgentToolCall{ArgsJson: name}}}
			case "call without a number":
				req = &pb.Request{Params: &pb.Request_CoordTool{CoordTool: &pb.CoordToolCall{ArgsJson: name}}}
			case "journal's call":
				req = &pb.Request{Params: &pb.Request_AgentTool{AgentTool: &pb.AgentToolCall{ArgsJson: name, Call: name}}}
			case "numbered call":
				req = &pb.Request{Params: &pb.Request_CoordTool{CoordTool: &pb.CoordToolCall{ArgsJson: name, Call: int64(calls)}}}
			}
			all.Go(func() {
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				res, err := l.Call(ctx, req)
				switch got := res.GetApprovalDecision().GetReason() + res.GetAgentToolResult().GetResultJson(); {
				case tool && b.came(name) > 1:
					wrong <- "tool call " + name + " reached the broker twice"
				case tool && errors.Is(err, ErrMaybeDone):
				case err != nil:
					wrong <- "call " + name + ": " + err.Error()
				case got != name:
					wrong <- "call " + name + " got the answer to " + got
				}
			})
		}
		for _, step := range rapid.SliceOfN(rapid.SampledFrom([]string{"step", "agent's call", "journal's call", "call without a number", "numbered call", "line", "wait"}), 2, 30).Draw(rt, "steps") {
			switch step {
			case "line":
				if end != nil {
					end()
					end = nil
				} else {
					end = connect()
				}
			case "wait":
				time.Sleep(time.Millisecond)
			default:
				ask(step)
			}
		}
		if end == nil {
			end = connect()
		}
		all.Wait()
		end()
		select {
		case w := <-wrong:
			rt.Fatal(w)
		default:
		}
	})
}
