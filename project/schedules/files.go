package schedules

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"go.yaml.in/yaml/v3"

	"example.com/app/project/state"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// Schedules are files in the repository (.zeus/schedules/<name>.yaml) and the rows are the scheduler's index: the
// mirror writes a file when its row changes. A file changed on the branch reaches its row only when a person keeps
// the change (Import), so no file starts, resumes or deletes a schedule on its own.

// Folder is where schedule files live.
var Folder = state.File("schedules/")

// file is a schedule as YAML. Empty fields are left out; the rest are what Set keeps.
type file struct {
	ID       string   `yaml:"id,omitempty"`
	Name     string   `yaml:"name"`
	Kind     string   `yaml:"kind"`
	Cron     string   `yaml:"cron,omitempty"`
	Every    string   `yaml:"every,omitempty"`
	At       string   `yaml:"at,omitempty"`
	Tz       string   `yaml:"tz,omitempty"`
	Goal     string   `yaml:"goal,omitempty"`
	Run      string   `yaml:"run,omitempty"`
	Runtime  string   `yaml:"runtime,omitempty"`
	Machine  string   `yaml:"machine,omitempty"`
	Timeout  int32    `yaml:"timeout,omitempty"`
	Retries  *int32   `yaml:"retries,omitempty"`
	Overlap  string   `yaml:"overlap,omitempty"`
	Catchup  string   `yaml:"catchup,omitempty"`
	Notify   string   `yaml:"notify,omitempty"`
	Secrets  []string `yaml:"secrets,omitempty"`
	Egress   []string `yaml:"egress,omitempty"`
	Commands []string `yaml:"commands,omitempty"`
	// State is paused or pending_approval; a schedule that runs leaves it out.
	State string `yaml:"state,omitempty"`
	By    string `yaml:"by,omitempty"`
}

func render(sc *pb.Schedule) []byte {
	f := file{
		ID: sc.Id, Name: sc.Name, Kind: sc.Kind, Cron: sc.Cron, Every: sc.Every, Tz: sc.Tz, Goal: sc.Goal, Run: sc.Run,
		Runtime: sc.Runtime, Machine: sc.Machine, Timeout: sc.TimeoutS, Retries: &sc.Retries, Overlap: sc.Overlap,
		Catchup: sc.Catchup, Notify: sc.Notify, Secrets: sc.Secrets, Egress: sc.Egress, Commands: sc.Commands, By: sc.CreatedBy,
	}
	if sc.AtMs > 0 {
		f.At = time.UnixMilli(sc.AtMs).UTC().Format(time.RFC3339)
	}
	if sc.State != "active" {
		f.State = sc.State
	}
	b, _ := yaml.Marshal(f)
	return b
}

func parse(body []byte) (*pb.Schedule, error) {
	var f file
	if err := yaml.Unmarshal(body, &f); err != nil {
		return nil, err
	}
	sc := &pb.Schedule{
		Id: f.ID, Name: f.Name, Kind: f.Kind, Cron: f.Cron, Every: f.Every, Tz: f.Tz, Goal: f.Goal, Run: f.Run, Runtime: f.Runtime,
		Machine: f.Machine, TimeoutS: f.Timeout, Overlap: f.Overlap, Catchup: f.Catchup, Notify: f.Notify,
		Secrets: f.Secrets, Egress: f.Egress, Commands: f.Commands, State: f.State,
	}
	if f.Retries != nil {
		sc.Retries = *f.Retries
	}
	if f.At != "" {
		t, err := time.Parse(time.RFC3339, f.At)
		if err != nil {
			return nil, fmt.Errorf("at: %w", err)
		}
		sc.AtMs = t.UnixMilli()
	}
	switch sc.State {
	case "", "active":
		sc.State = "active"
	case "paused":
	default:
		// pending_approval is the person's to lift, never a file's.
		sc.State = "active"
	}
	return sc, nil
}

type syncs struct {
	mu  sync.Mutex
	one map[string]*sync.Mutex
}

func (s *Service) lock(project string) func() {
	s.syncs.mu.Lock()
	if s.syncs.one == nil {
		s.syncs.one = map[string]*sync.Mutex{}
	}
	m := s.syncs.one[project]
	if m == nil {
		m = &sync.Mutex{}
		s.syncs.one[project] = m
	}
	s.syncs.mu.Unlock()
	m.Lock()
	return m.Unlock
}

// FilesLoop mirrors every project's schedules to files every interval, until ctx ends. The interval follows
// SetFilesPace, since a computer learns the broker's pace from its mirror after it starts.
func (s *Service) FilesLoop(ctx context.Context, every time.Duration) {
	if s.files == nil {
		return
	}
	if s.filesEvery.Load() <= 0 {
		s.SetFilesPace(every)
	}
	t := time.NewTicker(time.Second)
	defer t.Stop()
	var last time.Time
	for {
		if time.Since(last) >= time.Duration(s.filesEvery.Load()) {
			last = time.Now()
			s.filesPass(ctx)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// SetFilesPace has FilesLoop pass this often from now on; a value that is not positive leaves it as it was.
func (s *Service) SetFilesPace(d time.Duration) {
	if d > 0 {
		s.filesEvery.Store(int64(d))
	}
}

func (s *Service) filesPass(ctx context.Context) {
	ps, _ := s.q.MemoryProjects(ctx)
	for _, p := range ps {
		unlock := s.lock(p)
		s.mirror(ctx, p)
		unlock()
	}
}

// mirrorNow writes the project's changed schedules to files, after a change made here.
func (s *Service) mirrorNow(ctx context.Context, project string) {
	if s.files == nil {
		return
	}
	unlock := s.lock(project)
	defer unlock()
	s.mirror(ctx, project)
}

// mirror writes the file of every schedule whose file is not what its row says. A schedule keeps its file's name
// once it has one, so a rename does not move it.
func (s *Service) mirror(ctx context.Context, project string) {
	rows, err := s.q.ListSchedules(ctx, project)
	if err != nil {
		return
	}
	taken := map[string]bool{}
	for _, r := range rows {
		taken[r.Path] = true
	}
	for _, r := range rows {
		body := render(Of(r))
		sha := state.BlobSHA(body)
		if r.Path != "" && (sha == r.Mirrored || sha == r.Rendered) {
			continue
		}
		p := r.Path
		if p == "" {
			p = s.newPath(Of(r), taken)
			taken[p] = true
		}
		if err := s.files.Write(ctx, project, p, body, "Schedule: "+Of(r).Name); err != nil {
			if !errors.Is(err, state.ErrNoRepository) {
				s.logger().Info("schedule file not written", "schedule", r.ID, "err", err)
			}
			return
		}
		_ = s.q.SetScheduleRendered(ctx, store.SetScheduleRenderedParams{ID: r.ID, Path: p, Mirrored: sha, Rendered: sha})
	}
}

func (s *Service) newPath(sc *pb.Schedule, taken map[string]bool) string {
	name := state.Slug(sc.Name)
	if p := Folder + name + ".yaml"; name != "" && !taken[p] {
		return p
	}
	tail := sc.Id
	if len(tail) > 6 {
		tail = tail[len(tail)-6:]
	}
	if name == "" {
		return Folder + tail + ".yaml"
	}
	return Folder + name + "-" + tail + ".yaml"
}

// Import takes a schedule file a person kept on the branch into its schedule: a changed file changes it, a new file
// is a new schedule, and a removed file deletes it.
func (s *Service) Import(ctx context.Context, project, p string, body []byte, found bool, by string) error {
	unlock := s.lock(project)
	defer unlock()
	rows, err := s.q.ListSchedules(ctx, project)
	if err != nil {
		return err
	}
	var cur *store.Schedule
	for i := range rows {
		if rows[i].Path == p {
			cur = &rows[i]
		}
	}
	if !found {
		if cur == nil {
			return nil
		}
		_, err := s.Act(ctx, by, cur.ID, "delete", true)
		return err
	}
	if !strings.HasSuffix(p, ".yaml") {
		return nil
	}
	sc, err := parse(body)
	if err != nil {
		return err
	}
	if cur == nil && sc.Id != "" {
		if r, err := s.q.GetSchedule(ctx, sc.Id); err == nil && r.ProjectID == project {
			cur = &r
		}
	}
	sc.Project, sc.Id = project, ""
	if cur != nil {
		sc.Id = cur.ID
	}
	saved, err := s.set(ctx, by, sc, true)
	if err != nil {
		return err
	}
	// The file stays as it was written: the row renders it differently (an id, defaults), and rewriting it
	// would race whoever wrote it.
	return s.q.SetScheduleRendered(ctx, store.SetScheduleRenderedParams{ID: saved.Id, Path: p, Mirrored: state.BlobSHA(body), Rendered: state.BlobSHA(render(saved))})
}
