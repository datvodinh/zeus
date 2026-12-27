package threads

import (
	"context"
	"errors"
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
func (s *Hub) Place(ctx context.Context, t store.Thread, avoid []string) {
	free := s.alone(t.ID)
	defer free()
	s.place(ctx, t, avoid)
}

// place is Place for who has the thread alone.
func (s *Hub) place(ctx context.Context, t store.Thread, avoid []string) {
	_, err := s.q.ActiveRunForThread(ctx, t.ID)
	if err == nil {
		return
	}
	var cands []placement.Machine
	if errors.Is(err, pgx.ErrNoRows) {
		cands, err = s.Candidates(ctx)
	}
	if err != nil {
		s.logger.Error("place a thread", "thread", t.ID, "err", err)
		return
	}
	needs := NeedsFromJSON(t.Needs)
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
	d, state, err := s.placeAllowed(ctx, t, req, cands)
	if err != nil {
		s.logger.Error("place a thread on what its project may use", "thread", t.ID, "err", err)
		return
	}
	if d.Paused {
		if t.State == state && t.Reason == d.Reason && t.Fix == d.Fix {
			return
		}
		waits := store.SetThreadStateParams{ID: t.ID, State: state, Reason: d.Reason, Fix: d.Fix, InTurn: pgtype.Bool{Valid: true}}
		if t, err = s.q.SetThreadState(ctx, waits); err == nil {
			s.EmitState(ctx, t)
			// What it waits for may have come before it was among the threads that wait, so it looks again.
			s.place(ctx, t, avoid)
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
	run, err := s.newRun(ctx, t, store.CreateRunParams{ID: ids.New("r"), ThreadID: t.ID, MachineID: pgval.PText(d.Machine), State: "queued", Harness: harness, Model: model})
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
func (s *Hub) placeAllowed(ctx context.Context, t store.Thread, req placement.Request, cands []placement.Machine) (placement.Decision, string, error) {
	// What you allow is stored with your answer, so that who sees the answer first finds it with the thread or the project.
	asks, err := s.Inbox.MachineAsks(ctx, t.ProjectID)
	if err != nil {
		return placement.Decision{}, "", err
	}
	pr, err := s.q.GetProject(ctx, t.ProjectID)
	if err == nil {
		t, err = s.q.GetThread(ctx, t.ID)
	}
	if err != nil {
		return placement.Decision{}, "", err
	}
	allowed := slices.Concat(pr.Machines, NeedsFromJSON(t.Needs).Granted, []string{pr.CoordinatorMachine})
	var in, out []placement.Machine
	for _, m := range cands {
		if m.Role == "capability" || slices.Contains(allowed, m.ID) {
			in = append(in, m)
		} else {
			out = append(out, m)
		}
	}
	if d := placement.Place(req, in); !d.Paused {
		return d, "", nil
	}
	// An Allow Once given before any thread was named goes to the first thread it fits.
	if once := asks.Once(); len(once) > 0 {
		free := slices.DeleteFunc(slices.Clone(out), func(m placement.Machine) bool { return !slices.Contains(once, m.ID) })
		if d := placement.Place(req, free); !d.Paused {
			if has, err := s.Inbox.UseOnce(ctx, pr.ID, d.Machine, t.ID); has || err != nil {
				return d, "", err
			}
		}
	}
	ask := slices.DeleteFunc(slices.Clone(out), func(m placement.Machine) bool {
		no, _ := asks.Refused(m.ID)
		return no
	})
	name := func(d placement.Decision) string {
		i := slices.IndexFunc(out, func(m placement.Machine) bool { return m.ID == d.Machine })
		return out[i].Name
	}
	pause := func(reason string) (placement.Decision, string, error) {
		return placement.Decision{Paused: true, Reason: reason, Fix: "Allow it in the project's settings"}, "paused", nil
	}
	d, mine := placement.Place(req, ask), asks.RefusedTo(t.ID)
	switch no := placement.Place(req, out); {
	case no.Paused:
		return placement.Place(req, cands), "paused", nil
	case mine != "":
		return pause("You did not allow " + mine + " for this project")
	case d.Paused:
		return pause("You did not allow " + name(no) + " for this project")
	}
	_, err = s.q.ScheduleRunByThread(ctx, pgval.PText(t.ID))
	switch {
	case err == nil, t.Harness == "script":
		return pause(name(d) + " is not allowed for this project")
	case !errors.Is(err, pgx.ErrNoRows):
		return placement.Decision{}, "", err
	}
	if !asks.Open(d.Machine) {
		m, err := s.q.GetMachine(ctx, d.Machine)
		if err == nil {
			_, err = s.Inbox.AskMachines(ctx, pr.ID, t.ID, "policy", []store.Machine{m})
		}
		if err != nil {
			return placement.Decision{}, "", err
		}
	}
	return placement.Decision{Paused: true, Reason: WaitsForMachine + name(d), Fix: "Answer in the Inbox"}, "needs_you", nil
}

// EndAccess takes machines back from a project, and every Allow Once of them. A thread running on a machine it may no
// longer use stops there and moves to one it may use, or waits for one.
func (s *Hub) EndAccess(ctx context.Context, project string, machines []string) {
	s.Inbox.DropOnce(ctx, project, machines)
	ts, _ := s.q.ListThreadsByState(ctx, []string{"working", "needs_you", "review_ready", "paused", "failed"})
	for _, t := range ts {
		if t.ProjectID == project {
			s.endAccess(ctx, t.ID, machines)
		}
	}
}

func (s *Hub) endAccess(ctx context.Context, thread string, machines []string) {
	free := s.alone(thread)
	defer free()
	t, err := s.q.EndThreadMachines(ctx, store.EndThreadMachinesParams{ID: thread, Machines: machines})
	if err != nil {
		return
	}
	pr, err := s.q.GetProject(ctx, t.ProjectID)
	if err != nil {
		return
	}
	r, err := s.q.ActiveRunForThread(ctx, t.ID)
	on := pgval.Text(r.MachineID)
	if err != nil || !slices.Contains(machines, on) || slices.Contains(append(pr.Machines, pr.CoordinatorMachine), on) {
		return
	}
	s.move(ctx, r.ID, "you ended its access to "+s.MachineName(ctx, on))
}

// assign pushes a queued run to its machine once it has its agent.
func (s *Hub) assign(ctx context.Context, run store.Run, t store.Thread) {
	d := s.online.Get(pgval.Text(run.MachineID))
	if d == nil {
		return
	}
	ra, err := s.assignment(ctx, run, t)
	if err != nil {
		s.logger.Error("give a run its agent", "run", run.ID, "err", err)
	}
	if err != nil || ra == nil {
		return // it stays queued
	}
	if _, err := s.SetRunState(ctx, run.ID, "starting"); err != nil {
		return
	}
	ra.Run = RunPB(run, d.Name())
	if run.Harness != "script" && NeedsFromJSON(t.Needs).GetKind() == "computer" {
		ra.Desktop = s.Desktops.LendHost(ctx, pgval.Text(run.MachineID), run.ID)
	}
	s.unheard.Lost(run.ID, false) // the heartbeats before this could not name it
	ev := &pb.Event{Kind: &pb.Event_RunAssigned{RunAssigned: ra}}
	if err := d.Conn.Push(ctx, ev); err != nil {
		_, _ = s.SetRunState(ctx, run.ID, "queued")
	}
}

// assignment is all that a run begins with. There is none while another computer may still bring what its agent did last.
func (s *Hub) assignment(ctx context.Context, run store.Run, t store.Thread) (*pb.RunAssigned, error) {
	pr, err := s.q.GetProject(ctx, t.ProjectID)
	if err != nil {
		return nil, err
	}
	j, err := s.give(ctx, t, run)
	if err != nil || j == nil {
		return nil, err
	}
	ra := &pb.RunAssigned{Thread: PB(t), Agent: &pb.AgentStay{Lines: j.N, Items: j.Mail}, ProjectInstructions: s.State.Instructions(ctx, pr)}
	if j.N == 0 {
		if ra.Agent.Session, err = s.session(ctx, run); err != nil {
			return nil, err
		}
	}
	// A thread in the project's own repository starts from its integration branch.
	if repo := strings.ToLower(strings.TrimSuffix(NeedsFromJSON(t.Needs).GetRepo(), ".git")); pr.Repository != "" && repo == pr.Repository {
		ra.BaseBranch = stategit.IntegrationBranch
	}
	if run.Harness == "script" {
		if ra.TimeoutS, ra.Sandbox, err = s.script(ctx, run); err != nil {
			return nil, err
		}
	}
	ra.Checkpoint, err = s.Checkpoints.For(ctx, t, run)
	return ra, err
}

// script is how long a script may take, and whether it is kept in the sandbox. It is, unless the machine lets it out.
func (s *Hub) script(ctx context.Context, run store.Run) (timeout int32, sandbox bool, err error) {
	sc, err := s.Schedules.OfThread(ctx, run.ThreadID)
	if err != nil {
		return 0, true, err
	}
	m, err := s.q.GetMachine(ctx, pgval.Text(run.MachineID))
	f := computers.FactsOf(m)
	return sc.TimeoutS, sc.Runtime == "sandbox" || sc.Runtime == "" && f.Sandbox || !f.HostScripts, err
}

// session is the one that knows all that was done in a thread before its agent had a journal. Only the same agent on the
// same computer can open it.
func (s *Hub) session(ctx context.Context, run store.Run) (string, error) {
	was, err := s.q.LastRunWithSession(ctx, run.ThreadID)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && (was.MachineID != run.MachineID || was.Harness != run.Harness) {
		return "", nil
	}
	return was.NativeSession, err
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
			Sandbox: f.Sandbox, HostScripts: f.HostScripts, NoKey: noKey, Old: !f.AllAgents || f.UpdateTo != "",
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
	if u, err := s.q.GetUsage(ctx, login); err == nil && u.Status == "limited" && u.ResetsAt.Valid && u.ResetsAt.Time.After(time.Now()) {
		return true
	}
	over := false
	if strings.HasSuffix(login, ":api_key") {
		over, _ = s.keyOver(ctx, login)
	}
	return over
}

// keyOver says whether a key has cost its day's limit, on all of your computers together.
func (s *Hub) keyOver(ctx context.Context, login string) (bool, error) {
	u, err := s.q.GetUsage(ctx, login)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, err
	}
	limit, err := s.host.DailyLimit(ctx)
	return overCap(u.SpendTodayUsd+s.spentElsewhere(login), limit), err
}

func overCap(spent, limit float64) bool { return limit > 0 && spent >= limit }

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
