package workplace

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	"example.com/app/project/steps"
	"example.com/app/shared/common/stategit"
	"example.com/app/shared/common/toolsock"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/sidecar"
)

// Call is one of our tools as an agent's journal has it, in Line. The broker carries it out once, however often it is
// asked, and says again what came of it. Old: a daemon before this one may have begun it. The zero Call is in no journal.
type Call struct {
	ID   string
	Line uint64
	Old  bool
}

// ErrNobody is what Carry returns when nobody waits any more for what a call came to.
var ErrNobody = errors.New("nobody waits for this call")

// Tool runs one of the agent's own tools: here, or at the broker.
func (p *Place) Tool(ctx context.Context, name string, args json.RawMessage) toolsock.Response {
	// What was begun is done, also when the program that asked is gone.
	res, err := p.Carry(context.WithoutCancel(ctx), Call{}, name, args)
	if err != nil {
		return toolsock.Response{Error: err.Error()}
	}
	return res
}

// once are tools that are done here, or with nothing that says whether it was done before.
var once = []string{"computer_click", "computer_type", "computer_key", "computer_scroll", "artifact_publish", "artifact_reply"}

// Carry is Tool for a call that is in a journal. When ctx ends it is given up, and whoever has the journal then asks for
// it again.
func (p *Place) Carry(ctx context.Context, c Call, name string, args json.RawMessage) (toolsock.Response, error) {
	if c.Old && slices.Contains(once, name) {
		return toolsock.Response{Error: "Nobody knows whether this was done, since the app on this computer was started again meanwhile. Look before you do it again."}, nil
	}
	res, err := p.carry(ctx, c, name, args)
	if err == nil {
		err = ctx.Err()
	}
	return res, err
}

func (p *Place) carry(ctx context.Context, c Call, name string, args json.RawMessage) (toolsock.Response, error) {
	if p.coordinates() {
		return p.agentTool(ctx, c, name, args)
	}
	if t, ok := strings.CutPrefix(name, "computer_"); ok {
		res, _, _ := p.computerAct(ctx, c, t, args)
		return res, nil
	}
	if name == "file_propose" {
		return p.proposeFile(ctx, args), nil
	}
	if res, ok := p.artifactTool(ctx, name, args); ok {
		return res, nil
	}
	if name == "open_pull_request" {
		args = p.pullRequestArgs(args)
		if why := p.branchSecret(args); why != "" {
			return toolsock.Response{Error: why}, nil
		}
	}
	return p.agentTool(ctx, c, name, args)
}

// Credential asks the broker for what git needs at one place, as this agent.
func (p *Place) Credential(ctx context.Context, g *pb.GitCredentialGet) (*pb.GitCredential, error) {
	g.Run = p.id
	res, err := p.d.call(ctx, &pb.Request{Params: &pb.Request_GitCredentialGet{GitCredentialGet: g}})
	if err != nil {
		return nil, err
	}
	return res.GetGitCredential(), nil
}

// Allow asks the broker, which asks the person where its policy says so.
func (p *Place) Allow(ctx context.Context, ap *pb.Approval) (bool, string) {
	return p.AllowAs(ctx, "", ap)
}

// AllowAs is Allow for a question with an id of its own: asked again, it is the same one, and has the answer it had.
func (p *Place) AllowAs(ctx context.Context, id string, ap *pb.Approval) (bool, string) {
	res, err := p.insist(ctx, id, &pb.Request{Params: &pb.Request_ApprovalAsk{ApprovalAsk: &pb.ApprovalAsk{Run: p.id, Approval: ap, Call: id}}})
	if err != nil {
		return false, "Could not reach the approval service: " + err.Error()
	}
	dec := res.GetApprovalDecision()
	return dec.GetDecision() == "allow", dec.GetReason()
}

// patience is how long the broker is asked again for what has an id while the project's side is away.
const patience = 2 * time.Minute

// insist is call for what has an id: it is done once, so it can be asked again when nobody knows whether it arrived.
func (p *Place) insist(ctx context.Context, id string, req *pb.Request) (*pb.Response, error) {
	end := time.Now().Add(patience)
	for wait := time.Second / 4; ; wait = min(2*wait, 10*time.Second) {
		res, err := p.d.call(ctx, req)
		we, _ := errors.AsType[*wire.Error](err)
		if id == "" || we == nil || we.Code != "unavailable" && we.Code != "internal" || time.Now().After(end) {
			return res, err
		}
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// sandbox is the agent's desktop, booted if needed.
func (p *Place) sandbox(ctx context.Context) (*sidecar.Client, error) {
	if p.desk == nil {
		return nil, errors.New("this computer has no desktops")
	}
	if p.host && !p.desk.LentTo(p.id) {
		return nil, errors.New("the person stopped letting agents use the real screen; stop and tell them what is left")
	}
	return p.desk.Client(ctx)
}

// CallTool runs one tool for the agent that has no tool server: computer actions here, agent tools through the broker.
func (p *Place) CallTool(ctx context.Context, name string, input json.RawMessage) (harness.ToolResult, error) {
	if t, ok := strings.CutPrefix(name, "computer_"); ok {
		res, w, h := p.computerAct(ctx, Call{}, t, input)
		if res.Error != "" {
			return harness.ToolResult{}, errors.New(res.Error)
		}
		return harness.ToolResult{Text: res.Text, Image: res.Image, Width: w, Height: h}, nil
	}
	res := p.Tool(ctx, name, input)
	if res.Error != "" {
		return harness.ToolResult{}, errors.New(res.Error)
	}
	return harness.ToolResult{Text: res.Text}, nil
}

// computerAct asks policy before every computer action, for every harness: Claude Code's hook leaves the agent
// tools to this, Codex raises no approval for an MCP call, and ACP agents' own requests for these tools are allowed.
func (p *Place) computerAct(ctx context.Context, c Call, action string, raw json.RawMessage) (toolsock.Response, int, int) {
	if !slices.Contains([]string{"screenshot", "click", "type", "key", "scroll"}, action) {
		return toolsock.Response{Error: "unknown computer action " + action}, 0, 0
	}
	in := map[string]any{}
	_ = json.Unmarshal(raw, &in)
	if intent, _ := in["intent"].(string); needsIntent(p.a.Run.Harness, action) && !slices.Contains(intents, intent) {
		return toolsock.Response{Error: "State the intent of this " + action + ": look, navigate, fill, send, buy or delete. Nothing was done."}, 0, 0
	}
	if err := p.waitWhileDriving(ctx); err != nil {
		return toolsock.Response{Error: err.Error()}, 0, 0
	}
	sc, err := p.sandbox(ctx)
	if err != nil {
		return toolsock.Response{Error: err.Error()}, 0, 0
	}
	ap := computerAsk(p.a.Run.Harness, action, in, p.cwd, labelUnder(ctx, sc, action, in))
	if ok, why := p.AllowAs(ctx, c.ID, ap); !ok {
		if why == "" {
			why = "not allowed"
		}
		return toolsock.Response{Error: "Denied: " + why}, 0, 0
	}
	return p.computerDo(ctx, action, raw)
}

// settleAfter is how long the screen gets to change after an action before the agent looks.
var settleAfter = 300 * time.Millisecond

// waitWhileDriving: while you drive, the agent waits.
func (p *Place) waitWhileDriving(ctx context.Context) error {
	for i := 0; p.isDriving(); i++ {
		if i > 3600 {
			return errors.New("the person is still driving the screen")
		}
		select {
		case <-time.After(500 * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func (p *Place) computerDo(ctx context.Context, action string, raw json.RawMessage) (toolsock.Response, int, int) {
	var a struct {
		X, Y, Dy    float64
		Text, Keys  string
		Button, Why string
	}
	_ = json.Unmarshal(raw, &a)
	if err := p.waitWhileDriving(ctx); err != nil {
		return toolsock.Response{Error: err.Error()}, 0, 0
	}
	sc, err := p.sandbox(ctx)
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
	typed := p.hidden(a.Text) // before the label cuts it
	step := &pb.Step{
		Kind: "computer", Label: stepLabel(action, a.Button, typed, a.Keys, int(a.X), int(a.Y), a.Dy), Why: a.Why,
		Detail: typed + a.Keys, X: int32(a.X), Y: int32(a.Y), Status: "done",
	}
	if err != nil {
		step.Status, step.Detail = "failed", err.Error()
		p.tell(steps.Event(step))
		return toolsock.Response{Error: err.Error()}, 0, 0
	}
	time.Sleep(settleAfter)
	jpg, w, h, err := sc.Screenshot(ctx, 70, 1280)
	if err != nil {
		step.Status, step.Detail = "failed", err.Error()
		p.tell(steps.Event(step))
		return toolsock.Response{Error: err.Error()}, 0, 0
	}
	p.tell(&pb.StreamEvent{TsMs: time.Now().UnixMilli(), Body: &pb.StreamEvent_CuStep{CuStep: &pb.CuStep{Action: action, X: int32(a.X), Y: int32(a.Y), Text: typed + a.Keys}}})
	step.Screenshot = jpg
	p.tell(steps.Event(step))
	return toolsock.Response{Text: fmt.Sprintf("screen %dx%d after %s", w, h, action), Image: jpg}, w, h
}

func (p *Place) isDriving() bool { return p.desk != nil && p.desk.IsDriving() }

// pullRequestArgs fills head (the checked-out branch) and repo (origin's owner/name) from the agent's folder.
func (p *Place) pullRequestArgs(raw json.RawMessage) json.RawMessage {
	args := map[string]any{}
	_ = json.Unmarshal(raw, &args)
	git := func(a ...string) string {
		out, err := exec.Command("git", append([]string{"-C", p.cwd}, a...)...).Output()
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
func (p *Place) branchSecret(raw json.RawMessage) string {
	args := map[string]any{}
	_ = json.Unmarshal(raw, &args)
	base, _ := args["base"].(string)
	if base == "" {
		base = stategit.IntegrationBranch
	}
	git := func(a ...string) (string, error) {
		out, err := exec.Command("git", append([]string{"-C", p.cwd}, a...)...).Output()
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
	sc, file := p.scanner(), ""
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

// agentTool sends one of the agent's own tool calls to the broker. The agent's events ship in batches on their own, so
// the call waits for the ones that are there, here or by its line there: what the tool posts (an output, a checklist)
// then lands after the steps that came before it, not in the middle of them.
func (p *Place) agentTool(ctx context.Context, c Call, tool string, args []byte) (toolsock.Response, error) {
	if c.ID == "" {
		p.stream.Settle()
	}
	res, err := p.insist(ctx, c.ID, &pb.Request{Params: &pb.Request_AgentTool{AgentTool: &pb.AgentToolCall{
		Run: p.id, Tool: tool, ArgsJson: string(args), Call: c.ID, Line: c.Line,
	}}})
	if we, ok := errors.AsType[*wire.Error](err); ok && we.Code == "conflict" && c.ID != "" {
		return toolsock.Response{}, ErrNobody
	}
	if err != nil {
		return toolsock.Response{Error: err.Error()}, nil //nolint:nilerr // the agent reads it
	}
	r := res.GetAgentToolResult()
	return toolsock.Response{Text: r.GetResultJson(), Error: r.GetRefused()}, nil
}

// proposeFile is file_propose: a file of the agent's worktree offered for the project's files. Its base is the
// content its branch started from, so a file that moved on since is refused, never written over.
func (p *Place) proposeFile(ctx context.Context, raw json.RawMessage) toolsock.Response {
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
		return exec.CommandContext(ctx, "git", append([]string{"-C", p.cwd}, args...)...).Output()
	}
	top, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		if p.files != nil {
			return toolsock.Response{Error: "your folder is not a git worktree: save the file in your project files, " + p.files.dir + ", and it is proposed when your turn ends"}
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
	c, base, err := p.d.httpClient()
	if err != nil {
		return toolsock.Response{Error: err.Error()}
	}
	u := p.filesURL(base, rel) + "&base_sha256=" + baseSum
	var req *http.Request
	if a.Delete {
		req, _ = http.NewRequestWithContext(ctx, http.MethodDelete, u, nil)
	} else {
		root := strings.TrimSpace(string(top))
		local := filepath.Join(root, filepath.FromSlash(in))
		if a.From != "" {
			local = filepath.Join(p.cwd, filepath.FromSlash(a.From))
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
		case p.scanner().File(resolved, rel):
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
