package runner

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
	"example.com/app/worker/daemon/checkpoint"
	"example.com/app/worker/daemon/egress"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/adapters"
	"example.com/app/worker/daemon/mcp"
	"example.com/app/worker/daemon/pushgate"
)

func (r *run) start(ctx context.Context) error {
	cwd, err := r.workdir(ctx)
	if err != nil {
		return err
	}
	r.cwd = cwd
	r.files = r.projectFiles()
	r.syncDown(ctx)
	env := map[string]string{}
	// The lease is the secrets the thread named for outside systems. The agent's own sign-in or key is this
	// computer's (signIn below): a leased secret never takes the place of a model key variable.
	res, err := r.d.call(ctx, &pb.Request{Params: &pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{Run: r.id}}})
	if err != nil {
		return err
	}
	for k, v := range leased(res.GetLease().GetEnv(), r.a.Run.Harness) {
		env[k] = v
		r.known = append(r.known, []byte(v))
	}
	keys := takeKeys(env)
	fileBrief := ""
	named := r.a.Thread.GetNeeds().GetSecrets()
	// A script is the command itself, so it keeps its values in its environment.
	if r.a.Run.Harness != "script" && (len(env) > 0 || len(named) > 0) {
		if fileBrief, err = r.putFile(env, res.GetLease().GetExpiresMs(), named); err != nil {
			return err
		}
	}
	connBrief := connectionBrief(res.GetLease())
	r.login = "subscription"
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
	r.egress.Pass(seam.PushGate, &pushgate.Forwarder{Broker: r.d.httpClient})
	keyBrief := ""
	if len(keys) > 0 {
		if keyBrief, err = r.startAgent(env, keys); err != nil {
			return err
		}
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
	// The run's scripts reach its artifact tools the way its agent does: "$DAEMON_BIN" artifact ...
	env["DAEMON_SOCK"], env["DAEMON_BIN"] = sock, r.d.cfg.Self
	if !r.a.Sandbox {
		// git asks this daemon for credentials, and the daemon asks the broker: a short-lived token that reads the
		// task's repositories, and a permit for a push, which goes to the broker's gate through the egress proxy.
		// Helpers from the user's own git config are cleared first.
		maps.Copy(env, map[string]string{
			"GIT_CONFIG_KEY_0": "credential.helper", "GIT_CONFIG_VALUE_0": "",
			"GIT_CONFIG_KEY_1": "credential.helper", "GIT_CONFIG_VALUE_1": "!" + shellQuote(r.d.cfg.Self) + " git-credential --sock " + shellQuote(sock),
			"GIT_CONFIG_KEY_2": "credential.useHttpPath", "GIT_CONFIG_VALUE_2": "true",
			"GIT_TERMINAL_PROMPT": "0",
		})
		n := 3
		for _, kv := range pushgate.GitConfig() {
			env[fmt.Sprintf("GIT_CONFIG_KEY_%d", n)], env[fmt.Sprintf("GIT_CONFIG_VALUE_%d", n)] = kv[0], kv[1]
			n++
		}
		env["GIT_CONFIG_COUNT"] = strconv.Itoa(n)
	}
	r.mu.Lock()
	r.env = env
	r.mu.Unlock()
	// A run outlives the connection it was assigned on: a hook or tool call made later goes out on the next one.
	r.sock, err = toolsock.Listen(context.WithoutCancel(ctx), sock, r.handleSock)
	if err != nil {
		return err
	}
	r.startFromBase(ctx)
	a, err := adapters.Get(r.a.Run.Harness)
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
	if connBrief != "" {
		sys += "\n\n" + connBrief
	}
	if keyBrief != "" {
		sys += "\n\n" + keyBrief
	}
	if fileBrief != "" {
		sys += "\n\n" + fileBrief
	}
	if r.files != nil {
		sys += "\n\nProject files: " + r.files.dir + " (also $PROJECT_FILES). One folder the whole project shares: README.md maps it, " +
			"memory/ is project memory (read-only), uploads/ holds what the person sent. Search it with rg or grep for what others wrote. " +
			"What you change there is proposed when your turn ends: the coordinator accepts or rejects it, and until then only this " +
			"thread sees it. A change made from an older version than the project has by then is not written over it."
	}
	if r.assets != "" {
		sys += "\n\nProject assets: " + r.assets + " (also $PROJECT_ASSETS), the project's folder in its bucket, read only and shared by " +
			"every thread at once, missing until the project has an asset. Binaries, files of 5 MB or more and text holding a secret you cannot redact belong there. A text file " +
			"for the project's files goes in your worktree under .zeus/files/ and reaches the others through file_propose, never your " +
			"pull request, which cannot carry .zeus/."
		if r.staging != "" {
			sys += " To add or change an asset, write it at the same path under " + r.staging + " (also $PROJECT_STAGING): it is " +
				"proposed when your turn ends, and once the coordinator accepts it, it is in the bucket folder and in Files, with a " +
				"reference file committed to the project's .zeus/files/. To remove one, use file_propose with delete."
		}
	}
	if r.host {
		sys += "\n\nYou drive this computer's real screen, the person's own desktop, through the computer_* tools. Take a screenshot first, then act. " +
			"It is their session: leave their windows, files and sign-ins as they are. The person may take over the screen; wait when told so."
		r.desk.Boot()
	} else if r.computer && r.desk != nil {
		sys += "\n\nYou drive a computer through the computer_* tools. Take a screenshot first, then act. The person can watch the screen but never drives it."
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
	if r.files != nil {
		env["PROJECT_FILES"] = r.files.dir
	}
	if r.assets != "" {
		env["PROJECT_ASSETS"] = r.assets
	}
	if r.staging != "" {
		env["PROJECT_STAGING"] = r.staging
	}
	if err := r.signIn(ctx, env, &spec); err != nil {
		r.sock.Close()
		return err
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
	if r.envFile != "" {
		r.askConnectors(context.WithoutCancel(ctx), named)
	}
	go r.pump(context.WithoutCancel(ctx))
	go r.send(context.WithoutCancel(ctx))
	return nil
}

// workdir: a git worktree of the named repo per thread, or a plain folder per thread. A thread that comes from
// another computer gets its work restored from the checkpoint first.
func (r *run) workdir(ctx context.Context) (string, error) {
	base := filepath.Join(r.d.cfg.WorkDir, r.a.Thread.Id)
	src, start, err := r.source(ctx)
	if err != nil {
		return "", err
	}
	r.src = src
	hasRepo := src != ""
	if hasRepo {
		if _, err := os.Stat(filepath.Join(src, ".git")); err != nil {
			return src, nil //nolint:nilerr // not a git checkout: work in the folder itself
		}
	}
	if r.a.Checkpoint != nil && r.a.Run.Harness != "script" {
		_ = os.MkdirAll(filepath.Dir(base), 0o700)
		r.restoreErr = r.restore(base)
		keepArtifactsOut(base)
		return base, nil
	}
	if !hasRepo {
		return base, os.MkdirAll(base, 0o700)
	}
	if _, err := os.Stat(filepath.Join(base, ".git")); err == nil {
		keepArtifactsOut(base)
		return base, nil
	}
	_ = os.MkdirAll(filepath.Dir(base), 0o700)
	args := []string{"-C", src, "worktree", "add", "-B", "thread/" + r.a.Thread.Id, base}
	if start != "" {
		args = append(args, start)
	}
	out, err := exec.Command("git", args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git worktree: %s", strings.TrimSpace(string(out)))
	}
	if head, err := exec.Command("git", "-C", base, "rev-parse", "HEAD").Output(); err == nil {
		_ = os.WriteFile(checkpoint.BaseFile(base), head, 0o600)
	}
	r.fresh = true
	keepArtifactsOut(base)
	return base, nil
}
