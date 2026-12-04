package homes

import (
	"cmp"
	"context"
	"slices"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/tunnel"
)

// sharedLog is what the broker keeps of the streams every project writes to (the Inbox, the list of projects) for
// the projects that live on a computer (ADR 0007): the latest event of each item, in memory only. Their own log is
// on that computer; the broker gives each event its place among the others and forgets it when it stops. After a
// start it reads them again from each computer.
type sharedLog struct {
	// kept is the latest event of each item by stream and event id, with the seq the broker gave it.
	kept map[string]map[string]*pb.StreamEvent
	// have is the newest seq of a computer's own stream the broker took, by machine and stream.
	have map[[2]string]uint64
}

// share gives an event of a project on a computer its place on a shared stream and keeps it in memory. origin is
// its seq in that computer's own log (0 for what the broker says about such a project itself); an event the broker
// already took is skipped. A live event must be the next one of its computer's stream: when one before it is
// missing it is not taken, and share reports the gap for readShared to fill. read is set for what readShared read,
// which is folded and so skips seqs.
func (s *Service) share(ctx context.Context, machine, stream string, ev *pb.StreamEvent, origin uint64, read bool) (gap bool) {
	s.sharing.Lock()
	defer s.sharing.Unlock()
	key := [2]string{machine, stream}
	if origin != 0 {
		if origin <= s.shared.have[key] {
			return false
		}
		if !read && origin != s.shared.have[key]+1 {
			return true
		}
		s.shared.have[key] = origin
	}
	ev = proto.Clone(ev).(*pb.StreamEvent)
	if _, err := s.log.Pass(ctx, stream, ev); err != nil {
		s.logger.Error("pass a computer's event", "stream", stream, "err", err)
		return gap
	}
	if s.shared.kept[stream] == nil {
		s.shared.kept[stream] = map[string]*pb.StreamEvent{}
	}
	s.shared.kept[stream][ev.Id] = ev
	return gap
}

// Kept are the events of projects on their computers on a shared stream after seq `after` up to `upto`, in order:
// the latest of each item.
func (s *Service) Kept(stream string, after, upto uint64) []*pb.StreamEvent {
	s.sharing.Lock()
	defer s.sharing.Unlock()
	var out []*pb.StreamEvent
	for _, ev := range s.shared.kept[stream] {
		if ev.Seq > after && ev.Seq <= upto {
			out = append(out, ev)
		}
	}
	slices.SortFunc(out, func(a, b *pb.StreamEvent) int { return cmp.Compare(a.Seq, b.Seq) })
	return out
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
		head, err := s.Head(ctx, machine, stream)
		if err != nil {
			return
		}
		key := [2]string{machine, stream}
		s.sharing.Lock()
		if head < s.shared.have[key] {
			// Its records are not the ones the broker read before.
			s.shared.have[key] = 0
		}
		have := s.shared.have[key]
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
				s.SaveProject(ctx, pr)
			}
			s.share(ctx, machine, stream, ev, origin, true)
		}
		s.sharing.Lock()
		s.shared.have[key] = max(s.shared.have[key], head)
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
