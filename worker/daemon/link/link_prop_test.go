package link

import (
	"context"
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
func slowBroker(t *testing.T) (url string) {
	t.Helper()
	answer := func(_ context.Context, req *pb.Request) (*pb.Response, error) {
		time.Sleep(2 * time.Millisecond)
		if args := req.GetAgentTool().GetArgsJson(); args != "" {
			return &pb.Response{Result: &pb.Response_AgentToolResult{AgentToolResult: &pb.AgentToolResult{ResultJson: args}}}, nil
		}
		return &pb.Response{Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Reason: req.GetApprovalAsk().GetApproval().GetDetail()}}}, nil
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		c := wire.New(ws)
		c.OnRequest = answer
		_ = c.Serve(r.Context())
	}))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http")
}

// Bug: a request sent again on a new connection kept its number, which could be another call's: they swapped answers.
// Property: whenever connections end, each call gets the answer to its own request.
func TestACallGetsItsOwnAnswerWhateverConnectionsEnd(t *testing.T) {
	t.Parallel()
	url := slowBroker(t)
	calls := 0
	rapid.Check(t, func(rt *rapid.T) {
		l := New("", nil)
		connect := func() (end func()) {
			ws, _, err := websocket.Dial(t.Context(), url, nil)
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
			if what == "tool" {
				req = &pb.Request{Params: &pb.Request_AgentTool{AgentTool: &pb.AgentToolCall{ArgsJson: name, Call: name}}}
			}
			all.Go(func() {
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				res, err := l.Call(ctx, req)
				if got := res.GetApprovalDecision().GetReason() + res.GetAgentToolResult().GetResultJson(); err != nil {
					wrong <- "call " + name + ": " + err.Error()
				} else if got != name {
					wrong <- "call " + name + " got the answer to " + got
				}
			})
		}
		for _, step := range rapid.SliceOfN(rapid.SampledFrom([]string{"step", "tool", "line", "wait"}), 2, 30).Draw(rt, "steps") {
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
