package doors

import (
	"context"
	"encoding/json"
	"maps"
	"time"

	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/hook"
	"example.com/app/worker/daemon/runenv"
)

// hostWait is how long a connection is held while it is decided.
const hostWait = 2 * time.Minute

// answer is for the program's helpers: its hook, git's credential helper, its MCP server and "daemon artifact".
func (d *Doors) answer(ctx context.Context, req toolsock.Request) toolsock.Response {
	switch req.Op {
	case "hook":
		var in hook.Input
		if err := json.Unmarshal(req.Hook, &in); err != nil {
			return toolsock.Response{Hook: hook.Output(false, "unreadable hook input")}
		}
		return toolsock.Response{Hook: d.hook(ctx, in)}
	case "git_credential":
		var g pb.GitCredentialGet
		_ = json.Unmarshal(req.Args, &g)
		c, err := d.c.Behind.Credential(ctx, &g)
		if err != nil {
			return toolsock.Response{Error: err.Error()}
		}
		b, _ := json.Marshal(c) //nolint:gosec // G117: the git credential helper's answer, over the program's own socket
		return toolsock.Response{Text: string(b)}
	case "tool":
		return d.c.Behind.Tool(ctx, req.Tool, req.Args)
	}
	return toolsock.Response{Error: "unknown op"}
}

func (d *Doors) hook(ctx context.Context, in hook.Input) []byte {
	if hook.Ours(in.Tool) {
		return hook.Output(true, "")
	}
	ap := hook.Approval(d.c.Harness, in)
	ok, reason := d.c.Behind.Allow(ctx, ap)
	if cmd := ap.Detail; ok && in.Tool == "Bash" && d.c.File && cmd != "" {
		// Its output passes through the redactor before the model reads it.
		input := maps.Clone(in.ToolInput)
		input["command"] = runenv.Wrap(cmd, d.c.Self, d.File())
		return hook.Rewritten(reason, input)
	}
	return hook.Output(ok, reason)
}

// Ask is for a harness that asks before a step in its own protocol (Codex, ACP).
func (d *Doors) Ask(ctx context.Context, ap *pb.Approval) (bool, string) {
	ap.Harness = d.c.Harness
	if ap.Cwd == "" {
		ap.Cwd = d.c.Cwd
	}
	if ap.Action == "shell" && hook.Pushes(ap.Detail) {
		ap.Action = "push"
	}
	return d.c.Behind.Allow(ctx, ap)
}

// host says whether the program may reach host. Every host is open unless Settings > Approvals blocks it or the
// environment reaches only listed hosts. A connection is never a card, in any mode.
func (d *Doors) host(ctx context.Context, host string) (bool, string) {
	ctx, cancel := context.WithTimeout(ctx, hostWait)
	defer cancel()
	ok, reason := d.c.Behind.Allow(ctx, &pb.Approval{Action: "network", Detail: host, Why: "Connect to " + host})
	if !ok && ctx.Err() != nil {
		reason = "no answer in the Inbox yet; allow " + host + " there and try again"
	}
	return ok, reason
}
