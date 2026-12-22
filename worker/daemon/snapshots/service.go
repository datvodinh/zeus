package snapshots

import (
	"context"
	"sync"
	"time"

	"example.com/app/shared/media"
)

// Config is what the service needs from the computer and the broker link.
type Config struct {
	Rules Rules
	// Poll is how often the screen is read for use and lock.
	Poll time.Duration
	// Can says why this computer cannot take pictures now (platform, display, wayland, permission), empty when it can.
	Can func() string
	// Read says whether the screen is in use and locked; an error is "cannot tell", which takes no picture.
	Read func() (Reading, error)
	// Take is one picture of the screen.
	Take func() (media.Still, error)
	// Send hands a picture to the broker; Report says where the pictures stand (on or unavailable, and why). Their
	// context ends with Off, so nothing waits for a broker that is away and goes out late.
	Send   func(context.Context, media.Still)
	Report func(ctx context.Context, state, reason string)
	Now    func() time.Time
}

// Service takes the pictures while the broker says on.
type Service struct {
	cfg Config

	mu     sync.Mutex
	ctx    context.Context //nolint:containedctx // the run On started; Off ends it
	cancel context.CancelFunc
	state  [2]string
}

func New(cfg Config) *Service {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Service{cfg: cfg}
}

// On starts taking pictures, or says again where they stand when it already does. It never blocks: reports and
// pictures go out from its own goroutine, since On runs on the socket's reader.
func (s *Service) On() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		st := s.state
		go s.cfg.Report(s.ctx, st[0], st[1])
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.ctx, s.cancel, s.state = ctx, cancel, [2]string{"on", ""}
	go s.run(ctx)
}

// Off stops at once: the switch went off, or the connection to the broker ended, which says on again when it is back. A picture being sent at that moment is dropped by the broker, which has the switch off too.
func (s *Service) Off() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
}

func (s *Service) set(ctx context.Context, state, reason string) {
	s.mu.Lock()
	changed := ctx.Err() == nil && s.state != [2]string{state, reason}
	if changed {
		s.state = [2]string{state, reason}
	}
	s.mu.Unlock()
	if changed {
		s.cfg.Report(ctx, state, reason)
	}
}

func (s *Service) run(ctx context.Context) {
	if why := s.cfg.Can(); why != "" {
		s.set(ctx, "unavailable", why)
	} else {
		s.cfg.Report(ctx, "on", "")
	}
	var last time.Time
	tick := time.NewTicker(s.cfg.Poll)
	defer tick.Stop()
	for {
		if why := s.cfg.Can(); why != "" {
			s.set(ctx, "unavailable", why)
		} else if s.due(last) {
			if still, err := s.cfg.Take(); err != nil {
				s.set(ctx, "unavailable", "display")
			} else if ctx.Err() == nil {
				last = s.cfg.Now()
				s.set(ctx, "on", "")
				s.cfg.Send(ctx, still)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (s *Service) due(last time.Time) bool {
	in, err := s.cfg.Read()
	return err == nil && s.cfg.Rules.Take(s.cfg.Now().Sub(last), !last.IsZero(), in)
}
