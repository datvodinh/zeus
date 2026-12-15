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

// Schedules are files in the repository (.zeus/schedules/<name>.yaml) and the rows are the scheduler's index. The
// mirror writes a file when its row changes and the read-back takes a file changed in git into its row, so an edited
// schedule runs at its new time and keeps its runs. Schedules merge freely (D8): only the policy file asks you.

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

// FilesLoop mirrors every project's schedules to files and reads them back, every interval, until ctx ends. The
// interval follows SetFilesPace, since a computer learns the broker's pace from its mirror after it starts.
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
		if err := s.readBack(ctx, p); err != nil && !errors.Is(err, state.ErrNoRepository) {
			s.logger().Info("schedule files not read; the schedules stay as they are", "project", p, "err", err)
		}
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

// readBack takes the schedule files at the integration branch's head into the rows: a changed file changes its
// schedule, a new file is a new schedule, and a schedule whose file was removed is deleted.
func (s *Service) readBack(ctx context.Context, project string) error {
	// The rows first: a schedule written after the listing must not look removed.
	rows, err := s.q.ListSchedules(ctx, project)
	if err != nil {
		return err
	}
	l, err := s.files.List(ctx, project, Folder)
	if err != nil {
		return err
	}
	byPath, byID := map[string]store.Schedule{}, map[string]store.Schedule{}
	for _, r := range rows {
		byID[r.ID] = r
		if r.Path != "" {
			byPath[r.Path] = r
		}
	}
	for p, sha := range l.Files {
		r, known := byPath[p]
		if l.Waiting[p] || !strings.HasSuffix(p, ".yaml") || (known && r.Mirrored == sha) {
			continue
		}
		body, found, err := s.files.Read(ctx, project, p)
		if err != nil || !found {
			continue
		}
		sc, err := parse(body)
		if err != nil {
			s.logger().Info("schedule file left out", "path", p, "err", err)
			continue
		}
		if !known {
			r, known = byID[sc.Id]
		}
		sc.Project = project
		if known {
			sc.Id = r.ID
		} else {
			sc.Id = ""
		}
		saved, err := s.set(ctx, "repository", sc, true)
		if err != nil {
			s.logger().Info("schedule file left out", "path", p, "err", err)
			if known {
				_ = s.q.SetScheduleFile(ctx, store.SetScheduleFileParams{ID: r.ID, Path: p, Mirrored: sha})
			}
			continue
		}
		// The file stays as it was written: the row renders it differently (an id, defaults), and rewriting it
		// would race whoever wrote it.
		_ = s.q.SetScheduleRendered(ctx, store.SetScheduleRenderedParams{ID: saved.Id, Path: p, Mirrored: sha, Rendered: state.BlobSHA(render(saved))})
	}
	for p, r := range byPath {
		if _, there := l.Files[p]; there || l.Waiting[p] || r.Mirrored == "" {
			continue
		}
		// Its file was removed in git: the schedule goes too.
		if _, err := s.Act(ctx, "repository", r.ID, "delete", true); err != nil {
			s.logger().Info("schedule not deleted", "schedule", r.ID, "err", err)
		}
	}
	return nil
}
