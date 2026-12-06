package runner

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/toolsock"
	"example.com/app/services/internal/daemon/checkpoint"
	"example.com/app/services/internal/daemon/egress"
	"example.com/app/services/internal/daemon/mcp"
	"example.com/app/services/internal/harness"
	"example.com/app/services/internal/harness/adapters/codex"
)

func (r *run) start(ctx context.Context) error {
	cwd, err := r.workdir()
	if err != nil {
		return err
	}
	r.cwd = cwd
	r.files = r.projectFiles()
	r.syncDown(ctx)
	env := map[string]string{}
	res, err := r.d.call(ctx, &pb.Request{Params: &pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{Run: r.id, Kinds: []string{"model"}}}})
	if err != nil {
		return err
	}
	if l := res.GetLease(); l != nil {
		for k, v := range l.Env {
			env[k] = v
			r.known = append(r.known, []byte(v))
		}
		r.login = l.Login
		r.keyHelper = l.KeyHelper
		r.takeShared(l)
	}
	if r.login != "api_key" {
		r.login = "subscription"
	}
	// Every connection the run makes goes through its egress proxy; hosts off the allowlist wait in the Inbox.
	// Where bubblewrap works, an agent's process gets its own network namespace whose only way out is the proxy, so
	// a tool that ignores HTTPS_PROXY cannot connect directly. The built-in computer-use agent runs inside the daemon.
	var sandbox []string
	proxySock := ""
	jail := r.a.Run.Harness != "computer-use" && r.a.Run.Harness != "script" && SandboxBin() != ""
	if r.a.Sandbox && SandboxBin() == "" {
		return errors.New("this computer cannot run scripts in a sandbox (bubblewrap is missing or blocked)")
	}
	if r.a.Sandbox || jail {
		proxySock = filepath.Join(os.TempDir(), "ae-"+r.id+".sock")
		_ = os.Remove(proxySock)
	}
	r.egress, err = egress.Start(r.decideHost, proxySock)
	if err != nil {
		return err
	}
	proxyEnv := r.egress.Env()
	switch {
	case r.a.Sandbox:
		sandbox = r.sandboxPrefix(cwd, proxySock)
		proxyEnv = egress.EnvFor("http://" + bridgeAddr)
	case jail:
		sandbox = r.netPrefix(proxySock)
		proxyEnv = egress.EnvFor("http://" + bridgeAddr)
	}
	maps.Copy(env, proxyEnv)
	sock := filepath.Join(os.TempDir(), "ad-"+r.id+".sock")
	if !r.a.Sandbox {
		// git asks this daemon for credentials, and the daemon asks the broker: a short-lived token for the task's
		// repositories only. Helpers from the user's own git config are cleared first.
		maps.Copy(env, map[string]string{
			"GIT_CONFIG_COUNT": "3",
			"GIT_CONFIG_KEY_0": "credential.helper", "GIT_CONFIG_VALUE_0": "",
			"GIT_CONFIG_KEY_1": "credential.helper", "GIT_CONFIG_VALUE_1": "!" + shellQuote(r.d.cfg.Self) + " git-credential --sock " + shellQuote(sock),
			"GIT_CONFIG_KEY_2": "credential.useHttpPath", "GIT_CONFIG_VALUE_2": "true",
			"GIT_TERMINAL_PROMPT": "0",
		})
	}
	r.mu.Lock()
	r.env = env
	r.mu.Unlock()
	r.sock, err = toolsock.Listen(ctx, sock, r.handleSock)
	if err != nil {
		return err
	}
	r.startFromBase(ctx)
	a, err := harness.Get(r.a.Run.Harness)
	if err != nil {
		return err
	}
	sys := fmt.Sprintf(workerBrief, r.a.Thread.Title, r.a.Thread.Goal)
	if r.a.ProjectInstructions != "" {
		sys += "\n\nProject instructions:\n" + r.a.ProjectInstructions
	}
	if r.a.Run.Harness != "script" {
		// The project's shared memory and what is happening now, the same text on every harness.
		if res, err := r.d.call(ctx, &pb.Request{Params: &pb.Request_AgentTool{AgentTool: &pb.AgentToolCall{Run: r.id, Tool: "memory_brief"}}}); err == nil {
			if b := res.GetAgentToolResult().GetResultJson(); b != "" {
				sys += "\n\n" + b
			}
		}
	}
	if r.files != nil {
		sys += "\n\nProject files: " + r.files.dir + " (also $PROJECT_FILES). One folder the whole project shares: README.md maps it, " +
			"memory/ is project memory (read-only), uploads/ holds what the person sent. Search it with rg or grep. What you change there " +
			"reaches every thread when your turn ends; never put secrets in it."
	}
	if r.host {
		sys += "\n\nYou drive this computer's real screen, the person's own desktop, through the computer_* tools. Take a screenshot first, then act. " +
			"It is their session: leave their windows, files and sign-ins as they are. The person may take over the screen; wait when told so."
		r.desk.Boot()
	} else if r.computer && r.desk != nil {
		sys += "\n\nYou drive a computer through the computer_* tools. Take a screenshot first, then act. The person may take over the screen; wait when told so."
		r.desk.Boot()
	} else if r.desk != nil {
		sys += "\n\nYou also have a desktop of your own (a Linux sandbox with a browser) through the computer_* tools; it starts at your first call, so use it only when the work needs a screen."
	}
	mcpArgs := []string{"mcp", "--sock", sock}
	if r.desk != nil {
		mcpArgs = append(mcpArgs, "--computer")
	}
	prompt := r.a.Prompt
	if r.restoreErr != "" {
		prompt = "Note: the work from the last computer could not be restored (" + r.restoreErr + "), so this folder starts " +
			"from the base branch. Redo what the checklist and summary below say was done.\n\n" + prompt
	}
	spec := harness.Spec{
		Binary: r.d.cfg.HarnessBins[r.a.Run.Harness], Cwd: cwd, Model: r.a.Run.Model, Prompt: prompt, Resume: r.a.ResumeSession,
		SystemPrompt: sys, Env: env,
		MCP:         &harness.MCPServer{Name: "agent", Command: r.d.cfg.Self, Args: mcpArgs},
		HookCommand: []string{r.d.cfg.Self, "hook", "--sock", sock},
		Ask:         r.askInProtocol,
		Timeout:     time.Duration(r.a.TimeoutS) * time.Second,
		Sandbox:     sandbox,
	}
	if r.a.Run.Harness == "computer-use" {
		// The daemon's own agent: the screen through the same calls Claude Code's computer tools use.
		for _, t := range mcp.AgentTools(false) {
			spec.Tools = append(spec.Tools, harness.ToolDef{Name: t.Name, Description: t.Description, Schema: t.Schema})
		}
		spec.Call = r.callTool
		spec.SystemPrompt += "\n\nYou drive the computer with the computer tools. Take a screenshot first, then act."
		if u := os.Getenv("ANTHROPIC_BASE_URL"); u != "" {
			env["ANTHROPIC_BASE_URL"] = u
		}
	}
	if r.keyHelper {
		spec.APIKeyHelper = []string{r.d.cfg.Self, "api-key", "--sock", sock}
		env["CLAUDE_CODE_API_KEY_HELPER_TTL_MS"] = "300000"
	}
	if r.waitLogin != "" {
		if err := r.awaitShared(ctx); err != nil {
			r.sock.Close()
			return err
		}
	}
	// What the shared sign-in gives the process itself (Claude Code's token), unless the run is on a key.
	if r.login == "subscription" {
		maps.Copy(env, r.shared.GetEnv())
	}
	if ownHome(env, r.keyHelper) {
		spec.HomeDir = r.d.home(r.a.Run.Harness)
		_ = os.MkdirAll(spec.HomeDir, 0o700)
	}
	if r.a.Run.Harness == "claude-code" && spec.Resume != "" {
		to := spec.HomeDir
		if to == "" {
			to = machineClaudeDir()
		}
		carryClaudeSession(to, []string{r.d.home("claude-code"), machineClaudeDir()}, cwd, spec.Resume)
	}
	// Set after the home choice above: it is not a login, so it must not move the run into an isolated home.
	if r.a.Run.Harness == "claude-code" {
		// One memory for the project, in the broker: Claude Code's own per-machine memory stays off.
		env["CLAUDE_CODE_DISABLE_AUTO_MEMORY"] = "1"
	}
	if r.files != nil {
		env["PROJECT_FILES"] = r.files.dir
	}
	switch r.a.Run.Harness {
	case "codex":
		spec.HomeDir = r.d.codexHome()
		if t := r.shared.GetToken(); t.GetAccessToken() != "" && env[codex.KeyEnv] == "" {
			// The shared sign-in, in memory only: this computer's own Codex sign-in is not used or touched.
			spec.HomeDir = r.d.home(sharedHome("codex"))
			spec.ChatGPT = &harness.ChatGPTTokens{Access: t.AccessToken, Account: t.AccountId, Plan: t.Plan}
			spec.RefreshChatGPT = r.refreshChatGPT
		} else if env[codex.KeyEnv] != "" {
			spec.HomeDir = r.d.home("codex-key")
		} else if err := r.ensureLogin(ctx, r.d.codexSigner()); err != nil {
			r.sock.Close()
			return err
		}
	case "gemini-cli":
		spec.HomeDir = r.d.home("gemini-cli")
	case "grok-build":
		spec.HomeDir = r.d.home("grok-build")
		if r.shared.GetFile() != "" && env["XAI_API_KEY"] == "" {
			spec.HomeDir = r.d.home(sharedHome("grok-build"))
			if err := r.writeShared(sharedPath(r.d, "grok-build")); err != nil {
				r.sock.Close()
				return err
			}
		} else if env["XAI_API_KEY"] == "" {
			if err := r.ensureLogin(ctx, r.d.grokSigner()); err != nil {
				r.sock.Close()
				return err
			}
		}
	case "opencode":
		spec.HomeDir = r.d.home("opencode")
		if provider, _, _ := strings.Cut(r.a.Run.Model, "/"); provider == "openai" && r.login == "subscription" && r.shared.GetFile() != "" {
			spec.HomeDir = r.d.home(sharedHome("opencode"))
			if err := r.writeShared(sharedPath(r.d, "opencode")); err != nil {
				r.sock.Close()
				return err
			}
		} else if provider == "openai" && r.login == "subscription" {
			if err := r.openCodeChatGPT(ctx, env); err != nil {
				r.sock.Close()
				return err
			}
		}
	}
	p, err := a.Start(context.WithoutCancel(ctx), spec)
	if err != nil {
		r.sock.Close()
		return err
	}
	r.mu.Lock()
	r.proc = p
	early := r.early
	r.early = nil
	r.mu.Unlock()
	for _, text := range early {
		_ = p.Send(context.Background(), text)
	}
	go r.pump(context.WithoutCancel(ctx))
	go r.send(context.WithoutCancel(ctx))
	return nil
}

// workdir: a git worktree of the named repo per thread, or a plain folder per thread. A thread that comes from
// another computer gets its work restored from the checkpoint first.
func (r *run) workdir() (string, error) {
	base := filepath.Join(r.d.cfg.WorkDir, r.a.Thread.Id)
	repo := r.a.Thread.GetNeeds().GetRepo()
	src, hasRepo := r.d.cfg.Repos[repo]
	hasRepo = hasRepo && repo != ""
	if hasRepo {
		if _, err := os.Stat(filepath.Join(src, ".git")); err != nil {
			return src, nil //nolint:nilerr // not a git checkout: work in the folder itself
		}
	}
	if r.a.Checkpoint != nil && r.a.Run.Harness != "script" {
		_ = os.MkdirAll(filepath.Dir(base), 0o700)
		r.restoreErr = r.restore(base)
		return base, nil
	}
	if !hasRepo {
		return base, os.MkdirAll(base, 0o700)
	}
	if _, err := os.Stat(filepath.Join(base, ".git")); err == nil {
		return base, nil
	}
	_ = os.MkdirAll(filepath.Dir(base), 0o700)
	out, err := exec.Command("git", "-C", src, "worktree", "add", "-B", "thread/"+r.a.Thread.Id, base).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git worktree: %s", strings.TrimSpace(string(out)))
	}
	if head, err := exec.Command("git", "-C", base, "rev-parse", "HEAD").Output(); err == nil {
		_ = os.WriteFile(checkpoint.BaseFile(base), head, 0o600)
	}
	r.fresh = true
	return base, nil
}
