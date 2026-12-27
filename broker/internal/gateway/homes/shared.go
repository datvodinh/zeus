package homes

import (
	"context"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	"example.com/app/broker/internal/gateway/homes/kept"
	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// share places a computer's event on a shared stream and keeps it (homes/kept); origin is its seq in that computer's
// log, 0 for the broker's own word. A live event that skips one is not taken: share reports the gap for readShared,
// whose reads (read) are folded and may skip.
func (s *Service) share(ctx context.Context, machine, stream string, ev *pb.StreamEvent, origin uint64, read bool) (gap bool) {
	if s.deletedEvent(ctx, ev) {
		return false
	}
	stranger := origin != 0 && (s.strangerMachine(ctx, ev) || s.elsewhere(ctx, machine, aboutProject(ev)))
	s.sharing.Lock()
	defer s.sharing.Unlock()
	if origin != 0 {
		have := s.shared.Mark(machine, stream)
		if origin <= have {
			return false
		}
		if !read && origin != have+1 {
			return true
		}
	}
	if stranger {
		s.shared.SetMark(ctx, machine, stream, origin)
		return false
	}
	ev = proto.Clone(ev).(*pb.StreamEvent)
	shown := s.shared.Shown(kept.Row{Stream: stream, Machine: machine, Event: ev})
	if _, err := s.log.Pass(ctx, stream, shown); err != nil {
		s.logger.Error("pass a computer's event", "stream", stream, "err", err)
		return false
	}
	ev.Stream, ev.Seq = stream, shown.Seq
	s.shared.Keep(ctx, stream, machine, ev, origin)
	return false
}

// Kept are the events of projects on their computers on a shared stream after seq `after` up to `upto`, in order:
// the latest of each item.
func (s *Service) Kept(stream string, after, upto uint64) []*pb.StreamEvent {
	s.sharing.Lock()
	defer s.sharing.Unlock()
	return s.shared.Between(stream, after, upto)
}

// LoadShared reads what the broker kept of the shared streams before it stopped, and tells the apps that every
// project on a computer is away until its computer connects and says otherwise. It runs once, at start.
func (s *Service) LoadShared(ctx context.Context) error {
	s.sharing.Lock()
	err := s.shared.Load(ctx)
	s.sharing.Unlock()
	if err != nil {
		return err
	}
	for _, pr := range s.AwayProjects(ctx) {
		ev := &pb.StreamEvent{Id: "p:" + pr.Id, Kind: "project.changed", Body: &pb.StreamEvent_ProjectChanged{ProjectChanged: &pb.ProjectChanged{Project: pr}}}
		s.share(ctx, pr.CoordinatorMachine, s.projects, ev, 0, false)
	}
	return nil
}

// Shared says whether every project writes to the stream.
func (s *Service) Shared(stream string) bool { return s.sharedStreams[stream] }

// ofProject picks the stored events of a shared stream that are about project $1: its row, its approvals, its
// questions.
const ofProject = `$1 IN (body->'projectChanged'->'project'->>'id', body->'approvalRequested'->'approval'->>'project',
	body->'approvalResolved'->'approval'->>'project', body->'question'->>'project')`

// Arrived has a computer say everything about a project that just came to it (its row, its Inbox items), and then
// removes what the broker stored of the project on the shared streams: from now on that computer tells it.
func (s *Service) Arrived(ctx context.Context, machine, project string) error {
	if _, err := s.Ask(ctx, machine, &pb.HostFrame{Kind: tunnel.KindMoveDone, Body: []byte(project)}); err != nil {
		return err
	}
	streams := make([]string, 0, len(s.sharedStreams))
	for st := range s.sharedStreams {
		streams = append(streams, st)
	}
	_, err := s.pool.Exec(ctx, `DELETE FROM events WHERE stream = ANY($2) AND `+ofProject, project, streams)
	return err
}

// settle does Arrived for each project on a computer of which the broker still stores shared events: one that came
// there before the broker stopped storing them, or whose arrival was cut short.
func (s *Service) settle(ctx context.Context, machine string) {
	streams := make([]string, 0, len(s.sharedStreams))
	for st := range s.sharedStreams {
		streams = append(streams, st)
	}
	rows, err := s.pool.Query(ctx, `SELECT h.project_id FROM project_homes h WHERE h.machine_id = $1 AND EXISTS (
		SELECT 1 FROM events WHERE stream = ANY($2) AND h.project_id IN (body->'projectChanged'->'project'->>'id',
			body->'approvalRequested'->'approval'->>'project', body->'approvalResolved'->'approval'->>'project', body->'question'->>'project'))`, machine, streams)
	if err != nil {
		return
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return
	}
	for _, id := range ids {
		if err := s.Arrived(ctx, machine, id); err != nil {
			s.logger.Warn("a project's stored Inbox not handed to its computer", "project", id, "err", err)
		}
	}
}

// readShared takes what a computer's own shared streams hold that the broker has not: all of it after the broker
// started, what it missed otherwise.
func (s *Service) readShared(ctx context.Context, machine string) {
	s.reading.Lock()
	defer s.reading.Unlock()
	s.settle(ctx, machine)
	for stream := range s.sharedStreams {
		s.sharing.Lock()
		before := s.shared.Mark(machine, stream)
		s.sharing.Unlock()
		head, err := s.Head(ctx, machine, stream)
		if err != nil {
			return
		}
		s.sharing.Lock()
		// The mark from before the read: a live event taken while the head was read moves the mark past it.
		if head < before {
			// Its records are not the ones the broker read before.
			s.shared.SetMark(ctx, machine, stream, 0)
		}
		have := s.shared.Mark(machine, stream)
		s.sharing.Unlock()
		if head == have {
			continue
		}
		evs, err := s.Replay(ctx, machine, stream, have, head)
		if err != nil {
			return
		}
		for _, ev := range evs {
			origin := ev.Seq
			if pr := ev.GetProjectChanged().GetProject(); pr != nil {
				s.heard(ctx, machine, pr)
			}
			s.share(ctx, machine, stream, ev, origin, true)
		}
		s.sharing.Lock()
		s.shared.SetMark(ctx, machine, stream, max(s.shared.Mark(machine, stream), head))
		s.sharing.Unlock()
	}
}

// Scrub takes the words of the last message out of every project row the broker stored before it stopped keeping
// them. It runs once at start and changes nothing after the first time.
func (s *Service) Scrub(ctx context.Context) {
	rows, err := s.pool.Query(ctx, `SELECT project_id, project FROM project_homes WHERE project IS NOT NULL`)
	if err != nil {
		return
	}
	type stored struct {
		ID   string
		Body []byte
	}
	all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[stored])
	if err != nil {
		return
	}
	for _, r := range all {
		pr := &pb.Project{}
		if proto.Unmarshal(r.Body, pr) != nil || pr.LastMessage == nil || (pr.LastMessage.Text == "" && pr.LastMessage.ThreadTitle == "") {
			continue
		}
		pr.LastMessage.Text, pr.LastMessage.ThreadTitle = "", ""
		if body, err := proto.Marshal(pr); err == nil {
			_, _ = s.pool.Exec(ctx, `UPDATE project_homes SET project = $2 WHERE project_id = $1`, r.ID, body)
		}
	}
}
