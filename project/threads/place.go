package threads

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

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

// Place finds a computer for a thread and assigns a run, or pauses the thread with the reason and the fix. A thread has
// one active run: Place does nothing while one exists.
func (s *Hub) Place(ctx context.Context, t store.Thread, avoid []string, resumePrompt string) {
	free := s.alone(t.ID)
	defer free()
	s.place(ctx, t, avoid, resumePrompt)
}

// place is Place for who has the thread alone. An agent with a journal is not told resumePrompt when the journal has
// what it is about (newRun).
func (s *Hub) place(ctx context.Context, t store.Thread, avoid []string, resumePrompt string) {
	if _, err := s.q.ActiveRunForThread(ctx, t.ID); err == nil {
		return
	}
	needs := NeedsFromJSON(t.Needs)
	cands, err := s.Candidates(ctx)
	if err != nil {
		s.logger.Error("candidates", "err", err)
		return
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
	d, state := s.placeAllowed(ctx, t, needs, req, cands)
	if d.Paused {
		if t.State == state && t.Reason == d.Reason && t.Fix == d.Fix {
			return
		}
		waits := store.SetThreadStateParams{ID: t.ID, State: state, Reason: d.Reason, Fix: d.Fix, InTurn: pgtype.Bool{Valid: true}}
		if t, err = s.q.SetThreadState(ctx, waits); err == nil {
			s.EmitState(ctx, t)
			// What it waits for may have come before it was among the threads that wait, so it looks again.
			s.place(ctx, t, avoid, resumePrompt)
		}
		return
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
	m, _ := s.q.GetMachine(ctx, d.Machine)
	pr, _ := s.q.GetProject(ctx, t.ProjectID)
	run, err := s.newRun(ctx, t, store.CreateRunParams{ID: ids.New("r"), ThreadID: t.ID, MachineID: pgval.PText(d.Machine), State: "queued", Harness: harness, Model: model, Core: coreFor(pr, m)}, resumePrompt)
	if err != nil {
		s.logger.Error("create run", "err", err)
		return
	}
	s.MachineChanged(ctx, d.Machine)
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "run:" + run.ID, Body: &pb.StreamEvent_RunPlaced{RunPlaced: &pb.RunPlaced{Run: RunPB(run, m.Name), Reason: d.Reason}}})
	s.assign(ctx, run, t)
}

// WaitsForMachine starts the reason of a thread that waits for you to allow a machine.
const WaitsForMachine = "Waiting for you to allow "

// placeAllowed places a thread on the machines its project may use (docs/product/infrastructure/placement.md).
// When none fits and another machine would, it asks you for that one and the thread waits (needs_you). A schedule's
// thread never asks and a machine you refused is not asked for again: both pause with the reason.
func (s *Hub) placeAllowed(ctx context.Context, t store.Thread, needs *pb.Needs, req placement.Request, cands []placement.Machine) (placement.Decision, string) {
	pr, err := s.q.GetProject(ctx, t.ProjectID)
	if err != nil {
		return placement.Place(req, nil), "paused"
	}
	allowed := slices.Concat(pr.Machines, needs.Granted, []string{pr.CoordinatorMachine})
	var in, out []placement.Machine
	for _, m := range cands {
		if m.Role == "capability" || slices.Contains(allowed, m.ID) {
			in = append(in, m)
		} else {
			out = append(out, m)
		}
	}
	if d := placement.Place(req, in); !d.Paused {
		return d, ""
	}
	// An Allow Once given before any thread was named goes to the first thread it fits.
	if once := s.Inbox.OnceUnused(ctx, pr.ID); len(once) > 0 {
		free := slices.DeleteFunc(slices.Clone(out), func(m placement.Machine) bool { return !slices.Contains(once, m.ID) })
		if d := placement.Place(req, free); !d.Paused && s.Inbox.UseOnce(ctx, pr.ID, d.Machine, t.ID) {
			s.AllowOnce(ctx, t.ID, d.Machine)
			return d, ""
		}
	}
	ask := slices.DeleteFunc(slices.Clone(out), func(m placement.Machine) bool {
		no, _ := s.Inbox.MachineRefused(ctx, pr.ID, m.ID)
		return no
	})
	name := func(d placement.Decision) string {
		i := slices.IndexFunc(out, func(m placement.Machine) bool { return m.ID == d.Machine })
		return out[i].Name
	}
	refused := func(machine string) (placement.Decision, string) {
		return placement.Decision{Paused: true, Reason: "You did not allow " + machine + " for this project", Fix: "Allow it in the project's settings"}, "paused"
	}
	d, mine := placement.Place(req, ask), s.Inbox.RefusedTo(ctx, pr.ID, t.ID)
	switch no := placement.Place(req, out); {
	case no.Paused:
		return placement.Place(req, cands), "paused"
	case mine != "":
		return refused(mine)
	case d.Paused:
		return refused(name(no))
	}
	if _, err := s.q.ScheduleRunByThread(ctx, pgval.PText(t.ID)); err == nil || t.Harness == "script" {
		return placement.Decision{Paused: true, Reason: name(d) + " is not allowed for this project", Fix: "Allow it in the project's settings"}, "paused"
	}
	if !s.Inbox.MachineAsked(ctx, pr.ID, d.Machine) {
		m, _ := s.q.GetMachine(ctx, d.Machine)
		if _, err := s.Inbox.AskMachines(ctx, pr.ID, t.ID, "policy", []store.Machine{m}); err != nil {
			s.logger.Error("ask for a machine", "thread", t.ID, "machine", m.ID, "err", err)
		}
	}
	return placement.Decision{Paused: true, Reason: WaitsForMachine + name(d), Fix: "Answer in the Inbox"}, "needs_you"
}

// AllowOnce lets a thread use a machine until it is resolved.
func (s *Hub) AllowOnce(ctx context.Context, thread, machine string) {
	t, err := s.q.GetThread(ctx, thread)
	if err != nil {
		return
	}
	if n := NeedsFromJSON(t.Needs); !slices.Contains(n.Granted, machine) {
		n.Granted = append(n.Granted, machine)
		s.setNeeds(ctx, t.ID, n)
	}
}

func (s *Hub) setNeeds(ctx context.Context, thread string, n *pb.Needs) {
	b, _ := jsonOut.Marshal(n)
	if _, err := s.pool.Exec(ctx, `UPDATE threads SET needs = $2 WHERE id = $1`, thread, b); err != nil {
		s.logger.Error("thread needs", "thread", thread, "err", err)
	}
}

// EndAccess takes machines back from a project: always left its list, once lose every Allow Once. A thread running
// on a machine it may no longer use stops there and moves to one it may use, or waits for one.
func (s *Hub) EndAccess(ctx context.Context, project string, always, once []string) {
	s.Inbox.DropOnce(ctx, project, once)
	ts, _ := s.q.ListThreadsByState(ctx, []string{"working", "needs_you", "review_ready", "paused", "failed"})
	for _, t := range ts {
		if t.ProjectID == project {
			s.endAccess(ctx, t.ID, always, once)
		}
	}
}

func (s *Hub) endAccess(ctx context.Context, thread string, always, once []string) {
	free := s.alone(thread)
	defer free()
	t, err := s.q.GetThread(ctx, thread)
	if err != nil {
		return
	}
	pr, err := s.q.GetProject(ctx, t.ProjectID)
	if err != nil {
		return
	}
	n := NeedsFromJSON(t.Needs)
	if kept := slices.DeleteFunc(slices.Clone(n.Granted), func(m string) bool { return slices.Contains(once, m) }); len(kept) != len(n.Granted) {
		n.Granted = kept
		s.setNeeds(ctx, t.ID, n)
	}
	r, err := s.q.ActiveRunForThread(ctx, t.ID)
	on := pgval.Text(r.MachineID)
	if err != nil || !slices.Contains(slices.Concat(always, once), on) || slices.Contains(slices.Concat(pr.Machines, n.Granted, []string{pr.CoordinatorMachine}), on) {
		return
	}
	if r.Core != durable {
		s.StopRun(ctx, on, r.ID, "access ended")
	}
	s.move(ctx, r.ID, "you ended its access to "+s.MachineName(ctx, on))
}

// assign pushes a queued run to its machine, with the words it was created with, or with its agent once it has that.
func (s *Hub) assign(ctx context.Context, run store.Run, t store.Thread) {
	d := s.online.Get(pgval.Text(run.MachineID))
	if d == nil {
		return
	}
	var stay *pb.AgentStay
	if run.Core == durable {
		given, j, err := s.give(ctx, t, run)
		if err != nil {
			s.logger.Error("give a run its agent", "run", run.ID, "err", err)
		}
		if j == nil {
			return // it stays queued
		}
		run, stay = given, &pb.AgentStay{Lines: j.N, Items: j.Mail}
	}
	pr, _ := s.q.GetProject(ctx, t.ProjectID)
	resume := s.session(ctx, run)
	if _, err := s.SetRunState(ctx, run.ID, "starting"); err != nil {
		return
	}
	ra := &pb.RunAssigned{
		Run: RunPB(run, d.Name()), Thread: PB(t), Prompt: run.Prompt, ResumeSession: resume,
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
	if stay != nil {
		if stay.Lines == 0 {
			stay.Session = resume
		}
		ra.Prompt, ra.ResumeSession, ra.Agent = "", "", stay
	}
	ev := &pb.Event{Kind: &pb.Event_RunAssigned{RunAssigned: ra}}
	if err := d.Conn.Push(ctx, ev); err != nil {
		_, _ = s.SetRunState(ctx, run.ID, "queued")
	}
}

// session is the one that a run goes on with. Only the same agent on the same computer can open an earlier one. The
// journal says which its own are, so for one that is still empty it is that of the last run which had none.
func (s *Hub) session(ctx context.Context, run store.Run) string {
	prev, err := s.previousRun(ctx, run.ThreadID, run.ID)
	if run.Core == durable {
		prev, err = s.q.LastRunOfCore(ctx, store.LastRunOfCoreParams{ThreadID: run.ThreadID})
	}
	if err != nil || pgval.Text(prev.MachineID) != pgval.Text(run.MachineID) || prev.Harness != run.Harness {
		return ""
	}
	return prev.NativeSession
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

// Candidates are the machines as placement sees them.
func (s *Hub) Candidates(ctx context.Context) ([]placement.Machine, error) {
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
