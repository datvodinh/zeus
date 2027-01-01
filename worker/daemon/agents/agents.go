// Package agents has the agents on this computer (docs/product/infrastructure/workers.md, Agents that outlive the daemon).
// For each it does what the agent's core decides (agent): a place for the work, a keeper with the program, our tools, and
// every line to the project side. The next daemon goes on with each where this one ends.
package agents

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/agents/disk"
	"example.com/app/worker/daemon/harness/adapters"
	"example.com/app/worker/daemon/keeper"
	"example.com/app/worker/daemon/link"
	"example.com/app/worker/daemon/utils/again"
	"example.com/app/worker/daemon/workplace"
)

// Config is what the agents here are run with.
type Config struct {
	// Dir is the daemon's state folder. The journals are in it, and the boxes of the keepers.
	Dir string
	// Self is the daemon's binary: keepers are run from it, and the helpers of their programs.
	Self string
	// IdleAfter says how long a stay may have nothing to do from then on, before it ends. Without it Limits do.
	IdleAfter func() time.Duration
	// OnTurn is told that a thread's agent begins or ends to work here (Busy says which).
	OnTurn func(thread string)

	// Limits, Beat, Reads and Keep are others in tests. A core is told each Beat how much time went by, and what comes to
	// nothing is tried again for so many beats (below).
	Limits agent.Limits
	Beat   time.Duration
	Reads  func(harness string) bool
	Keep   func(ctx context.Context, root, owner, stay string) (*keeper.Box, error)
}

// These are in beats of half a second, so that a test can see them go by.
const (
	// tries is how long a core may fail again and again until its stay does, and triesNew the same for a stay that has not
	// begun: it has nothing to lose.
	tries, triesNew = 1200, 120
	// patience is how long a stay waits at its start for a project side that is there and cannot do its part.
	patience = 240
	// shutWait is how long a keeper has to end its program and itself. Then it is ended.
	shutWait = 60
)

// kept is how long a journal stays here after its agent's last stay.
const kept = 7 * 24 * time.Hour

// Service has all of them.
type Service struct {
	cfg    Config
	log    *slog.Logger
	places *workplace.Places
	link   *link.Link

	mu    sync.Mutex
	life  context.Context // of all that is done here, between Open and Close
	end   context.CancelFunc
	works *sync.WaitGroup
	stays map[string]*stay // by run

	opens sync.Mutex // held while the journals are opened
	db    *disk.Store
	gate  *gate
}

// New has none before Open.
func New(cfg Config, log *slog.Logger, places *workplace.Places, l *link.Link) *Service {
	if cfg.Limits == (agent.Limits{}) {
		cfg.Limits = usual(log)
	}
	if cfg.Beat == 0 {
		cfg.Beat = again.Beat
	}
	if cfg.Reads == nil {
		cfg.Reads = adapters.Reads
	}
	if cfg.Keep == nil {
		cfg.Keep = func(ctx context.Context, root, owner, stay string) (*keeper.Box, error) {
			return keeper.Make(ctx, root, owner, stay, cfg.Self, "keep", "--dir")
		}
	}
	return &Service{cfg: cfg, log: log, places: places, link: l}
}

// usual are the limits of an agent. An end-to-end test cannot wait for them, so it has some of its own in
// DAEMON_AGENT_LIMITS: JSON with the names of agent.Limits, in milliseconds.
func usual(log *slog.Logger) agent.Limits {
	l := agent.Usual
	if own := os.Getenv("DAEMON_AGENT_LIMITS"); own != "" {
		if err := json.Unmarshal([]byte(own), &l); err != nil {
			log.Error("DAEMON_AGENT_LIMITS", "err", err)
		}
	}
	return l
}

func (s *Service) beats(n int) time.Duration { return time.Duration(n) * s.cfg.Beat }

func (s *Service) pace() again.Pace { return again.Pace(s.cfg.Beat) }

func (s *Service) journals() string { return filepath.Join(s.cfg.Dir, "agents.db") }
func (s *Service) boxes() string    { return filepath.Join(s.cfg.Dir, "boxes") }
func (s *Service) talks() string    { return filepath.Join(s.cfg.Dir, "talks") }

// Open goes on with the agents that the last daemon had. It waits until that one is gone. After an error it is tried again
// when an agent comes.
func (s *Service) Open(ctx context.Context) error {
	s.mu.Lock()
	s.life, s.end = context.WithCancel(ctx)
	s.stays, s.works = map[string]*stay{}, &sync.WaitGroup{}
	s.mu.Unlock()
	if _, err := os.Stat(s.journals()); err != nil {
		return nil // no agent was ever here
	}
	_, err := s.store()
	return err
}

// store has the journals, opened when they are needed first.
func (s *Service) store() (*disk.Store, error) {
	s.opens.Lock()
	defer s.opens.Unlock()
	if s.db != nil {
		return s.db, nil
	}
	db, err := disk.Open(s.life, s.journals(), s.log)
	if err != nil {
		return nil, err
	}
	if err := s.goOn(db); err != nil {
		db.Close()
		return nil, err
	}
	s.db, s.gate = db, s.open()
	return db, nil
}

// goOn has every stay that lasts go on, and ends the boxes that belong to none.
func (s *Service) goOn(db *disk.Store) error {
	all, err := db.Stays()
	if err != nil {
		return err
	}
	boxes, err := keeper.Boxes(s.boxes())
	if err != nil {
		return err
	}
	here := map[string]bool{}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, y := range s.stays {
		here[y.agent] = true
	}
	for k := range all {
		if here[all[k].Agent] {
			continue // a stay that came since goes on with its journal
		}
		a, err := assigned(all[k].Assigned)
		if err != nil {
			s.log.Error("an agent's stay cannot be read", "agent", all[k].Agent, "err", err)
			continue
		}
		here[all[k].Agent] = true
		y := s.stay(a)
		y.begun = true
		s.add(y)
	}
	for _, b := range boxes {
		if !here[b.Agent] {
			s.works.Go(func() { s.remove(b) })
		}
	}
	s.works.Go(func() {
		if err := db.Sweep(time.Now().Add(-kept)); err != nil {
			s.log.Warn("old journals", "err", err)
		}
		s.tidy(db)
	})
	return nil
}

// remove ends a box whose agent has no use for it.
func (s *Service) remove(b *keeper.Box) {
	b.End()
	if err := b.Remove(); err != nil {
		s.log.Warn("a box is left", "box", b.ID, "err", err)
	}
}

// tidy deletes the long talks of agents that have no journal here any more.
func (s *Service) tidy(db *disk.Store) {
	es, _ := os.ReadDir(s.talks())
	for _, e := range es {
		if has, err := db.Has(strings.TrimSuffix(e.Name(), ".md")); err == nil && !has {
			_ = os.Remove(filepath.Join(s.talks(), e.Name()))
		}
	}
}

// Close leaves everything to the next daemon. The keepers go on.
func (s *Service) Close() {
	s.mu.Lock()
	if s.end == nil {
		s.mu.Unlock()
		return
	}
	s.end() // nothing is added from here on
	s.mu.Unlock()
	over := make(chan struct{})
	go func() { s.works.Wait(); close(over) }()
	select {
	case <-over:
	case <-time.After(20 * time.Second):
		s.log.Warn("the agents are left in the middle of something")
	}
	s.opens.Lock()
	defer s.opens.Unlock()
	if s.db != nil {
		s.gate.close()
		s.db.Close()
		s.db, s.gate = nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stays = nil
}

// add has a stay begin, or go on.
func (s *Service) add(y *stay) {
	for _, o := range s.stays {
		if o.agent == y.agent {
			y.before, y.heir = append(y.before, o), true
			o.replaced()
		}
	}
	s.stays[y.id] = y
	s.works.Go(y.live)
}

var errOldSide = errors.New("the project's machine has an older version of the app. It updates itself: start the thread again after that")

// Assigned is a stay for this computer. One that is here already only takes what is new to it.
func (s *Service) Assigned(a *pb.RunAssigned) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.life == nil || s.life.Err() != nil {
		return // the project side says it again
	}
	if a.Agent == nil { // of before 1.30: without an answer it would wait for good
		y := s.stay(a)
		s.works.Go(func() { defer y.end(); y.fail(errOldSide) })
		return
	}
	if y := s.stays[a.Run.Id]; y != nil {
		y.take(a.Agent.Items)
		return
	}
	y := s.stay(a)
	y.items = items(a.Agent.Items)
	s.add(y)
}

func (s *Service) find(run string) *stay {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stays[run]
}

// Input is all that waits for an agent.
func (s *Service) Input(in *pb.RunInput) {
	if y := s.find(in.Run); y != nil {
		y.take(in.Items)
	}
}

// Cancel says that the project side ended a stay, and why.
func (s *Service) Cancel(run, why string) {
	if y := s.find(run); y != nil {
		y.cancel(why)
	}
}

// PushBranch pushes the work of a stay as a branch.
func (s *Service) PushBranch(ctx context.Context, b *pb.RunPushBranch) {
	if y := s.find(b.Run); y != nil {
		y.push(ctx, b)
	}
}

// IDs are the stays that are not over, as far as the project side knows, for the heartbeat.
func (s *Service) IDs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := make([]string, 0, len(s.stays))
	for id := range s.stays {
		ids = append(ids, id)
	}
	return ids
}

// Busy says that an agent of the thread works on this computer: its folder is the agent's until it is done.
func (s *Service) Busy(thread string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, y := range s.stays {
		if y.a.Thread.GetId() == thread && y.busy.Load() {
			return true
		}
	}
	return false
}

// Coordinates is how many coordinators work here now.
func (s *Service) Coordinates() (n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, y := range s.stays {
		if y.coordinates() && y.busy.Load() {
			n++
		}
	}
	return n
}

// Online says that there is a new connection. The project side may have other records than before, and is asked how much
// of each journal it has.
func (s *Service) Online() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, y := range s.stays {
		y.do(func(l *life) error { l.post.probe(); return nil })
	}
}

// End ends every agent here for good, with the keepers that Close leaves: nobody takes what they do any more. Their
// journals stay.
func (s *Service) End() {
	s.over(func(*stay) bool { return true })
	s.Close()
	boxes, err := keeper.Boxes(s.boxes())
	if err != nil {
		s.log.Warn("the boxes that are left here", "err", err)
	}
	var ends sync.WaitGroup
	for _, b := range boxes {
		ends.Go(func() { s.remove(b) })
	}
	ends.Wait()
}

// over ends the stays that which picks, and says whether they are gone.
func (s *Service) over(which func(*stay) bool) bool {
	s.mu.Lock()
	var its []*stay
	for _, y := range s.stays {
		if which(y) {
			its = append(its, y)
			y.replaced()
		}
	}
	s.mu.Unlock()
	end := time.After(time.Minute)
	for _, y := range its {
		select {
		case <-y.gone:
		case <-end:
			s.log.Warn("an agent does not end", "run", y.id)
			return false
		}
	}
	return true
}

// Forget ends the agents of a deleted project and deletes their journals.
func (s *Service) Forget(project string) {
	if !s.over(func(y *stay) bool { return y.a.Thread.GetProject() == project }) {
		return
	}
	if _, err := os.Stat(s.journals()); err != nil {
		return
	}
	db, err := s.store()
	if err == nil {
		err = db.Forget(project)
	}
	if err != nil {
		s.log.Warn("the journals of a deleted project are left", "project", project, "err", err)
		return
	}
	s.tidy(db)
}
