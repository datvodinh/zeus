package side

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/project/projects"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

// projectsHost is what the projects package may use from the rest of the broker.
type projectsHost struct{ s *Side }

func (h projectsHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.Emit(ctx, stream, ev)
}

func (h projectsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.Audit(ctx, actor, action, detail)
}

func (h projectsHost) MachineOnline(machine string) bool { return h.s.online.Is(machine) }

// CheckHost refuses a computer that cannot run a coordinator.
func (h projectsHost) CheckHost(ctx context.Context, machine string) error {
	m, err := h.s.q.GetMachine(ctx, machine)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		// Not an answer about the computer: the records could not be read.
		return fmt.Errorf("read machine %s: %w", machine, err)
	}
	if err != nil || m.Status != "approved" {
		h.s.logger.Info("not a computer for a coordinator", "machine", machine, "status", m.Status, "found", err == nil)
		return wire.Errf("bad_request", "no such machine")
	}
	if ok, why := computers.CanHost(m, HostHarnesses(h.s.Settings(ctx))); !ok {
		if why == "capability" {
			return wire.Errf("bad_request", "%s only answers commands: it cannot run a coordinator", m.Name)
		}
		return wire.Errf("bad_request", "%s has none of the agents that run your projects", m.Name)
	}
	return nil
}

// CheckHost refuses a computer that cannot run a coordinator, as a new project's would be.
func (s *Side) CheckHost(ctx context.Context, machine string) error {
	return projectsHost{s}.CheckHost(ctx, machine)
}

func (h projectsHost) SteppedUp(ctx context.Context, id who.Identity) bool {
	return h.s.stepUp.SteppedUp(ctx, id)
}

func (h projectsHost) OnceWaiting(ctx context.Context, project string) []string {
	asks, err := h.s.Inbox.MachineAsks(ctx, project)
	if err != nil {
		h.s.logger.Error("which machines wait for a thread", "project", project, "err", err)
	}
	return asks.Once()
}

// MachinesSet follows a change of the project's machines from its settings.
func (h projectsHost) MachinesSet(ctx context.Context, project, by string, allowed, revoked []string) {
	if len(revoked) > 0 {
		h.s.Hub.EndAccess(ctx, project, revoked)
	}
	if pr, err := h.s.q.GetProject(ctx, project); err == nil && len(allowed) > 0 {
		h.s.Inbox.MachinesAllowed(ctx, project, by, func(m string) bool { return slices.Contains(pr.Machines, m) })
	}
	go h.s.Hub.ReplacePaused(context.WithoutCancel(ctx))
}

// StopRun ends a run of a project that is being deleted.
func (h projectsHost) StopRun(ctx context.Context, machine, run string) {
	h.s.Hub.StopRun(ctx, machine, run, "deleted")
}

// DeleteProject deletes an archived project these records hold: its runs end, its rows and blobs go and
// project.removed goes out. The repository stays. The broker checked the step-up before it asked.
func (s *Side) DeleteProject(ctx context.Context, id string) error {
	return s.Projects.Delete(ctx, id, projects.Records{Pool: s.pool, Blobs: s.blobs})
}

// RemoveProject is DeleteProject for a project the broker deleted while this computer was away: it is not asked
// again whether the project is archived.
func (s *Side) RemoveProject(ctx context.Context, id string) error {
	return s.Projects.Remove(ctx, id, projects.Records{Pool: s.pool, Blobs: s.blobs})
}

func (h projectsHost) HostMoved(ctx context.Context, project, from, to string) {
	h.s.Coordinator.HostMoved(ctx, project)
	h.s.control.MachinesChanged(ctx, from, to)
}

// hostHarnesses are the harnesses the coordinator may run on, in the order you set.
func HostHarnesses(st *pb.Settings) []string {
	out := make([]string, 0, len(st.CoordinatorHosts))
	for _, h := range st.CoordinatorHosts {
		out = append(out, h.Harness)
	}
	return out
}

// filesHost is what the files package may use from the rest of the broker.
type filesHost struct{ s *Side }

func (h filesHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.Emit(ctx, stream, ev)
}

func (h filesHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.Audit(ctx, actor, action, detail)
}

func (h filesHost) TimeZone(ctx context.Context) *time.Location { return h.s.TimeZone(ctx) }

func (h filesHost) CertMachine(r *http.Request) (string, int, string) {
	return h.s.control.CertMachine(r)
}

// artifactsHost is what artifacts need: the files' host, the threads a comment wakes and the coordinator a
// proposal wakes.
type artifactsHost struct{ filesHost }

func (h artifactsHost) Deliver(ctx context.Context, thread, msg, trust string, steer bool) {
	h.s.Hub.Deliver(ctx, thread, msg, trust, steer)
}

func (h artifactsHost) Wake(ctx context.Context, project, kind, env string) {
	h.s.wake(ctx, project, kind, env)
}

func (h artifactsHost) Envelope(kind, id, from, trust, name, text string) string {
	return Envelope(kind, id, from, trust, name, text)
}

// Repository checks, or makes and checks, the GitHub repository a project names.
func (h projectsHost) Repository(ctx context.Context, repo string, makeIt bool) error {
	return h.s.Forge.Repository(ctx, repo, makeIt)
}

// ReadableSet follows repositories added to what the project reads in its settings.
func (h projectsHost) ReadableSet(ctx context.Context, who who.Identity, project string, readable []string) {
	h.s.Inbox.RepositoriesAllowed(ctx, who, project, readable)
}

// Readable checks a GitHub repository a project's agents are to read.
func (h projectsHost) Readable(ctx context.Context, repo string) error {
	return h.s.Forge.Readable(ctx, repo)
}
