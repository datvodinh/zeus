package runner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/checkpoint"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/adapters"
	"example.com/app/worker/daemon/mcp"
)

func (r *run) start(ctx context.Context) error {
	cwd, err := r.workdir(ctx)
	if err != nil {
		return err
	}
	defer r.making.Leave()
	r.cwd = cwd
	r.files = r.projectFiles()
	r.syncDown(ctx)
	// The lease is the secrets the thread named for outside systems. The agent's own sign-in or key is this
	// computer's (signIn below): a leased secret never takes the place of a model key variable.
	lease, given, err := r.lease(ctx)
	if err != nil {
		return err
	}
	r.login = "subscription"
	named := r.a.Thread.GetNeeds().GetSecrets()
	values, keys := given.Names()
	// A script is the command itself, so it keeps its values in its environment.
	file := r.a.Run.Harness != "script" && (len(values) > 0 || len(named) > 0)
	if err := r.open(ctx, given, file); err != nil {
		return err
	}
	env := r.doors.Env()
	if err := r.startFromBase(ctx); err != nil {
		return err
	}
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
	if b := connectionBrief(lease); b != "" {
		sys += "\n\n" + b
	}
	if len(keys) > 0 {
		sys += "\n\n" + keyBrief(keys)
	}
	if file {
		sys += "\n\n" + fileBrief(r.doors.File(), named, values)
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
	prompt := r.a.Prompt
	if r.restoreErr != "" {
		prompt = "Note: the work from the last computer could not be restored (" + r.restoreErr + "), so this folder starts " +
			"from the base branch. Redo what the checklist and summary below say was done.\n\n" + prompt
	}
	spec := harness.Spec{
		Binary: r.d.cfg.HarnessBins[r.a.Run.Harness], Cwd: cwd, Model: r.a.Run.Model, Prompt: prompt, Resume: r.a.ResumeSession,
		SystemPrompt: sys, Env: env, Timeout: time.Duration(r.a.TimeoutS) * time.Second,
	}
	r.doors.Give(&spec, r.desk != nil)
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
		return err
	}
	p, err := a.Start(context.WithoutCancel(ctx), spec)
	if err != nil {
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
	if file {
		r.askConnectors(context.WithoutCancel(ctx), named)
		go r.renew(context.WithoutCancel(ctx), given.Until)
	}
	go r.pump(context.WithoutCancel(ctx))
	go r.send(context.WithoutCancel(ctx))
	return nil
}

// workdir: a git worktree of the named repo per thread, or a plain folder per thread. A thread that comes from
// another computer gets its work restored from the checkpoint first, unless an earlier run did that here: the work
// since then is in no checkpoint yet. A new worktree is whole after startFromBase.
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
	if ck := r.a.Checkpoint; ck != nil && r.a.Run.Harness != "script" && !checkpoint.Holds(base, ck.Id) {
		_ = os.MkdirAll(filepath.Dir(base), 0o700)
		r.restoreErr, err = r.restore(base)
		if err != nil {
			return "", err
		}
		keepArtifactsOut(base)
		return base, nil
	}
	if !hasRepo {
		return base, os.MkdirAll(base, 0o700)
	}
	r.making, err = checkpoint.Make(base, src, r.a.Thread.Id, start)
	if err != nil {
		return "", err
	}
	keepArtifactsOut(base)
	return base, nil
}
