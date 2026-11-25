package broker

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/cronexpr"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/store"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
)

// Schedules live in Postgres with an indexed next_run_at. Every broker replica ticks each second and claims due
// rows with FOR UPDATE SKIP LOCKED, so each run fires once. Agent runs open a thread marked with the schedule;
// script runs are hidden threads on the "script" harness whose output is the schedule's history.

func (s *Server) scheduleRequest(ctx context.Context, who auth.Identity, req *pb.Request) (*pb.Response, error) {
	switch p := req.Params.(type) {
	case *pb.Request_ScheduleList:
		out, err := s.listSchedules(ctx, p.ScheduleList.Project)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Schedules{Schedules: &pb.Schedules{Schedules: out}}}, nil
	case *pb.Request_ScheduleSet:
		sc, err := s.setSchedule(ctx, who.Name, p.ScheduleSet.Schedule, false)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Schedule{Schedule: sc}}, nil
	case *pb.Request_ScheduleAct:
		sc, err := s.actSchedule(ctx, who.Name, p.ScheduleAct.Id, p.ScheduleAct.Action, true)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Schedule{Schedule: sc}}, nil
	case *pb.Request_ScheduleRuns:
		runs, err := s.scheduleRuns(ctx, p.ScheduleRuns.Id)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ScheduleHistory{ScheduleHistory: &pb.ScheduleHistory{Runs: runs}}}, nil
	}
	return nil, bad("unknown schedule request")
}

func scheduleOf(row store.Schedule) *pb.Schedule {
	sc := &pb.Schedule{}
	_ = jsonIn.Unmarshal(row.Body, sc)
	sc.Id, sc.Project, sc.State, sc.NextRunMs = row.ID, row.ProjectID, row.State, ms(row.NextRunAt)
	return sc
}

func triggerOf(sc *pb.Schedule) (cronexpr.Trigger, error) {
	return cronexpr.Parse(sc.Cron, sc.Every, sc.AtMs, sc.Tz)
}

// listSchedules returns one project's schedules, or every project's for an empty project, each with its last 14 runs
// (no logs) and its fire times over the next two days.
func (s *Server) listSchedules(ctx context.Context, project string) ([]*pb.Schedule, error) {
	var rows []store.Schedule
	var err error
	if project == "" {
		rows, err = s.q.ListAllSchedules(ctx)
	} else {
		rows, err = s.q.ListSchedules(ctx, project)
	}
	if err != nil {
		return nil, err
	}
	now := time.Now()
	out := make([]*pb.Schedule, 0, len(rows))
	for _, r := range rows {
		sc := scheduleOf(r)
		if runs, err := s.q.ListScheduleRuns(ctx, r.ID); err == nil && len(runs) > 0 {
			sc.LastState, sc.LastRunMs = runs[0].State, ms(runs[0].ForAt)
			for _, run := range runs {
				if len(sc.Recent) == 14 {
					break
				}
				if len(sc.Recent) > 0 && sc.Recent[len(sc.Recent)-1].ForMs == ms(run.ForAt) {
					continue
				}
				sc.Recent = append(sc.Recent, &pb.ScheduleRun{
					Id: run.ID, Schedule: run.ScheduleID, ForMs: ms(run.ForAt), StartedMs: ms(run.StartedAt), EndedMs: ms(run.EndedAt),
					MachineName: run.MachineName, State: run.State, ExitCode: run.ExitCode, Attempt: run.Attempt, Thread: text(run.ThreadID),
				})
			}
		}
		sc.UpcomingMs = upcoming(sc, now)
		out = append(out, sc)
	}
	return out, nil
}

// upcoming is when an active schedule fires over the next two days, at most four times.
func upcoming(sc *pb.Schedule, now time.Time) []int64 {
	if sc.State != "active" || sc.NextRunMs == 0 {
		return nil
	}
	tr, err := triggerOf(sc)
	if err != nil {
		return nil
	}
	end := now.Add(48 * time.Hour)
	var out []int64
	for t := time.UnixMilli(sc.NextRunMs); !t.IsZero() && t.Before(end) && len(out) < 4; t = tr.Next(t) {
		out = append(out, t.UnixMilli())
	}
	return out
}

// setSchedule creates or updates a schedule. From the app it is active at once, except prod; from the coordinator it
// waits for your approval in the Inbox, and so does an update that widens what it may do.
func (s *Server) setSchedule(ctx context.Context, by string, in *pb.Schedule, fromCoordinator bool) (*pb.Schedule, error) {
	if in == nil || strings.TrimSpace(in.Name) == "" {
		return nil, bad("a schedule needs a name")
	}
	if _, err := s.q.GetProject(ctx, in.Project); err != nil && in.Id == "" {
		return nil, wire.Errf("not_found", "no such project")
	}
	sc := proto2(in)
	if sc.Tz == "" {
		sc.Tz = s.settings(ctx).TimeZone
	}
	trig, err := triggerOf(sc)
	if err != nil {
		return nil, bad("%v", err)
	}
	switch sc.Kind {
	case "script":
		if strings.TrimSpace(sc.Run) == "" {
			return nil, bad("a script schedule needs the script to run")
		}
	case "agent":
		if strings.TrimSpace(sc.Goal) == "" {
			return nil, bad("an agent schedule needs a goal")
		}
	default:
		return nil, bad("kind is script or agent")
	}
	if sc.Env == "" {
		sc.Env = "dev"
	}
	switch sc.Runtime {
	case "", "sandbox", "host":
	default:
		return nil, bad("runtime is sandbox or host")
	}
	if sc.Overlap == "" {
		sc.Overlap = "skip"
	}
	if sc.Catchup == "" {
		sc.Catchup = "latest:1h"
	}
	if sc.Notify == "" {
		sc.Notify = "on_failure"
	}
	if sc.TimeoutS <= 0 {
		sc.TimeoutS = 600
	}
	if sc.Retries == 0 && in.Id == "" {
		sc.Retries = 2
	}
	sc.Label = trig.Label()
	needsApproval := fromCoordinator || sc.Env == "prod"
	var old *pb.Schedule
	if sc.Id == "" {
		sc.Id = ids.New("sch")
		sc.CreatedBy = by
	} else {
		row, err := s.q.GetSchedule(ctx, sc.Id)
		if err != nil {
			return nil, wire.Errf("not_found", "no such schedule")
		}
		old = scheduleOf(row)
		sc.Project, sc.CreatedBy, sc.ApprovedBy, sc.PausedMs = old.Project, old.CreatedBy, old.ApprovedBy, old.PausedMs
		// Only a wider grant needs approval again.
		needsApproval = needsApproval && (old.State == "pending_approval" || widens(old, sc))
		if !needsApproval && old.State == "paused" {
			sc.State = "paused"
		}
	}
	if needsApproval {
		sc.State = "pending_approval"
	} else if sc.State != "paused" {
		sc.State = "active"
		if sc.ApprovedBy == "" {
			sc.ApprovedBy = by
		}
	}
	if err := s.putSchedule(ctx, sc, trig, time.Now()); err != nil {
		return nil, err
	}
	switch {
	case needsApproval:
		s.askScheduleApproval(ctx, sc)
		s.scheduleChanged(ctx, "schedule.approval_required", sc)
	case old == nil:
		s.scheduleChanged(ctx, "schedule.created", sc)
	default:
		s.scheduleChanged(ctx, "schedule.updated", sc)
	}
	return sc, nil
}

func proto2(in *pb.Schedule) *pb.Schedule {
	b, _ := jsonOut.Marshal(in)
	out := &pb.Schedule{}
	_ = jsonIn.Unmarshal(b, out)
	return out
}

func widens(old, n *pb.Schedule) bool {
	more := func(a, b []string) bool {
		for _, x := range b {
			if !slices.Contains(a, x) {
				return true
			}
		}
		return false
	}
	return more(old.Secrets, n.Secrets) || more(old.Egress, n.Egress) || more(old.Commands, n.Commands) ||
		old.Run != n.Run || old.Goal != n.Goal || old.Env != n.Env || old.Machine != n.Machine || old.Kind != n.Kind ||
		(n.Runtime == "host" && old.Runtime != "host")
}

func (s *Server) putSchedule(ctx context.Context, sc *pb.Schedule, trig cronexpr.Trigger, from time.Time) error {
	var next time.Time
	if sc.State == "active" {
		next = trig.Next(from)
	}
	sc.NextRunMs = 0
	if !next.IsZero() {
		sc.NextRunMs = next.UnixMilli()
	}
	switch {
	case sc.State != "paused":
		sc.PausedMs = 0
	case sc.PausedMs == 0:
		sc.PausedMs = time.Now().UnixMilli()
	}
	body := proto2(sc)
	body.LastState, body.LastRunMs = "", 0
	b, err := jsonOut.Marshal(body)
	if err != nil {
		return err
	}
	nt := tsz(next)
	nt.Valid = !next.IsZero()
	return s.q.PutSchedule(ctx, store.PutScheduleParams{ID: sc.Id, ProjectID: sc.Project, Body: b, State: sc.State, NextRunAt: nt})
}

// askScheduleApproval puts the schedule's exact trigger, action and grant in the Inbox.
func (s *Server) askScheduleApproval(ctx context.Context, sc *pb.Schedule) {
	pr, _ := s.q.GetProject(ctx, sc.Project)
	detail := sc.Run
	if sc.Kind == "agent" {
		detail = sc.Goal
	}
	var facts []string
	add := func(k string, v []string) {
		if len(v) > 0 {
			facts = append(facts, k+" "+strings.Join(v, ", "))
		}
	}
	add("secrets", sc.Secrets)
	add("network", sc.Egress)
	add("commands", sc.Commands)
	where := sc.Env
	if sc.Machine != "" {
		where = sc.Machine + " · " + sc.Env
	}
	facts = append(facts, "runs on "+where)
	ap := &pb.Approval{
		Id: ids.New("ap"), Project: sc.Project, ProjectName: pr.Name, Env: sc.Env, Action: "schedule", Detail: detail,
		Why: sc.Label, Risk: map[bool]string{true: "high", false: "medium"}[sc.Env == "prod"], Status: "pending", Count: 1,
		CreatedMs: time.Now().UnixMilli(), ExpiresMs: time.Now().Add(7 * 24 * time.Hour).UnixMilli(), Facts: facts,
		ThreadTitle: "New schedule", Harness: sc.CreatedBy,
	}
	b, _ := jsonOut.Marshal(ap)
	if _, err := s.q.CreateApproval(ctx, store.CreateApprovalParams{
		ID: ap.Id, ProjectID: ptext(sc.Project), Pattern: "schedule:" + sc.Id, Body: b, ExpiresAt: tsz(time.UnixMilli(ap.ExpiresMs)),
	}); err != nil {
		s.logger.Error("schedule approval", "err", err)
		return
	}
	s.publishApproval(ctx, ap, store.Thread{})
}

// scheduleDecided activates or keeps a pending schedule after its Inbox item is decided.
func (s *Server) scheduleDecided(ctx context.Context, pattern, status, by string) {
	id := strings.TrimPrefix(pattern, "schedule:")
	row, err := s.q.GetSchedule(ctx, id)
	if err != nil {
		return
	}
	sc := scheduleOf(row)
	if sc.State != "pending_approval" {
		return
	}
	trig, err := triggerOf(sc)
	if err != nil {
		return
	}
	if status == "allowed" {
		sc.State, sc.ApprovedBy = "active", by
	} else {
		sc.State = "paused"
	}
	_ = s.putSchedule(ctx, sc, trig, time.Now())
	s.scheduleChanged(ctx, map[bool]string{true: "schedule.updated", false: "schedule.paused"}[status == "allowed"], sc)
	if status == "allowed" {
		s.emit(ctx, eventlog.ChatStream(sc.Project), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: fmt.Sprintf("Schedule %q is on, %s", sc.Name, sc.Label)}}})
	}
}

func (s *Server) actSchedule(ctx context.Context, by, id, action string, mayDelete bool) (*pb.Schedule, error) {
	row, err := s.q.GetSchedule(ctx, id)
	if err != nil {
		return nil, wire.Errf("not_found", "no such schedule")
	}
	sc := scheduleOf(row)
	trig, err := triggerOf(sc)
	if err != nil {
		return nil, bad("%v", err)
	}
	switch action {
	case "run_now":
		if sc.State == "pending_approval" {
			return nil, wire.Errf("conflict", "approve the schedule in the Inbox first")
		}
		go s.fireSchedule(context.WithoutCancel(ctx), sc, time.Now(), 1)
	case "pause":
		sc.State = "paused"
		if err := s.putSchedule(ctx, sc, trig, time.Now()); err != nil {
			return nil, err
		}
	case "resume":
		if sc.State == "pending_approval" {
			return nil, wire.Errf("conflict", "approve the schedule in the Inbox first")
		}
		sc.State = "active"
		if err := s.putSchedule(ctx, sc, trig, time.Now()); err != nil {
			return nil, err
		}
	case "delete":
		if !mayDelete {
			return nil, wire.Errf("forbidden", "only you can delete a schedule")
		}
		if err := s.q.DeleteSchedule(ctx, id); err != nil {
			return nil, err
		}
	default:
		return nil, bad("action is run_now, pause, resume or delete")
	}
	s.audit(ctx, by, "schedule."+action, map[string]string{"id": id})
	switch action {
	case "pause":
		s.scheduleChanged(ctx, "schedule.paused", sc)
	case "resume":
		s.scheduleChanged(ctx, "schedule.updated", sc)
	case "delete":
		sc.State = "deleted"
		s.scheduleChanged(ctx, "schedule.deleted", sc)
	}
	return sc, nil
}

func (s *Server) scheduleRuns(ctx context.Context, id string) ([]*pb.ScheduleRun, error) {
	rows, err := s.q.ListScheduleRuns(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]*pb.ScheduleRun, 0, len(rows))
	for _, r := range rows {
		out = append(out, &pb.ScheduleRun{
			Id: r.ID, Schedule: r.ScheduleID, ForMs: ms(r.ForAt), StartedMs: ms(r.StartedAt), EndedMs: ms(r.EndedAt), MachineName: r.MachineName,
			State: r.State, ExitCode: r.ExitCode, Log: r.Log, Attempt: r.Attempt, Thread: text(r.ThreadID),
		})
	}
	return out, nil
}

// ---------- ticking ----------

// scheduleTick claims due schedules and fires them, applying catch-up and overlap.
func (s *Server) scheduleTick(ctx context.Context) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)
	due, err := q.ClaimDueSchedules(ctx)
	if err != nil || len(due) == 0 {
		return
	}
	now := time.Now()
	type fire struct {
		sc    *pb.Schedule
		forAt time.Time
	}
	var fires []fire
	var missed []string
	for _, row := range due {
		sc := scheduleOf(row)
		trig, err := triggerOf(sc)
		forAt := row.NextRunAt.Time
		if err != nil {
			continue
		}
		mode, window := catchup(sc.Catchup)
		late := now.Sub(forAt)
		var next time.Time
		switch {
		case late > window:
			// Too old: recorded as missed, never run.
			missedID := ids.New("sr")
			if _, err := q.AddScheduleRun(ctx, store.AddScheduleRunParams{ID: missedID, ScheduleID: sc.Id, ForAt: tsz(forAt), State: "missed", Attempt: 1}); err == nil {
				missed = append(missed, missedID)
			}
			if mode == "all" {
				next = trig.Next(forAt)
			} else {
				next = trig.Next(now)
			}
			// latest:<window>: the most recent missed time still inside the window runs once.
			if mode == "latest" && window > 0 {
				if prev := latestWithin(trig, forAt, now, window); !prev.IsZero() {
					fires = append(fires, fire{sc, prev})
				}
			}
		default:
			fires = append(fires, fire{sc, forAt})
			if mode == "all" {
				next = trig.Next(forAt)
			} else {
				next = trig.Next(now)
			}
		}
		nt := tsz(next)
		nt.Valid = !next.IsZero()
		_ = q.SetScheduleNext(ctx, store.SetScheduleNextParams{ID: sc.Id, NextRunAt: nt})
	}
	if tx.Commit(ctx) != nil {
		return
	}
	for _, id := range missed {
		s.scheduleRunChanged(ctx, id, "schedule.missed")
	}
	for _, f := range fires {
		delay := time.Duration(0)
		// Runs on the hour get a small random delay so they don't all start at once.
		if f.sc.Cron != "" && f.forAt.Minute() == 0 && f.forAt.Second() == 0 && s.cfg.ScheduleJitter > 0 {
			delay = time.Duration(rand.Int64N(int64(s.cfg.ScheduleJitter)))
		}
		sc, at := f.sc, f.forAt
		time.AfterFunc(delay, func() { s.fireSchedule(context.WithoutCancel(ctx), sc, at, 1) })
	}
}

// catchup parses none | latest:<d> | all:<d>.
func catchup(v string) (string, time.Duration) {
	mode, win, _ := strings.Cut(v, ":")
	d, err := time.ParseDuration(win)
	if err != nil {
		d = time.Hour
	}
	// The tick runs every second; a minute of grace keeps "none" from missing runs on a busy broker.
	const grace = time.Minute
	switch mode {
	case "none":
		return "none", grace
	case "all":
		return "all", d + grace
	default:
		return "latest", d + grace
	}
}

func latestWithin(trig cronexpr.Trigger, from, now time.Time, window time.Duration) time.Time {
	var last time.Time
	for t := trig.Next(from); !t.IsZero() && !t.After(now); t = trig.Next(t) {
		if now.Sub(t) <= window {
			last = t
		}
	}
	return last
}

// fireSchedule starts one run, honoring the overlap policy.
func (s *Server) fireSchedule(ctx context.Context, sc *pb.Schedule, forAt time.Time, attempt int32) {
	running, _ := s.q.RunningScheduleRuns(ctx, sc.Id)
	if len(running) > 0 && attempt == 1 {
		switch sc.Overlap {
		case "allow":
		case "replace":
			for _, r := range running {
				s.cancelScheduleRun(ctx, r, "replaced by a newer run")
			}
		case "queue":
			for _, r := range running {
				if r.State == "queued" {
					s.recordRun(ctx, sc, forAt, "skipped", attempt)
					return
				}
			}
			s.recordRun(ctx, sc, forAt, "queued", attempt)
			return
		default:
			s.recordRun(ctx, sc, forAt, "skipped", attempt)
			return
		}
	}
	sr, ok := s.recordRun(ctx, sc, forAt, "running", attempt)
	if !ok {
		return
	}
	s.startScheduleRun(ctx, sc, sr)
}

func (s *Server) recordRun(ctx context.Context, sc *pb.Schedule, forAt time.Time, state string, attempt int32) (store.ScheduleRun, bool) {
	sr, err := s.q.AddScheduleRun(ctx, store.AddScheduleRunParams{ID: ids.New("sr"), ScheduleID: sc.Id, ForAt: tsz(forAt), State: state, Attempt: attempt})
	if err != nil {
		// Already recorded (another replica, or a duplicate Run Now in the same instant).
		return store.ScheduleRun{}, false
	}
	s.scheduleRunChanged(ctx, sr.ID, "schedule.fired")
	return sr, true
}

func (s *Server) startScheduleRun(ctx context.Context, sc *pb.Schedule, sr store.ScheduleRun) {
	needs := &pb.Needs{Kind: "code", Env: sc.Env, Secrets: sc.Secrets, Runtime: sc.Runtime}
	if sc.Machine != "" {
		needs.Prefer = []string{sc.Machine}
	}
	a := startThreadArgs{Project: sc.Project, Title: sc.Name, Needs: needs, Label: "Scheduled · " + sc.Label, ScheduleRun: sr.ID}
	if sc.Kind == "script" {
		a.Goal, a.Harness, a.Hidden = sc.Run, "script", true
	} else {
		a.Goal = sc.Goal
	}
	t, err := s.startThread(ctx, a)
	if err != nil {
		s.finishScheduleRun(ctx, sr.ID, "failed", 1, err.Error())
		return
	}
	_ = s.q.UpdateScheduleRun(ctx, store.UpdateScheduleRunParams{ID: sr.ID, State: "running", ThreadID: ptext(t.Id)})
	s.scheduleRunChanged(ctx, sr.ID, "schedule.run_started")
}

func (s *Server) cancelScheduleRun(ctx context.Context, r store.ScheduleRun, why string) {
	if r.ThreadID.Valid {
		if run, err := s.q.LastRunForThread(ctx, r.ThreadID.String); err == nil {
			if d := s.daemonFor(text(run.MachineID)); d != nil {
				_ = d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: run.ID, Reason: why}}})
			}
		}
	}
	s.finishScheduleRun(ctx, r.ID, "failed", 1, why)
}

// threadEndedForSchedule is called when a thread ends; if a schedule started it, the run is recorded and reported.
func (s *Server) threadEndedForSchedule(ctx context.Context, t store.Thread, failed bool, infra bool) {
	sr, err := s.q.ScheduleRunByThread(ctx, ptext(t.ID))
	if err != nil || sr.State != "running" {
		return
	}
	exit, log := s.scriptResult(ctx, t.ID)
	if failed && exit == 0 {
		exit = 1
	}
	state := "succeeded"
	switch {
	case failed && exit == 124 && t.Harness == "script":
		// The script runner stops a script at the schedule's time limit and reports exit 124.
		state = "timed_out"
	case failed:
		state = "failed"
	}
	s.finishScheduleRun(ctx, sr.ID, state, exit, log)
	row, err := s.q.GetSchedule(ctx, sr.ScheduleID)
	if err != nil {
		return
	}
	sc := scheduleOf(row)
	// Infrastructure failures retry with backoff; a script's own non-zero exit does not.
	if failed && infra && sr.Attempt <= sc.Retries {
		at := sr.ForAt.Time
		time.AfterFunc(time.Duration(sr.Attempt)*s.cfg.ScheduleRetryBackoff, func() {
			s.fireSchedule(context.WithoutCancel(ctx), sc, at, sr.Attempt+1)
		})
		return
	}
	s.notifySchedule(ctx, sc, sr.ID, state, exit)
	// A queued run starts now.
	if rs, err := s.q.RunningScheduleRuns(ctx, sc.Id); err == nil {
		for _, r := range rs {
			if r.State == "queued" {
				_ = s.q.UpdateScheduleRun(ctx, store.UpdateScheduleRunParams{ID: r.ID, State: "running"})
				s.startScheduleRun(ctx, sc, r)
				break
			}
		}
	}
}

func (s *Server) finishScheduleRun(ctx context.Context, id, state string, exit int32, log string) {
	_ = s.q.UpdateScheduleRun(ctx, store.UpdateScheduleRunParams{ID: id, State: state, ExitCode: exit, Log: log})
	if sr, err := s.q.GetScheduleRun(ctx, id); err == nil && sr.ThreadID.Valid {
		if r, err := s.q.LastRunForThread(ctx, sr.ThreadID.String); err == nil && r.MachineID.Valid {
			_, _ = s.pool.Exec(ctx, `UPDATE schedule_runs SET machine_id = $2 WHERE id = $1`, id, r.MachineID.String)
		}
	}
	s.scheduleRunChanged(ctx, id, finishedKind(state))
}

// scriptResult reads the exit code and output of a script thread's last tool call.
func (s *Server) scriptResult(ctx context.Context, thread string) (int32, string) {
	evs, err := s.log.Last(ctx, eventlog.ThreadStream(thread), []string{"tool_call", "agent_message"}, 200)
	if err != nil {
		return 0, ""
	}
	var exit int32
	var out, summary string
	for _, ev := range evs {
		if tc := ev.GetToolCall(); tc != nil && strings.HasSuffix(ev.Id, "t:script") {
			exit, out = tc.ExitCode, tc.Output
		}
		if m := ev.GetAgentMessage(); m != nil {
			summary = m.Text
		}
	}
	if out == "" {
		out = summary
	}
	return exit, out
}

// notifySchedule posts in chat per the schedule's notify setting: always, on_failure (default), never or digest.
func (s *Server) notifySchedule(ctx context.Context, sc *pb.Schedule, runID, state string, exit int32) {
	failed := state != "succeeded"
	switch sc.Notify {
	case "never", "digest":
		return
	case "always":
	default:
		if !failed {
			return
		}
	}
	text := sc.Name + " finished."
	if state == "timed_out" {
		text = fmt.Sprintf("%s timed out after %ds.", sc.Name, sc.TimeoutS)
	} else if failed {
		text = sc.Name + " failed."
		if exit != 0 {
			text = fmt.Sprintf("%s failed (exit %d).", sc.Name, exit)
		}
	}
	s.emit(ctx, eventlog.ChatStream(sc.Project), &pb.StreamEvent{Id: "sched:" + runID, Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{
		Author: "coordinator", AuthorName: "Coordinator", Text: text,
		Outputs: []*pb.Output{{Id: runID, Kind: "log", Name: "Log", Url: "schedule:" + sc.Id + ":" + runID}},
	}}})
}

// scheduleOfThread is the schedule a script thread runs for (empty when none).
func (s *Server) scheduleOfThread(ctx context.Context, thread string) *pb.Schedule {
	sr, err := s.q.ScheduleRunByThread(ctx, ptext(thread))
	if err != nil {
		return &pb.Schedule{}
	}
	row, err := s.q.GetSchedule(ctx, sr.ScheduleID)
	if err != nil {
		return &pb.Schedule{}
	}
	return scheduleOf(row)
}

// scheduleArg reads coordinator tool args into a schedule.
func scheduleArg(project string, args map[string]any) *pb.Schedule {
	str := func(k string) string { v, _ := args[k].(string); return v }
	list := func(k string) []string {
		var out []string
		if a, ok := args[k].([]any); ok {
			for _, x := range a {
				if s, ok := x.(string); ok {
					out = append(out, s)
				}
			}
		}
		return out
	}
	sc := &pb.Schedule{
		Id: str("id"), Project: project, Name: str("name"), Cron: str("cron"), Every: str("every"), Tz: str("tz"), Kind: str("kind"),
		Run: str("run"), Goal: str("goal"), Env: str("env"), Machine: str("machine"), Secrets: list("secrets"), Egress: list("egress"),
		Commands: list("commands"), Overlap: str("overlap"), Catchup: str("catchup"), Notify: str("notify"),
		Runtime: str("runtime"),
	}
	if at := str("at"); at != "" {
		if t, err := time.Parse(time.RFC3339, at); err == nil {
			sc.AtMs = t.UnixMilli()
		}
	}
	if v, ok := args["timeout_s"].(float64); ok {
		sc.TimeoutS = int32(v)
	}
	if v, ok := args["retries"].(float64); ok {
		sc.Retries = int32(v)
	}
	return sc
}

// ---------- events (Schedules screen, live) ----------

// scheduleChanged puts a schedule change on its project's schedules stream.
func (s *Server) scheduleChanged(ctx context.Context, kind string, sc *pb.Schedule) {
	s.emit(ctx, eventlog.SchedulesStream(sc.Project), &pb.StreamEvent{Id: "sch:" + sc.Id, Kind: kind,
		Body: &pb.StreamEvent_ScheduleEvent{ScheduleEvent: &pb.ScheduleEvent{Schedule: sc}}})
}

// scheduleRunChanged puts a run's state on its project's schedules stream (its log stays on the run's thread).
func (s *Server) scheduleRunChanged(ctx context.Context, runID, kind string) {
	r, err := s.q.GetScheduleRun(ctx, runID)
	if err != nil {
		return
	}
	row, err := s.q.GetSchedule(ctx, r.ScheduleID)
	if err != nil {
		return
	}
	sc := scheduleOf(row)
	sc.LastState, sc.LastRunMs = r.State, ms(r.ForAt)
	run := &pb.ScheduleRun{Id: r.ID, Schedule: r.ScheduleID, ForMs: ms(r.ForAt), StartedMs: ms(r.StartedAt), EndedMs: ms(r.EndedAt),
		MachineName: s.machineName(ctx, text(r.MachineID)), State: r.State, ExitCode: r.ExitCode, Attempt: r.Attempt, Thread: text(r.ThreadID)}
	s.emit(ctx, eventlog.SchedulesStream(sc.Project), &pb.StreamEvent{Id: "run:" + r.ID, Kind: kind,
		Body: &pb.StreamEvent_ScheduleEvent{ScheduleEvent: &pb.ScheduleEvent{Schedule: sc, Run: run}}})
}

// finishedKind names the event for a run's end state.
func finishedKind(state string) string {
	switch state {
	case "succeeded":
		return "schedule.run_finished"
	case "timed_out":
		return "schedule.run_timed_out"
	}
	return "schedule.run_failed"
}
