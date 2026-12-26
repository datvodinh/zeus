package server

import (
	"context"
	"fmt"
	"time"

	"example.com/app/broker/internal/worker/alive"
)

// housekeepingMax is how long one round of the housekeeping may take: a round is quick, but once an hour it shrinks
// old events.
const housekeepingMax = 15 * time.Minute

// Run starts the workspace's own work: its timers, and what it does for the computers that connect.
func (s *Server) Run(ctx context.Context) {
	s.kept.Store(time.Now().UnixNano())
	go s.housekeeping(ctx)
}

// housekeeping marks machines offline, expires setup codes and pair cards, and keeps each project's records with
// its coordinator, its standby copy and its backup.
func (s *Server) housekeeping(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	var lastRelease, lastCompact time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		s.kept.Store(time.Now().UnixNano())
		s.daemons.CheckHeartbeats(ctx)
		s.pairing.ExpireCodes(ctx)
		s.cards.Expire(ctx)
		s.homes.Sync(ctx)
		s.clock.Tick(ctx)
		go s.moves.Pass(ctx)
		go s.standby.Pass(ctx)
		go s.backups.Pass(ctx)
		go s.late.Pass(ctx)
		if time.Since(lastRelease) > 30*time.Second {
			lastRelease = time.Now()
			s.installs.ReleaseTick(ctx)
		}
		if time.Since(lastCompact) > time.Hour {
			lastCompact = time.Now()
			s.compact(ctx)
			s.mediaCert()
			go s.dropKeys(ctx) // what the S3 server did not delete as a computer was removed
		}
	}
}

// mediaCert keeps the media process's certificate for this workspace fresh in its data folder.
func (s *Server) mediaCert() {
	if made, err := s.ca.MediaCert(s.cfg.DataDir); err != nil {
		s.logger.Warn("the media process's certificate", "err", err)
	} else if made {
		s.logger.Info("made the media process's certificate")
	}
}

// Needs are what every request to this workspace needs of the broker itself, for it to notice when it is stuck.
func (s *Server) Needs() []alive.Need {
	at := " (" + s.workspace + ")"
	lock := func(what string, take func()) alive.Need {
		return alive.Need{What: what + at, Get: func(context.Context) error { take(); return nil }}
	}
	return []alive.Need{
		lock("the list of computers", func() { s.online.All() }),
		lock("the projects' computers", func() { s.homes.Running("") }),
		lock("the event log's listeners", func() { s.log.Unsubscribe("", nil) }),
		alive.Database("a database connection"+at, s.pool),
		{What: "the housekeeping" + at, Get: func(context.Context) error {
			if quiet := time.Since(time.Unix(0, s.kept.Load())); s.kept.Load() > 0 && quiet > housekeepingMax {
				return fmt.Errorf("the last round began %v ago", quiet.Round(time.Second))
			}
			return nil
		}},
	}
}
