// Package schedules runs scheduled agents and scripts. Schedules and their runs live in Postgres alone: the project side
// ticks each second, records the runs that are due and takes on those that are not over. An agent run opens a thread
// marked with the schedule; a script run is a hidden thread on the "script" harness, whose output is its history.
package schedules

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/project/cronexpr"
	"example.com/app/project/policy"
	"example.com/app/project/state"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Host is what schedules need from the rest of the broker.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	// EmitWith is Emit for some events with what also writes: all of it is stored or nothing.
	EmitWith(ctx context.Context, stream string, evs []*pb.StreamEvent, also func(*store.Queries) error) error
	Audit(ctx context.Context, actor, action string, detail any)
	// TimeZone is the owner's time zone, for a schedule that names none.
	TimeZone(ctx context.Context) string
	MachineName(ctx context.Context, id string) string
	StartThread(ctx context.Context, a StartArgs) error
	// EndThread ends what a thread is at, wherever it stands: nothing of it goes on by itself.
	EndThread(ctx context.Context, thread, why string) error
	// ConnectionsSaved tells the control side which connections a schedule's runs get now, for the Connections page.
	ConnectionsSaved(ctx context.Context, sc *pb.Schedule)
	// AskSchedule puts a schedule that waits for a person in their Inbox with what they are asked to allow (Asking);
	// an empty ask takes the card away, as the schedule no longer waits.
	AskSchedule(ctx context.Context, sc *pb.Schedule, asking string)
}

// StartArgs is the thread a schedule run starts. Hidden threads (scripts) post no card and wake no coordinator.
type StartArgs struct {
	Project, Title, Goal string
	Needs                *pb.Needs
	Harness, Label       string
	ScheduleRun          string
	Hidden               bool
	// Store stores the thread, as create does, together with the run that it is for.
	Store func(thread string, create func(*store.Queries) error) error
}

// Config: Jitter delays runs due on the hour by up to this much; RetryBackoff spaces retries.
type Config struct {
	Jitter       time.Duration
	RetryBackoff time.Duration
	// Late, when set, is told how long after its time each due schedule fired (the broker's metrics).
	Late func(time.Duration)
}

// Schedules are stored as protojson, read tolerantly.
var (
	jsonIn  = protojson.UnmarshalOptions{DiscardUnknown: true}
	jsonOut = protojson.MarshalOptions{}
)

// Service owns schedules and their runs.
type Service struct {
	cfg  Config
	pool *pgxpool.Pool
	q    *store.Queries
	log  *eventlog.Log
	host Host
	// files writes and reads the schedules' files; nil keeps schedules in the records only.
	files *state.Service
	slog  *slog.Logger
	syncs syncs
	// jitter and retry are cfg's Jitter and RetryBackoff, which a computer takes from its mirror (SetTiming).
	jitter, retry atomic.Int64
	// filesEvery is how often FilesLoop passes (SetFilesPace).
	filesEvery atomic.Int64
	// firing has one new run at a time see which older ones are not over, and going has one at a time take them on.
	firing, going sync.Mutex
}

// New wires the service.
func New(cfg Config, pool *pgxpool.Pool, q *store.Queries, log *eventlog.Log, host Host, files *state.Service, logger *slog.Logger) *Service {
	s := &Service{cfg: cfg, pool: pool, q: q, log: log, host: host, files: files, slog: logger}
	s.SetTiming(cfg.Jitter, cfg.RetryBackoff)
	return s
}

// SetTiming has runs due on the hour wait up to jitter and a failed run retry after retry times its attempt, from
// now on; a value that is not positive leaves it as it was.
func (s *Service) SetTiming(jitter, retry time.Duration) {
	if jitter > 0 {
		s.jitter.Store(int64(jitter))
	}
	if retry > 0 {
		s.retry.Store(int64(retry))
	}
}

func (s *Service) logger() *slog.Logger {
	if s.slog != nil {
		return s.slog
	}
	return slog.Default()
}

func (s *Service) Request(ctx context.Context, by string, req *pb.Request) (*pb.Response, error) {
	switch p := req.Params.(type) {
	case *pb.Request_ScheduleList:
		out, err := s.List(ctx, p.ScheduleList.Project)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Schedules{Schedules: &pb.Schedules{Schedules: out}}}, nil
	case *pb.Request_ScheduleSet:
		sc, err := s.Set(ctx, by, p.ScheduleSet.Schedule)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Schedule{Schedule: sc}}, nil
	case *pb.Request_ScheduleAct:
		sc, err := s.Act(ctx, by, p.ScheduleAct.Id, p.ScheduleAct.Action, true)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_Schedule{Schedule: sc}}, nil
	case *pb.Request_ScheduleRuns:
		runs, err := s.Runs(ctx, p.ScheduleRuns.Id)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_ScheduleHistory{ScheduleHistory: &pb.ScheduleHistory{Runs: runs}}}, nil
	}
	return nil, wire.Errf("bad_request", "unknown schedule request")
}

func Of(row store.Schedule) *pb.Schedule {
	sc := &pb.Schedule{}
	_ = jsonIn.Unmarshal(row.Body, sc)
	sc.Id, sc.Project, sc.State, sc.NextRunMs = row.ID, row.ProjectID, row.State, pgval.Ms(row.NextRunAt)
	return sc
}

func triggerOf(sc *pb.Schedule) (cronexpr.Trigger, error) {
	return cronexpr.Parse(sc.Cron, sc.Every, sc.AtMs, sc.Tz)
}

// List returns one project's schedules, or every project's for an empty project, each with its last 14 runs
// (no logs) and its fire times over the next two days.
func (s *Service) List(ctx context.Context, project string) ([]*pb.Schedule, error) {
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
		sc := Of(r)
		if runs, err := s.q.ListScheduleRuns(ctx, r.ID); err == nil && len(runs) > 0 {
			sc.LastState, sc.LastRunMs = runs[0].ScheduleRun.State, pgval.Ms(runs[0].ScheduleRun.ForAt)
			for _, run := range runs {
				if len(sc.Recent) == 14 {
					break
				}
				if len(sc.Recent) > 0 && sc.Recent[len(sc.Recent)-1].ForMs == pgval.Ms(run.ScheduleRun.ForAt) {
					continue
				}
				sc.Recent = append(sc.Recent, runPB(run.ScheduleRun, run.MachineName))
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

// Set creates or updates a schedule. A person's is active at once, and so is the coordinator's agent schedule with no
// connection (the chat shows it with Pause); its script, or one naming a connection, waits for a person in the Inbox.
// A paused schedule stays paused, and its file follows.
func (s *Service) Set(ctx context.Context, by string, in *pb.Schedule) (*pb.Schedule, error) {
	sc, err := s.set(ctx, by, in, false)
	if err == nil {
		s.mirrorNow(ctx, sc.Project)
	}
	return sc, err
}

// set is Set; fromFile takes the file's state (active or paused) over the row's, though a schedule waiting for your
// approval still waits.
func (s *Service) set(ctx context.Context, by string, in *pb.Schedule, fromFile bool) (*pb.Schedule, error) {
	if in == nil || strings.TrimSpace(in.Name) == "" {
		return nil, wire.Errf("bad_request", "a schedule needs a name")
	}
	if _, err := s.q.GetProject(ctx, in.Project); err != nil && in.Id == "" {
		return nil, wire.Errf("not_found", "no such project")
	}
	sc := proto2(in)
	if sc.Tz == "" {
		sc.Tz = s.host.TimeZone(ctx)
	}
	trig, err := triggerOf(sc)
	if err != nil {
		return nil, wire.Errf("bad_request", "%v", err)
	}
	switch sc.Kind {
	case "script":
		if strings.TrimSpace(sc.Run) == "" {
			return nil, wire.Errf("bad_request", "a script schedule needs the script to run")
		}
	case "agent":
		if strings.TrimSpace(sc.Goal) == "" {
			return nil, wire.Errf("bad_request", "an agent schedule needs a goal")
		}
	default:
		return nil, wire.Errf("bad_request", "kind is script or agent")
	}
	switch sc.Runtime {
	case "", "sandbox", "host":
	default:
		return nil, wire.Errf("bad_request", "runtime is sandbox or host")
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
	var old *pb.Schedule
	if sc.Id == "" {
		sc.Id = ids.New("sch")
		sc.CreatedBy = by
	} else {
		row, err := s.q.GetSchedule(ctx, sc.Id)
		if err != nil {
			return nil, wire.Errf("not_found", "no such schedule")
		}
		old = Of(row)
		sc.Project, sc.CreatedBy, sc.ApprovedBy, sc.PausedMs = old.Project, old.CreatedBy, old.ApprovedBy, old.PausedMs
		switch {
		case old.State == "pending_approval" && fromFile:
			sc.State = old.State
		case old.State == "paused" && !fromFile:
			sc.State = "paused"
		}
	}
	if sc.State == "pending_approval" && (!fromFile || old == nil || old.State != "pending_approval") {
		sc.State = "active"
	}
	if sc.State != "paused" && sc.State != "pending_approval" {
		sc.State = "active"
		if sc.ApprovedBy == "" {
			sc.ApprovedBy = by
		}
	}
	switch {
	case policy.SavedByPerson(by) && sc.State != "pending_approval":
		sc.ApprovedBy = by
	case !policy.SavedByPerson(by) && needsYou(old, sc) != "":
		sc.ApprovedBy = by // no person has allowed what it runs now
		if sc.State != "paused" {
			sc.State = "pending_approval"
		}
	}
	if err := s.putSchedule(ctx, sc, trig, time.Now()); err != nil {
		return nil, err
	}
	switch {
	case sc.State == "pending_approval":
		s.host.AskSchedule(ctx, sc, Asking(sc))
	case old != nil && old.State == "pending_approval":
		s.host.AskSchedule(ctx, sc, "")
	}
	if old != nil {
		s.scheduleChanged(ctx, "schedule.updated", sc)
	} else {
		s.scheduleChanged(ctx, "schedule.created", sc)
		if by == "coordinator" {
			// The coordinator's schedule shows in the chat, where you can pause it.
			s.host.Emit(ctx, eventlog.ChatStream(sc.Project), &pb.StreamEvent{
				Id: "sch:" + sc.Id, Kind: "schedule.created",
				Body: &pb.StreamEvent_ScheduleEvent{ScheduleEvent: &pb.ScheduleEvent{Schedule: sc}},
			})
		}
	}
	return sc, nil
}

func proto2(in *pb.Schedule) *pb.Schedule {
	b, _ := jsonOut.Marshal(in)
	out := &pb.Schedule{}
	_ = jsonIn.Unmarshal(b, out)
	return out
}

func (s *Service) putSchedule(ctx context.Context, sc *pb.Schedule, trig cronexpr.Trigger, from time.Time) error {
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
	nt := pgval.Tsz(next)
	nt.Valid = !next.IsZero()
	return s.q.PutSchedule(ctx, store.PutScheduleParams{ID: sc.Id, ProjectID: sc.Project, Body: b, State: sc.State, NextRunAt: nt})
}

func (s *Service) Act(ctx context.Context, by, id, action string, mayDelete bool) (*pb.Schedule, error) {
	row, err := s.q.GetSchedule(ctx, id)
	if err != nil {
		return nil, wire.Errf("not_found", "no such schedule")
	}
	sc := Of(row)
	trig, err := triggerOf(sc)
	if err != nil {
		return nil, wire.Errf("bad_request", "%v", err)
	}
	if sc.State == "pending_approval" && (action == "run_now" || action == "resume") {
		return nil, wire.Errf("conflict", "approve the schedule in the Inbox first")
	}
	switch action {
	case "run_now":
		run := store.ScheduleRun{ForAt: pgval.Tsz(time.Now())}
		if policy.SavedByPerson(by) {
			run.Allowed = Asking(sc)
		}
		if !allowed(sc, run.Allowed) {
			return nil, wire.Errf("conflict", "a person has not allowed what this schedule runs now: they can resume it, or run it themselves")
		}
		if err := s.fire(ctx, sc, []store.ScheduleRun{run}, func(*store.Queries) error { return nil }); err != nil {
			return nil, err
		}
		go s.GoOn(context.WithoutCancel(ctx))
	case "pause":
		sc.State = "paused"
		if err := s.putSchedule(ctx, sc, trig, time.Now()); err != nil {
			return nil, err
		}
	case "resume":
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
		if row.Path != "" && s.files != nil {
			_ = s.files.Delete(ctx, row.ProjectID, row.Path, "Schedule: "+sc.Name+" is deleted")
		}
	default:
		return nil, wire.Errf("bad_request", "action is run_now, pause, resume or delete")
	}
	s.host.Audit(ctx, by, "schedule."+action, map[string]string{"id": id})
	if row.State == "pending_approval" && (action == "pause" || action == "delete") {
		s.host.AskSchedule(ctx, sc, "")
	}
	if action == "pause" || action == "resume" {
		s.mirrorNow(ctx, sc.Project)
	}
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

func (s *Service) Runs(ctx context.Context, id string) ([]*pb.ScheduleRun, error) {
	rows, err := s.q.ListScheduleRuns(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]*pb.ScheduleRun, 0, len(rows))
	for _, r := range rows {
		run := runPB(r.ScheduleRun, r.MachineName)
		run.Log = r.ScheduleRun.Log
		out = append(out, run)
	}
	return out, nil
}
