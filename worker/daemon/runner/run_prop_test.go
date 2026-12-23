package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link/linktest"
)

// Bug: once the connection a run was assigned on ended, every command and agent tool of the run was refused for good.
// Property: however often the connection ends and is made again while a run works, its hook, its tools and git are
// answered by the broker, on the next connection when they ask while there is none.
func TestARunIsAnsweredOnWhateverConnectionThereIs(t *testing.T) {
	needsShell(t)
	t.Parallel()
	b := &linktest.Broker{Answer: func(req *pb.Request) (*pb.Response, error) {
		res := &pb.Response{Ok: true}
		if ask := req.GetApprovalAsk(); ask != nil {
			res.Result = &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Decision: "allow", Reason: ask.GetApproval().GetDetail()}}
		}
		if call := req.GetAgentTool(); call != nil {
			res.Result = &pb.Response_AgentToolResult{AgentToolResult: &pb.AgentToolResult{ResultJson: call.GetArgsJson()}}
		}
		if git := req.GetGitCredentialGet(); git != nil {
			res.Result = &pb.Response_GitCredential{GitCredential: &pb.GitCredential{Password: git.GetHost()}}
		}
		return res, nil
	}}
	d := newRunner(t, b)
	// As the daemon's session does it: what a connection brings runs under a context that ends with it.
	connect := func() (ctx context.Context, end func()) {
		conn := b.Dial(t)
		ctx, stop := context.WithCancel(t.Context())
		d.link.Connected(conn)
		return ctx, func() { d.link.Dropped(conn); conn.Close("dropped"); stop() }
	}
	_, end := connect()
	runs := 0
	rapid.Check(t, func(rt *rapid.T) {
		if end != nil {
			end()
		}
		ctx, stop := connect()
		end = stop
		runs++
		a := assigned(fmt.Sprintf("line-%d", runs), "script")
		a.Prompt = "exec sleep 600"
		r := d.take(a)
		if err := r.start(ctx); err != nil {
			rt.Fatal(err)
		}
		waiting := map[string]chan string{}
		answered := func() {
			for want, got := range waiting {
				if s := <-got; s != want {
					rt.Errorf("a call was answered %q, want %q", s, want)
				}
				delete(waiting, want)
			}
		}
		for i := range rapid.IntRange(2, 12).Draw(rt, "steps") {
			switch what := rapid.SampledFrom([]string{"line", "hook", "tool", "git"}).Draw(rt, "step"); {
			case what != "line":
				got := make(chan string, 1)
				waiting[strconv.Itoa(i)] = got
				go func() { got <- askOnSocket(r.doors.Env()["DAEMON_SOCK"], what, i) }()
			case end != nil:
				end()
				end = nil
			default:
				_, end = connect()
			}
			if end != nil {
				answered()
			}
		}
		if end == nil {
			_, end = connect()
		}
		answered()
		r.stop("test over")
	})
	gone(t, d)
	end()
}

// askOnSocket asks what the run's helper processes ask, and returns what the broker said.
func askOnSocket(sock, what string, n int) string {
	req := toolsock.Request{Op: "tool", Tool: "post_progress", Args: json.RawMessage(strconv.Itoa(n))}
	switch what {
	case "hook":
		req = toolsock.Request{Op: "hook", Hook: json.RawMessage(fmt.Sprintf(`{"tool_name":"Bash","tool_input":{"command":"%d"}}`, n))}
	case "git":
		req = toolsock.Request{Op: "git_credential", Args: json.RawMessage(fmt.Sprintf(`{"host":"%d"}`, n))}
	}
	res, err := toolsock.Call(context.Background(), sock, req, 30*time.Second)
	if err != nil {
		return err.Error()
	}
	switch what {
	case "hook":
		var out struct {
			H struct{ PermissionDecisionReason string } `json:"hookSpecificOutput"`
		}
		_ = json.Unmarshal(res.Hook, &out)
		return out.H.PermissionDecisionReason
	case "git":
		var c pb.GitCredential
		_ = json.Unmarshal([]byte(res.Text), &c)
		return c.Password + res.Error
	}
	return res.Text + res.Error
}
