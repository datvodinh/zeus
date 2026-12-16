package runner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"example.com/app/project/assets"
	"example.com/app/shared/common/stategit"
	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/hook"
	"example.com/app/worker/daemon/runenv"
	"example.com/app/worker/daemon/sidecar"
)

// handleSock answers the session's hook and MCP helper processes.
func (r *run) handleSock(ctx context.Context, req toolsock.Request) toolsock.Response {
	switch req.Op {
	case "hook":
		var in hook.Input
		if err := json.Unmarshal(req.Hook, &in); err != nil {
			return toolsock.Response{Hook: hook.Output(false, "unreadable hook input")}
		}
		if hook.Ours(in.Tool) {
			return toolsock.Response{Hook: hook.Output(true, "")}
		}
		ap := hook.Approval(r.a.Run.Harness, in)
		allow, reason := r.ask(ctx, ap)
		if cmd := ap.Detail; allow && in.Tool == "Bash" && r.envFile != "" && cmd != "" {
			// Its output passes through the redactor before the model reads it.
			input := maps.Clone(in.ToolInput)
			input["command"] = runenv.Wrap(cmd, r.d.cfg.Self, r.envFile)
			return toolsock.Response{Hook: hook.Rewritten(reason, input)}
		}
		return toolsock.Response{Hook: hook.Output(allow, reason)}
	case "git_credential":
		var g pb.GitCredentialGet
		_ = json.Unmarshal(req.Args, &g)
		g.Run = r.id
		res, err := r.d.call(ctx, &pb.Request{Params: &pb.Request_GitCredentialGet{GitCredentialGet: &g}})
		if err != nil {
			return toolsock.Response{Error: err.Error()}
		}
		b, _ := json.Marshal(res.GetGitCredential()) //nolint:gosec // G117: the git credential helper's answer, over the run's own socket
		return toolsock.Response{Text: string(b)}
	case "tool":
		if t, ok := strings.CutPrefix(req.Tool, "computer_"); ok {
			return r.computerTool(ctx, t, req.Args)
		}
		if req.Tool == "file_propose" {
			return r.proposeFile(ctx, req.Args)
		}
		if res, ok := r.artifactTool(ctx, req.Tool, req.Args); ok {
			return res
		}
		if req.Tool == "open_pull_request" {
			req.Args = r.pullRequestArgs(req.Args)
			if why := r.branchSecret(req.Args); why != "" {
				return toolsock.Response{Error: why}
			}
		}
		res, err := r.agentTool(ctx, req.Tool, req.Args)
		if err != nil {
			return toolsock.Response{Error: err.Error()}
		}
		return toolsock.Response{Text: res.GetAgentToolResult().GetResultJson()}
	}
	return toolsock.Response{Error: "unknown op"}
}

func (r *run) ask(ctx context.Context, ap *pb.Approval) (bool, string) {
	res, err := r.d.call(ctx, &pb.Request{Params: &pb.Request_ApprovalAsk{ApprovalAsk: &pb.ApprovalAsk{Run: r.id, Approval: ap}}})
	if err != nil {
		return false, "Could not reach the approval service: " + err.Error()
	}
	dec := res.GetApprovalDecision()
	return dec.GetDecision() == "allow", dec.GetReason()
}

// decideHost asks the broker whether the run may reach host. Every host is reachable unless Settings > Network
// blocks it or the environment reaches only listed hosts. A connection is never a card, in any mode.
func (r *run) decideHost(ctx context.Context, host string) (bool, string) {
	ctx, cancel := context.WithTimeout(ctx, networkWait)
	defer cancel()
	ok, reason := r.ask(ctx, &pb.Approval{Action: "network", Detail: host, Why: "Connect to " + host})
	if !ok && ctx.Err() != nil {
		reason = "no answer in the Inbox yet; allow " + host + " there and try again"
	}
	return ok, reason
}

// askInProtocol is for harnesses that raise approvals inside their own protocol (Codex, ACP).
func (r *run) askInProtocol(ctx context.Context, ap *pb.Approval) (bool, string) {
	ap.Harness = r.a.Run.Harness
	if ap.Cwd == "" {
		ap.Cwd = r.cwd
	}
	if ap.Action == "shell" && hook.Pushes(ap.Detail) {
		ap.Action = "push"
	}
	return r.ask(ctx, ap)
}

// sandbox is the run's desktop, booted if needed.
func (r *run) sandbox(ctx context.Context) (*sidecar.Client, error) {
	if r.desk == nil {
		return nil, errors.New("this computer has no desktops")
	}
	if r.host && !r.desk.LentTo(r.id) {
		return nil, errors.New("the person stopped letting agents use the real screen; stop and tell them what is left")
	}
	return r.desk.Client(ctx)
}

// callTool runs one tool for an in-process harness: computer actions here, agent tools through the broker.
func (r *run) callTool(ctx context.Context, name string, input json.RawMessage) (harness.ToolResult, error) {
	if t, ok := strings.CutPrefix(name, "computer_"); ok {
		res, w, h := r.computerAct(ctx, t, input)
		if res.Error != "" {
			return harness.ToolResult{}, errors.New(res.Error)
		}
		return harness.ToolResult{Text: res.Text, Image: res.Image, Width: w, Height: h}, nil
	}
	res := r.handleSock(ctx, toolsock.Request{Op: "tool", Tool: name, Args: input})
	if res.Error != "" {
		return harness.ToolResult{}, errors.New(res.Error)
	}
	return harness.ToolResult{Text: res.Text}, nil
}

func (r *run) computerTool(ctx context.Context, action string, raw json.RawMessage) toolsock.Response {
	res, _, _ := r.computerAct(ctx, action, raw)
	return res
}

// computerAct asks policy before every computer action, for every harness: Claude Code's hook leaves the agent
// tools to this, Codex raises no approval for an MCP call, and ACP agents' own requests for these tools are allowed.
func (r *run) computerAct(ctx context.Context, action string, raw json.RawMessage) (toolsock.Response, int, int) {
	if !slices.Contains([]string{"screenshot", "click", "type", "key", "scroll"}, action) {
		return toolsock.Response{Error: "unknown computer action " + action}, 0, 0
	}
	in := map[string]any{}
	_ = json.Unmarshal(raw, &in)
	if intent, _ := in["intent"].(string); needsIntent(r.a.Run.Harness, action) && !slices.Contains(intents, intent) {
		return toolsock.Response{Error: "State the intent of this " + action + ": look, navigate, fill, send, buy or delete. Nothing was done."}, 0, 0
	}
	if err := r.waitWhileDriving(); err != nil {
		return toolsock.Response{Error: err.Error()}, 0, 0
	}
	sc, err := r.sandbox(ctx)
	if err != nil {
		return toolsock.Response{Error: err.Error()}, 0, 0
	}
	ap := computerAsk(r.a.Run.Harness, action, in, r.cwd, labelUnder(ctx, sc, action, in))
	if ok, why := r.ask(ctx, ap); !ok {
		if why == "" {
			why = "not allowed"
		}
		return toolsock.Response{Error: "Denied: " + why}, 0, 0
	}
	return r.computerDo(ctx, action, raw)
}

// settleAfter is how long the screen gets to change after an action before the agent looks.
var settleAfter = 300 * time.Millisecond

// waitWhileDriving: while you drive, the agent waits.
func (r *run) waitWhileDriving() error {
	for i := 0; r.isDriving(); i++ {
		if i > 3600 {
			return errors.New("the person is still driving the screen")
		}
		time.Sleep(500 * time.Millisecond)
	}
	return nil
}

func (r *run) computerDo(ctx context.Context, action string, raw json.RawMessage) (toolsock.Response, int, int) {
	var a struct {
		X, Y, Dy    float64
		Text, Keys  string
		Button, Why string
	}
	_ = json.Unmarshal(raw, &a)
	if err := r.waitWhileDriving(); err != nil {
		return toolsock.Response{Error: err.Error()}, 0, 0
	}
	sc, err := r.sandbox(ctx)
	if err != nil {
		return toolsock.Response{Error: err.Error()}, 0, 0
	}
	switch action {
	case "screenshot":
	case "click":
		btn := a.Button
		if btn == "" {
			btn = "left"
		}
		err = sc.Call(ctx, "click", map[string]any{"x": int(a.X), "y": int(a.Y), "button": btn}, nil)
	case "type":
		err = sc.Call(ctx, "type", map[string]any{"text": a.Text}, nil)
	case "key":
		err = sc.Call(ctx, "key", map[string]any{"keys": a.Keys}, nil)
	case "scroll":
		err = sc.Call(ctx, "scroll", map[string]any{"x": int(a.X), "y": int(a.Y), "dy": int(a.Dy)}, nil)
	default:
		return toolsock.Response{Error: "unknown computer action " + action}, 0, 0
	}
	step := &pb.Step{
		Kind: "computer", Label: stepLabel(action, a.Button, a.Text, a.Keys, int(a.X), int(a.Y), a.Dy), Why: a.Why,
		Detail: a.Text + a.Keys, X: int32(a.X), Y: int32(a.Y), Status: "done",
	}
	if err != nil {
		step.Status, step.Detail = "failed", err.Error()
		r.addStep(step)
		return toolsock.Response{Error: err.Error()}, 0, 0
	}
	time.Sleep(settleAfter)
	jpg, w, h, err := sc.Screenshot(ctx, 70, 1280)
	if err != nil {
		step.Status, step.Detail = "failed", err.Error()
		r.addStep(step)
		return toolsock.Response{Error: err.Error()}, 0, 0
	}
	txt := a.Text + a.Keys
	r.spool.Add(&pb.StreamEvent{TsMs: time.Now().UnixMilli(), Body: &pb.StreamEvent_CuStep{CuStep: &pb.CuStep{Action: action, X: int32(a.X), Y: int32(a.Y), Text: txt}}})
	step.Screenshot = jpg
	r.addStep(step)
	return toolsock.Response{Text: fmt.Sprintf("screen %dx%d after %s", w, h, action), Image: jpg}, w, h
}

// addStep records one step for the thread's steps list; the broker numbers it and keeps its screenshot.
func (r *run) addStep(st *pb.Step) {
	st.AtMs = time.Now().UnixMilli()
	r.spool.Add(&pb.StreamEvent{TsMs: st.AtMs, Body: &pb.StreamEvent_Step{Step: st}})
}

// toolStep makes a step of a finished tool call. Computer tools make theirs when they act.
func (r *run) toolStep(ev *pb.StreamEvent) {
	tc := ev.GetToolCall()
	if tc == nil || (tc.Status != "completed" && tc.Status != "failed") || tc.Tool.GetCategory() == "computer" || tc.Tool.GetTitle() == "" {
		return
	}
	r.mu.Lock()
	if r.stepped == nil {
		r.stepped = map[string]bool{}
	}
	seen := r.stepped[ev.Id]
	r.stepped[ev.Id] = true
	r.mu.Unlock()
	if seen && ev.Id != "" {
		return
	}
	status := "done"
	if tc.Status == "failed" {
		status = "failed"
	}
	r.addStep(&pb.Step{Kind: "tool", Label: tc.Tool.GetTitle(), Detail: tc.Tool.GetNative(), Status: status})
}

// stepLabel words a computer action as a short verb and object.
func stepLabel(action, button, text, keys string, x, y int, dy float64) string {
	switch action {
	case "screenshot":
		return "Look at the screen"
	case "click":
		verb := map[string]string{"right": "Right-click", "double": "Double-click"}[button]
		if verb == "" {
			verb = "Click"
		}
		return fmt.Sprintf("%s (%d, %d)", verb, x, y)
	case "type":
		if r := []rune(text); len(r) > 40 {
			text = string(r[:40]) + "\u2026"
		}
		return "Type \u201c" + text + "\u201d"
	case "key":
		return "Press " + keys
	case "scroll":
		if dy < 0 {
			return "Scroll up"
		}
		return "Scroll down"
	}
	return action
}

func (r *run) isDriving() bool { return r.desk != nil && r.desk.IsDriving() }

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// pullRequestArgs fills head (the checked-out branch) and repo (origin's owner/name) from the run's folder.
func (r *run) pullRequestArgs(raw json.RawMessage) json.RawMessage {
	args := map[string]any{}
	_ = json.Unmarshal(raw, &args)
	git := func(a ...string) string {
		out, err := exec.Command("git", append([]string{"-C", r.cwd}, a...)...).Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	}
	if v, _ := args["head"].(string); v == "" {
		args["head"] = git("rev-parse", "--abbrev-ref", "HEAD")
	}
	if v, _ := args["repo"].(string); v == "" {
		if u := git("remote", "get-url", "origin"); u != "" {
			args["repo"] = repoOfRemote(u)
		}
	}
	b, _ := json.Marshal(args)
	return b
}

// branchSecret names the first file whose lines the branch adds over its base hold what looks like a secret, as the
// reason the pull request is not opened; empty when there is none, or the diff cannot be read.
func (r *run) branchSecret(raw json.RawMessage) string {
	args := map[string]any{}
	_ = json.Unmarshal(raw, &args)
	base, _ := args["base"].(string)
	if base == "" {
		base = stategit.IntegrationBranch
	}
	git := func(a ...string) (string, error) {
		out, err := exec.Command("git", append([]string{"-C", r.cwd}, a...)...).Output()
		return string(out), err
	}
	from, err := git("merge-base", "HEAD", "origin/"+base)
	if err != nil {
		if from, err = git("merge-base", "HEAD", "origin/HEAD"); err != nil {
			return ""
		}
	}
	diff, err := git("diff", "--unified=0", "--no-color", "--no-ext-diff", strings.TrimSpace(from), "HEAD")
	if err != nil {
		return ""
	}
	sc, file := r.scanner(), ""
	for line := range strings.SplitSeq(diff, "\n") {
		if f, ok := strings.CutPrefix(line, "+++ b/"); ok {
			file = f
			continue
		}
		if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") && sc.Text([]byte(line)) {
			return file + " holds what looks like a secret, and a pull request puts it in the repository's history: " +
				"replace the value with the name of the connection that holds it, amend or rewrite the commit, push again, then open the pull request"
		}
	}
	return ""
}

// repoOfRemote turns https://host/owner/name.git or git@host:owner/name.git into owner/name.
func repoOfRemote(u string) string {
	u = strings.TrimSuffix(strings.TrimSpace(u), ".git")
	if i := strings.Index(u, "://"); i >= 0 {
		u = u[i+3:]
		if j := strings.Index(u, "/"); j >= 0 {
			u = u[j+1:]
		}
	} else if _, after, ok := strings.Cut(u, ":"); ok {
		u = after
	}
	parts := strings.Split(strings.Trim(u, "/"), "/")
	if len(parts) < 2 {
		return ""
	}
	return parts[len(parts)-2] + "/" + parts[len(parts)-1]
}

// agentTool sends one of the agent's own tool calls to the broker. The run's events ship in batches on their own
// loop, so the call first waits for the ones already spooled: what the tool posts (an output, a checklist) then
// lands after the steps that came before it, not in the middle of them.
func (r *run) agentTool(ctx context.Context, tool string, args []byte) (*pb.Response, error) {
	r.spool.Drain(2 * time.Second)
	return r.d.call(ctx, &pb.Request{Params: &pb.Request_AgentTool{AgentTool: &pb.AgentToolCall{Run: r.id, Tool: tool, ArgsJson: string(args)}}})
}

// proposeFile is file_propose: a file of the run's worktree offered for the project's files. Its base is the
// content its branch started from, so a file that moved on since is refused, never written over.
func (r *run) proposeFile(ctx context.Context, raw json.RawMessage) toolsock.Response {
	var a struct {
		Path   string `json:"path"`
		From   string `json:"from"`
		Delete bool   `json:"delete"`
	}
	_ = json.Unmarshal(raw, &a)
	rel := path.Clean(strings.TrimPrefix(strings.TrimSpace(a.Path), "./"))
	if a.Path == "" || rel == "." || rel == ".." || strings.HasPrefix(rel, "../") || path.IsAbs(rel) {
		return toolsock.Response{Error: "path is where the file goes in the project's files, e.g. notes/plan.md"}
	}
	git := func(args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, "git", append([]string{"-C", r.cwd}, args...)...).Output()
	}
	top, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		if r.files != nil {
			return toolsock.Response{Error: "your folder is not a git worktree: save the file in your project files, " + r.files.dir + ", and it is proposed when your turn ends"}
		}
		return toolsock.Response{Error: "file_propose needs a worktree of the project's repository"}
	}
	mb, err := git("merge-base", "HEAD", "origin/"+stategit.IntegrationBranch)
	if err != nil {
		return toolsock.Response{Error: "your branch has no base on origin/" + stategit.IntegrationBranch + ": fetch origin and try again"}
	}
	in := stategit.Folder + "/files/" + rel
	baseSum := "none"
	if b, err := git("show", strings.TrimSpace(string(mb))+":"+in); err == nil {
		sum := sha256.Sum256(b)
		baseSum = hex.EncodeToString(sum[:])
	} else if b, err := git("show", strings.TrimSpace(string(mb))+":"+assets.RefPath(in)); err == nil {
		// An asset: git keeps its reference file, which names its content.
		if ref, err := assets.ParseRef(b); err == nil {
			baseSum = ref.SHA256
		}
	}
	c, base, err := r.d.httpClient()
	if err != nil {
		return toolsock.Response{Error: err.Error()}
	}
	u := r.filesURL(base, rel) + "&base_sha256=" + baseSum
	var req *http.Request
	if a.Delete {
		req, _ = http.NewRequestWithContext(ctx, http.MethodDelete, u, nil)
	} else {
		root := strings.TrimSpace(string(top))
		local := filepath.Join(root, filepath.FromSlash(in))
		if a.From != "" {
			local = filepath.Join(r.cwd, filepath.FromSlash(a.From))
		}
		resolved, err := filepath.EvalSymlinks(local)
		if rr, rerr := filepath.EvalSymlinks(root); err == nil && (rerr != nil || !insideDir(rr, resolved)) {
			return toolsock.Response{Error: "from is a file of your worktree"}
		}
		info, err := os.Stat(resolved)
		switch {
		case err != nil || !info.Mode().IsRegular():
			return toolsock.Response{Error: "no file at " + local + ": write it there, or pass delete to propose removing it"}
		case info.Size() > filesMax:
			return toolsock.Response{Error: "a project file is at most 25 MB"}
		case r.scanner().File(resolved, rel):
			return toolsock.Response{Error: local + " holds what looks like a secret: put the name of the connection that holds it instead"}
		}
		f, err := os.Open(resolved)
		if err != nil {
			return toolsock.Response{Error: err.Error()}
		}
		defer func() { _ = f.Close() }()
		req, _ = http.NewRequestWithContext(ctx, http.MethodPut, u, f)
		req.Header.Set("Content-Type", "application/octet-stream")
	}
	res, err := c.Do(req)
	if err != nil {
		return toolsock.Response{Error: "the project's files did not answer: " + err.Error()}
	}
	defer func() { _ = res.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	switch {
	case res.StatusCode == http.StatusNoContent:
		return toolsock.Response{Text: `{"path":` + strconv.Quote(rel) + `,"delete":true,"proposed":true}`}
	case res.StatusCode != http.StatusOK:
		return toolsock.Response{Error: strings.TrimSpace(string(body))}
	}
	var out map[string]any
	if json.Unmarshal(body, &out) == nil && out["proposed"] != true {
		out["note"] = "the project already has this version: nothing to propose"
		body, _ = json.Marshal(out)
	}
	return toolsock.Response{Text: string(body)}
}
