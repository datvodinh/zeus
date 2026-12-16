package threads

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"example.com/app/project/agents"
	"example.com/app/project/placement"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/stategit"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Place finds a computer for a thread and assigns a run, or pauses the thread with the reason and the fix.
//
// A thread has one active run: Place does nothing while one exists, and the runs_one_active index refuses a second
// one from a caller that raced past the check.
func (s *Hub) Place(ctx context.Context, t store.Thread, avoid []string, resumePrompt string) {
	s.place(ctx, t, avoid, resumePrompt)
}

// place is Place; it says true when it did nothing because the thread already has a run, which then does not carry
// resumePrompt.
func (s *Hub) place(ctx context.Context, t store.Thread, avoid []string, resumePrompt string) (taken bool) {
	if _, err := s.q.ActiveRunForThread(ctx, t.ID); err == nil {
		return true
	}
	needs := NeedsFromJSON(t.Needs)
	cands, err := s.candidates(ctx)
	if err != nil {
		s.logger.Error("candidates", "err", err)
		return false
	}
	prefer := needs.Prefer
	// Resuming on the same machine keeps the harness session.
	if prev, err := s.q.LastRunForThread(ctx, t.ID); err == nil && prev.MachineID.Valid {
		if pm, err := s.q.GetMachine(ctx, prev.MachineID.String); err == nil {
			prefer = append([]string{pm.Name}, prefer...)
		}
	}
	req := placement.Request{
		Needs: placement.Needs{
			Kind: needs.Kind, OS: needs.Os, Apps: needs.Apps, Repo: needs.Repo, Secrets: needs.Secrets, Prefer: prefer,
			Runtime: needs.Runtime, Script: t.Harness == "script",
		},
		Harness: t.Harness, Available: s.harnessesWithRoom(ctx), Avoid: avoid,
	}
	// The computer-use agent only drives computers; code work never lands on it.
	if needs.Kind != "computer" {
		req.Available = slices.DeleteFunc(req.Available, func(h string) bool { return h == "computer-use" })
	}
	// Only a schedule's script thread runs on the script runner; agents' work never falls back to it.
	if t.Harness == "script" {
		req.Available = append(req.Available, "script")
	}
	// A project limited to some machines places only there.
	if pr, err := s.q.GetProject(ctx, t.ProjectID); err == nil && len(pr.Machines) > 0 {
		cands = slices.DeleteFunc(cands, func(m placement.Machine) bool { return !slices.Contains(pr.Machines, m.Name) })
	}
	d := placement.Place(req, cands)
	if d.Paused {
		s.SetState(ctx, t.ID, "paused", d.Reason, d.Fix)
		return false
	}
	harness := d.Harness
	if t.Harness == "" {
		// The harness, provider and model are fixed by the first placement.
		if t.Model == "" {
			t.Model = s.ModelFor(ctx, harness)
		}
		provider := ProviderOf(harness, t.Model)
		if _, err := s.pool.Exec(ctx, `UPDATE threads SET harness = $2, provider = $3, model = $4 WHERE id = $1`, t.ID, harness, provider, t.Model); err != nil {
			s.logger.Error("fix harness", "err", err)
		}
		t.Harness, t.Provider = harness, provider
		s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "thread", Body: &pb.StreamEvent_ThreadState{ThreadState: &pb.ThreadState{Thread: PB(t)}}})
	}
	model := s.Models.ForRun(ctx, t, harness)
	if line := retiredLine(t, model); line != nil {
		s.host.Emit(ctx, eventlog.ThreadStream(t.ID), line)
	}
	run, err := s.q.CreateRun(ctx, store.CreateRunParams{ID: ids.New("r"), ThreadID: t.ID, MachineID: pgval.PText(d.Machine), State: "queued", Harness: harness, Model: model})
	if err != nil {
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.ConstraintName == "runs_one_active" {
			return true
		}
		s.logger.Error("create run", "err", err)
		return false
	}
	m, _ := s.q.GetMachine(ctx, d.Machine)
	s.MachineChanged(ctx, d.Machine)
	s.SetTurn(ctx, t.ID, "working", true)
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "run:" + run.ID, Body: &pb.StreamEvent_RunPlaced{RunPlaced: &pb.RunPlaced{Run: RunPB(run, m.Name), Reason: d.Reason}}})
	s.assign(ctx, run, t, resumePrompt)
	return false
}

// assign pushes a queued run to its machine.
func (s *Hub) assign(ctx context.Context, run store.Run, t store.Thread, resumePrompt string) {
	d := s.online.Get(pgval.Text(run.MachineID))
	if d == nil {
		return
	}
	pr, _ := s.q.GetProject(ctx, t.ProjectID)
	prompt := resumePrompt
	if prompt == "" {
		prompt = t.Goal + s.startedFor(ctx, t.ID)
	}
	resume := ""
	// Only the same agent on the same computer can open the earlier session.
	if prev, err := s.previousRun(ctx, t.ID, run.ID); err == nil && pgval.Text(prev.MachineID) == pgval.Text(run.MachineID) && prev.Harness == run.Harness {
		resume = prev.NativeSession
	}
	if _, err := s.SetRunState(ctx, run.ID, "starting"); err != nil {
		return
	}
	ra := &pb.RunAssigned{
		Run: RunPB(run, d.Name), Thread: PB(t), Prompt: prompt, ResumeSession: resume,
		ProjectInstructions: s.State.Instructions(ctx, pr), Checkpoint: s.Checkpoints.For(ctx, t, run),
	}
	// A thread in the project's own repository starts from its integration branch.
	if repo := strings.ToLower(strings.TrimSuffix(NeedsFromJSON(t.Needs).GetRepo(), ".git")); pr.Repository != "" && repo == pr.Repository {
		ra.BaseBranch = stategit.IntegrationBranch
	}
	if run.Harness != "script" && NeedsFromJSON(t.Needs).GetKind() == "computer" {
		ra.Desktop = s.Desktops.LendHost(ctx, pgval.Text(run.MachineID), run.ID)
	}
	if run.Harness == "script" {
		sc := s.Schedules.OfThread(ctx, t.ID)
		ra.Prompt, ra.ResumeSession, ra.TimeoutS = t.Goal, "", sc.TimeoutS
		if m, err := s.q.GetMachine(ctx, pgval.Text(run.MachineID)); err == nil {
			f := computers.FactsOf(m)
			ra.Sandbox = sc.Runtime == "sandbox" || (sc.Runtime == "" && f.Sandbox)
			if !ra.Sandbox && !f.HostScripts {
				ra.Sandbox = true
			}
		}
	}
	ev := &pb.Event{Kind: &pb.Event_RunAssigned{RunAssigned: ra}}
	if err := d.Conn.Push(ctx, ev); err != nil {
		_, _ = s.SetRunState(ctx, run.ID, "queued")
	}
}

func (s *Hub) previousRun(ctx context.Context, thread, except string) (store.Run, error) {
	rs, err := s.q.ListRuns(ctx, thread)
	if err != nil {
		return store.Run{}, err
	}
	for _, r := range slices.Backward(rs) {
		if r.ID != except {
			r := r
			return store.Run{ID: r.ID, MachineID: r.MachineID, Harness: r.Harness, NativeSession: r.NativeSession, Summary: r.Summary}, nil
		}
	}
	return store.Run{}, pgx.ErrNoRows
}

func (s *Hub) candidates(ctx context.Context) ([]placement.Machine, error) {
	rows, err := s.q.ListMachines(ctx)
	if err != nil {
		return nil, err
	}
	as := s.Agents.List(ctx)
	vault := s.Credentials.Scopes(ctx)
	shut := map[string]bool{}
	var out []placement.Machine
	for _, m := range rows {
		f := computers.FactsOf(m)
		// Secrets in Credentials count as on every computer their scope allows.
		for _, c := range vault {
			if len(c.Machines) == 0 || slices.Contains(c.Machines, m.Name) {
				f.Secrets = append(f.Secrets, c.Name)
			}
		}
		online := s.online.Is(m.ID)
		busy, _ := s.q.CountBusyRunsOnMachine(ctx, pgval.PText(m.ID))
		capacity := f.Capacity
		if capacity == 0 {
			capacity = 4
		}
		has, noKey := s.signedIn(ctx, agents.Usable(m, f.Harnesses, as), f.SignIns, shut)
		out = append(out, placement.Machine{
			ID: m.ID, Name: m.Name, Role: m.Role, OS: m.Os, Apps: f.Apps, Harnesses: has, Repos: f.Repos,
			Secrets: f.Secrets, Online: online, Approved: m.Status == "approved", Running: int(busy), Capacity: capacity,
			Sandbox: f.Sandbox, HostScripts: f.HostScripts, NoKey: noKey,
		})
	}
	return out, nil
}

// keyOnly are the harnesses with no sign-in of their own here: they run on a provider key in the daemon's
// environment and nothing else.
var keyOnly = []string{"gemini-cli", "computer-use"}

// signedIn splits the harnesses a computer has into those a run can start on there and those that only lack a key.
// The computer's daemon says which agents are signed in on it (rows); the broker holds no sign-in to send instead.
// A harness with a device sign-in of its own (Claude Code, Codex, OpenCode, Grok Build) is placed whatever the row
// says: the run raises the sign-in in the Inbox or fails in the CLI's own words. A key-only harness is placed only
// where the row says yes; a computer whose daemon said nothing of a harness (an older one) is taken at its word.
// A harness at its limit, or over the daily spend cap on a key, is left out until the reset. shut remembers what
// was read for a harness and login during one pass.
func (s *Hub) signedIn(ctx context.Context, has []string, rows []*pb.MachineSignIn, shut map[string]bool) (ok, noKey []string) {
	for _, h := range has {
		row := computers.SignIn(rows, h)
		if slices.Contains(keyOnly, h) && row != nil && row.State != "yes" {
			noKey = append(noKey, h)
			continue
		}
		login := h + ":subscription"
		if row.GetKind() == "api_key" {
			login = h + ":api_key"
		}
		closed, seen := shut[login]
		if !seen {
			closed = s.atLimit(ctx, login)
			shut[login] = closed
		}
		if !closed {
			ok = append(ok, h)
		}
	}
	return ok, noKey
}

// atLimit says whether a login's meter stops new runs now: limited until a reset still to come, or, on a key, at
// today's spend cap.
func (s *Hub) atLimit(ctx context.Context, login string) bool {
	u, err := s.q.GetUsage(ctx, login)
	if err != nil {
		return false
	}
	if u.Status == "limited" && u.ResetsAt.Valid && u.ResetsAt.Time.After(time.Now()) {
		return true
	}
	return strings.HasSuffix(login, ":api_key") && u.SpendTodayUsd >= s.host.Settings(ctx).DailySpendCapUsd
}

// harnessesWithRoom lists harnesses that can take another run under their parallel cap. Whether a harness is signed
// in, at its limit or over the spend cap is asked per computer (signedIn).
func (s *Hub) harnessesWithRoom(ctx context.Context) []string {
	st := s.host.Settings(ctx)
	as := s.Agents.List(ctx)
	var out []string
	for _, h := range agents.KnownHarnesses {
		n, _ := s.q.CountActiveRunsByHarness(ctx, h)
		limit := st.MaxParallelPerSubscription
		if a := agents.For(as, h); a != nil && a.MaxParallel > 0 {
			limit = a.MaxParallel
		}
		if n >= int64(limit) {
			continue
		}
		out = append(out, h)
	}
	return out
}

// retiredLine is the line in the thread's Details when its run starts on the CLI's default because the model it
// was saved on is no longer listed; nil when it runs on its own model. The thread's records say it, wherever they are.
func retiredLine(t store.Thread, model string) *pb.StreamEvent {
	if t.Model == "" || model == t.Model {
		return nil
	}
	return &pb.StreamEvent{
		Id: "retired:" + t.ID + ":" + t.Model, Visibility: "details",
		Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: t.Model + " is no longer listed; running on the default"}},
	}
}
