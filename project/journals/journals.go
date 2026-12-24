// Package journals is the project's side of its agents: the copy of each one's journal, what was said to it and is in no
// line of that yet, and the calls of our tools in it. The journal itself is on the computer that has the agent
// (docs/projects/durable-core).
package journals

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/text"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Core is the core (projects.core, runs.core) whose agents have a journal.
const Core = 1

// On says whether a project's agents have a journal on a machine. Daemons of before 1.30 say that they keep some, but
// know less of them than an agent is told now, so they are given none.
func On(pr store.Project, m store.Machine) bool {
	return pr.Core == Core && computers.FactsOf(m).AllAgents
}

// Host is what journals needs from the rest of the project side.
type Host interface {
	// Answered: a call of an agent has its answer. No run may have the agent by then.
	Answered(ctx context.Context, agent string)
}

// Service keeps them in the project's records. One process has those at a time, so who waits for what is in its memory.
type Service struct {
	q    *store.Queries
	pool *pgxpool.Pool
	log  *eventlog.Log
	host Host

	mu    sync.Mutex
	turns map[string]*sync.Mutex   // agent -> held by the one whose lines are stored
	news  map[string]chan struct{} // agent -> closed when its journal is another
	works map[string]*work         // agent and call -> carried out now
}

func New(q *store.Queries, pool *pgxpool.Pool, log *eventlog.Log, host Host) *Service {
	return &Service{
		q: q, pool: pool, log: log, host: host,
		turns: map[string]*sync.Mutex{}, news: map[string]chan struct{}{}, works: map[string]*work{},
	}
}

// Journal is what the project has of an agent's journal, and what waits for the agent.
type Journal struct {
	Agent string
	// Run has the agent: nobody else adds to its journal. There is none when it let the agent go.
	Run string
	// N lines are here. The last turn that ended did so in line Ended, and then the agent still wanted the results of the
	// calls Waits.
	N, Ended uint64
	Waits    []string
	// Idle: the agent has done all that it was given.
	Idle bool
	// Mail is what was said to it and is in no line, in order.
	Mail []*pb.AgentItem
}

// Wants says that something waits which the agent has a turn for.
func (j *Journal) Wants() bool { return slices.ContainsFunc(j.Mail, wantsTurn) }

// Reason is why the last turn that ended did (TurnEnd.reason).
func (s *Service) Reason(ctx context.Context, j *Journal) (string, error) {
	rows, err := s.q.JournalLines(ctx, store.JournalLinesParams{Agent: j.Agent, N: int64(j.Ended) - 1, Limit: 1})
	l := &pb.AgentLine{}
	if err == nil && len(rows) > 0 {
		err = proto.Unmarshal(rows[0], l)
	}
	return l.Event.GetTurnEnd().GetReason(), err
}

// Began says that a run has written to its agent's journal: what then still waits came too late for it.
func (s *Service) Began(ctx context.Context, agent, run string) bool {
	last, err := s.q.LastLineRun(ctx, agent)
	return err == nil && last == run
}

func wantsTurn(i *pb.AgentItem) bool { return i.Do == "" || i.Do == GoOn }

// What an item asks for, beside a text to read and act on (AgentItem.do).
const (
	Stop   = "stop"
	Model  = "model"
	GoOn   = "go on"
	Settle = "settle"
	Talk   = "talk"
)

var jsonIn = protojson.UnmarshalOptions{DiscardUnknown: true}

// Read is an agent's journal as it is now. One that has none yet has an empty one.
func (s *Service) Read(ctx context.Context, agent string) (*Journal, error) {
	return Read(ctx, s.q, agent)
}

// Read is the same in a transaction.
func Read(ctx context.Context, q *store.Queries, agent string) (*Journal, error) {
	r, err := q.GetJournal(ctx, agent)
	if errors.Is(err, pgx.ErrNoRows) {
		return &Journal{Agent: agent, Idle: true}, nil
	} else if err != nil {
		return nil, err
	}
	return with(ctx, q, &r)
}

func with(ctx context.Context, q *store.Queries, r *store.AgentJournal) (*Journal, error) {
	j := &Journal{Agent: r.Agent, Run: r.Run, N: uint64(r.N), Ended: uint64(r.Ended), Waits: r.Waits, Idle: r.Idle}
	rows, err := q.ListMail(ctx, r.Agent)
	for _, m := range rows {
		i := &pb.AgentItem{}
		if err := jsonIn.Unmarshal(m.Item, i); err != nil {
			return nil, err
		}
		j.Mail = append(j.Mail, i)
	}
	return j, err
}

// Open is Read in a transaction that nobody changes the journal beside.
func Open(ctx context.Context, q *store.Queries, project, agent string) (*Journal, error) {
	r, err := q.OpenJournal(ctx, store.OpenJournalParams{Agent: agent, ProjectID: project})
	if err != nil {
		return nil, err
	}
	return with(ctx, q, &r)
}

// Give lets run have the agent: from here on only that one adds to its journal. Changed has to follow the commit.
func Give(ctx context.Context, q *store.Queries, agent, run string) error {
	return q.GiveJournal(ctx, store.GiveJournalParams{Agent: agent, Run: run})
}

// LetGo says that run adds nothing more to its agent's journal. Nobody has the agent then, unless it is another one's.
func (s *Service) LetGo(ctx context.Context, agent, run string) error {
	defer s.Changed(agent)
	return s.q.LetJournalGo(ctx, store.LetJournalGoParams{Agent: agent, Run: run})
}

// Say puts items at the end of what waits for an agent. One that is said twice waits once.
func (s *Service) Say(ctx context.Context, project, agent string, items ...*pb.AgentItem) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return Say(ctx, s.q.WithTx(tx), project, agent, items...) })
}

// Say is the same in a transaction.
func Say(ctx context.Context, q *store.Queries, project, agent string, items ...*pb.AgentItem) error {
	if _, err := q.OpenJournal(ctx, store.OpenJournalParams{Agent: agent, ProjectID: project}); err != nil {
		return err
	}
	for _, i := range items {
		b, err := pack(i)
		if err != nil {
			return err
		}
		if err := q.PutMail(ctx, store.PutMailParams{Agent: agent, ID: i.Id, Item: b}); err != nil {
			return err
		}
	}
	return nil
}

// SayFirst puts items before everything that waits, in a transaction.
func SayFirst(ctx context.Context, q *store.Queries, agent string, items ...*pb.AgentItem) error {
	for _, i := range slices.Backward(items) {
		b, err := pack(i)
		if err != nil {
			return err
		}
		if err := q.PutMailFirst(ctx, store.PutMailFirstParams{Agent: agent, ID: i.Id, Item: b}); err != nil {
			return err
		}
	}
	return nil
}

// pack is a message as the records have it. Postgres takes no NUL.
func pack(m proto.Message) ([]byte, error) {
	m = proto.Clone(m)
	text.InMessage(m.ProtoReflect(), noNul)
	return protojson.Marshal(m)
}

func noNul(s string) string { return strings.ReplaceAll(s, "\x00", "�") }

// Take has items wait no longer: they are not wanted any more, or somebody else gives them to the agent.
func Take(ctx context.Context, q *store.Queries, agent string, items ...*pb.AgentItem) error {
	ids := make([]string, len(items))
	for k, i := range items {
		ids[k] = i.Id
	}
	return q.DropMail(ctx, store.DropMailParams{Agent: agent, Ids: ids})
}

// Send sends the computer that has an agent, in a run, all that waits for it, always from the first item on. What it has
// already it leaves. One that is away gets it with its first word of the run.
func (s *Service) Send(ctx context.Context, d *computers.Machine, agent, run string) {
	if d == nil || run == "" {
		return
	}
	if j, err := s.Read(ctx, agent); err == nil && j.Run == run && len(j.Mail) > 0 {
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunInput{RunInput: &pb.RunInput{Run: run, Items: j.Mail}}})
	}
}

// Lock has the lines of an agent stored by one at a time, with what follows from them.
func (s *Service) Lock(agent string) (unlock func()) {
	s.mu.Lock()
	m := s.turns[agent]
	if m == nil {
		m = &sync.Mutex{}
		s.turns[agent] = m
	}
	s.mu.Unlock()
	m.Lock()
	return m.Unlock
}

// News are those of these lines that the journal does not have, up to a gap. It is an error when the others are not what
// it has: the disk of the computer that has the agent was put back, so another run has to begin with the lines from here.
// The last one that is here too says it all.
func (s *Service) News(ctx context.Context, j *Journal, lines []*pb.AgentLine) (news []*pb.AgentLine, err error) {
	k := len(lines) - 1
	for k >= 0 && lines[k].N > j.N {
		k--
	}
	if k >= 0 && lines[k].N > 0 {
		rows, err := s.q.JournalLines(ctx, store.JournalLinesParams{Agent: j.Agent, N: int64(lines[k].N) - 1, Limit: 1})
		if err != nil {
			return nil, err
		}
		l := &pb.AgentLine{}
		if len(rows) == 0 || proto.Unmarshal(rows[0], l) != nil || l.Run != lines[k].Run || !bytes.Equal(l.Body, lines[k].Body) {
			return nil, errOther
		}
	}
	for _, l := range lines {
		if l.N == j.N+uint64(len(news))+1 {
			news = append(news, l)
		}
	}
	return news, nil
}

// Store adds the next lines to a journal, and evs, which the apps are shown of them, to stream, with what also writes, if
// it is set: all of it or nothing. What the lines show as received waits no longer. Pictures have to be out of the lines
// by then.
func (s *Service) Store(ctx context.Context, j *Journal, lines []*pb.AgentLine, stream string, evs []*pb.StreamEvent, also func(*store.Queries) error) error {
	next, got := *j, []string{}
	runs, bodies := make([]string, len(lines)), make([][]byte, len(lines))
	for k, l := range lines {
		b, err := proto.Marshal(l)
		if err != nil {
			return err
		}
		runs[k], bodies[k], next.N, next.Idle = l.Run, b, l.N, !l.More
		if l.Got != "" {
			got = append(got, l.Got)
			next.Mail = slices.DeleteFunc(slices.Clone(next.Mail), func(i *pb.AgentItem) bool { return i.Id == l.Got })
		}
		if l.Over != nil {
			next.Ended, next.Waits = l.N, l.Over.Waits
		}
	}
	_, err := s.log.AppendManyWith(ctx, stream, evs, func(q *store.Queries) error {
		n, err := q.AdvanceJournal(ctx, store.AdvanceJournalParams{
			Agent: j.Agent, Run: j.Run, After: int64(j.N), Upto: int64(next.N), Ended: int64(next.Ended), Waits: text.NonNil(next.Waits), Idle: next.Idle,
		})
		if err == nil && n == 0 {
			return errMoved
		}
		if err != nil {
			return err
		}
		if err := q.AddJournalLines(ctx, store.AddJournalLinesParams{Agent: j.Agent, After: int64(j.N), Runs: runs, Lines: bodies, Count: int32(len(lines))}); err != nil {
			return err
		}
		if also != nil {
			if err := also(q); err != nil {
				return err
			}
		}
		if next.Ended != j.Ended {
			if err := q.DropCalls(ctx, store.DropCallsParams{Agent: j.Agent, Ended: int64(next.Ended), Waits: text.NonNil(next.Waits)}); err != nil {
				return err
			}
		}
		if len(got) == 0 {
			return nil
		}
		if err := q.DropMail(ctx, store.DropMailParams{Agent: j.Agent, Ids: got}); err != nil {
			return err
		}
		return q.GotAnswers(ctx, store.GotAnswersParams{Agent: j.Agent, Ids: got})
	})
	if err != nil {
		return err
	}
	*j = next
	s.Changed(j.Agent)
	return nil
}

// Changed wakes who waits for an agent's journal to be another: it has more lines, or another run has it.
func (s *Service) Changed(agent string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c := s.news[agent]; c != nil {
		close(c)
		delete(s.news, agent)
	}
}

// next is closed by the next Changed.
func (s *Service) next(agent string) <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.news[agent]
	if c == nil {
		c = make(chan struct{})
		s.news[agent] = c
	}
	return c
}

// A page of a journal ends after one of these.
const (
	pageLines = 2000
	pageBytes = 4 << 20
)

// Page are the lines after one, for a computer that gets the agent.
func (s *Service) Page(ctx context.Context, agent string, after uint64) (*pb.AgentLines, error) {
	rows, err := s.q.JournalLines(ctx, store.JournalLinesParams{Agent: agent, N: int64(after), Limit: pageLines})
	if err != nil {
		return nil, err
	}
	out, size := &pb.AgentLines{More: len(rows) == pageLines}, 0
	for _, b := range rows {
		if size > 0 && size+len(b) > pageBytes {
			out.More = true
			break
		}
		l := &pb.AgentLine{}
		if err := proto.Unmarshal(b, l); err != nil {
			return nil, err
		}
		out.Lines, size = append(out.Lines, l), size+len(b)
	}
	return out, nil
}
