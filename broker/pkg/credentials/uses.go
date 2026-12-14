package credentials

import (
	"context"
	"slices"

	"example.com/app/broker/pkg/auth"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// Allow notes where a connection is allowed (D25). Only a connection is noted: the GitHub token is never one.
func (s *Service) Allow(ctx context.Context, at seam.ConnectionAt, name string) {
	if name == "" || at.Project == "" || (at.Thread == "") == (at.Schedule == "") {
		return
	}
	_ = s.q.AllowConnection(ctx, store.AllowConnectionParams{
		Name: name, ThreadID: at.Thread, ScheduleID: at.Schedule, ProjectID: at.Project, ProjectName: at.ProjectName, Title: at.Title,
	})
}

// Release ends every connection noted for a thread or a schedule.
func (s *Service) Release(ctx context.Context, at seam.ConnectionAt) {
	switch {
	case at.Thread != "":
		_ = s.q.ReleaseThreadUses(ctx, store.ReleaseThreadUsesParams{ThreadID: at.Thread})
	case at.Schedule != "":
		_ = s.q.ReleaseScheduleUses(ctx, at.Schedule)
	}
}

// fillAllowed lists each connection's threads and schedules. A thread is running while a live lease of it belongs to
// a run that its computer says is going on: a lease is recorded for an hour, longer than many runs.
func (s *Service) fillAllowed(ctx context.Context, cs []*pb.CredentialInfo, leases []store.ListLiveLeasesRow) {
	uses, err := s.q.ListConnectionUses(ctx)
	if err != nil {
		return
	}
	for _, c := range cs {
		if c.Kind != "connection" {
			continue
		}
		for _, u := range uses {
			if u.Name != c.Name {
				continue
			}
			c.Allowed = append(c.Allowed, &pb.ConnectionUse{
				Thread: u.ThreadID, Schedule: u.ScheduleID, Project: u.ProjectID, ProjectName: u.ProjectName,
				Title: u.Title, SinceMs: pgval.Ms(u.Since), Running: u.ThreadID != "" && s.running(ctx, leases, c.Name, u.ThreadID),
			})
		}
	}
}

func (s *Service) running(ctx context.Context, leases []store.ListLiveLeasesRow, name, thread string) bool {
	for _, l := range leases {
		if l.Kind != "connection" || l.Name != name || l.ThreadID != thread {
			continue
		}
		if r, err := s.host.Run(ctx, l.RunID); err == nil && slices.Contains([]string{"starting", "running"}, r.State) {
			return true
		}
	}
	return false
}

// Disallow takes a connection away from one thread, or from every thread when thread is empty (D26): each thread's
// computer revokes its approval and stops its run, so the thread asks again. Schedules keep it.
func (s *Service) Disallow(ctx context.Context, who auth.Identity, d *pb.CredentialDisallow) error {
	if d.Name == "" {
		return bad("name the connection")
	}
	uses, err := s.q.ThreadUsesOf(ctx, store.ThreadUsesOfParams{Name: d.Name, Thread: d.Thread})
	if err != nil {
		return err
	}
	if d.Thread != "" && len(uses) == 0 {
		uses = append(uses, store.ConnectionUse{Name: d.Name, ThreadID: d.Thread})
	}
	for _, u := range uses {
		if err := s.disallowThread(ctx, d.Name, u.ThreadID); err != nil {
			return err
		}
	}
	s.host.Audit(ctx, who.UserID, "credential.disallow", map[string]string{"name": d.Name, "thread": d.Thread})
	return nil
}

func (s *Service) disallowThread(ctx context.Context, name, thread string) error {
	if err := s.host.Disallow(ctx, thread, name); err != nil {
		return err
	}
	_, _ = s.q.RevokeThreadLeases(ctx, store.RevokeThreadLeasesParams{Name: name, ThreadID: thread})
	return s.q.ReleaseThreadUses(ctx, store.ReleaseThreadUsesParams{ThreadID: thread, Name: name})
}

// forget is the first half of Delete Connection (D29): every thread loses it, and every schedule that names it no
// longer does. A computer that is not on keeps its approval, which leases nothing once the connection is gone.
func (s *Service) forget(ctx context.Context, name string) error {
	uses, err := s.q.DeleteConnectionUses(ctx, name)
	if err != nil {
		return err
	}
	for _, u := range uses {
		if u.ThreadID != "" {
			_ = s.host.Disallow(ctx, u.ThreadID, name)
		} else {
			_ = s.host.DropFromSchedules(ctx, u.ProjectID, name)
		}
	}
	return nil
}
