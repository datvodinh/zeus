package homes

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// Running says whether the project side on a computer runs and has taken the mirror on its current connection.
func (s *Service) Running(machine string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	h := s.homes[machine]
	return h != nil && h.ready
}

// Ask sends a frame to a computer whose project side runs and returns the body of its answer.
func (s *Service) Ask(ctx context.Context, machine string, f *pb.HostFrame) ([]byte, error) {
	s.mu.Lock()
	h := s.homes[machine]
	s.mu.Unlock()
	if h == nil || !h.ready {
		return nil, &wire.Error{Code: "unavailable", Message: "the project's computer is offline", Reason: "away"}
	}
	return h.tun.Call(ctx, f)
}

// AskFor is Ask with its own wait, for an answer that takes the computer a while.
func (s *Service) AskFor(ctx context.Context, machine string, f *pb.HostFrame, wait time.Duration) ([]byte, error) {
	s.mu.Lock()
	h := s.homes[machine]
	s.mu.Unlock()
	if h == nil || !h.ready {
		return nil, &wire.Error{Code: "unavailable", Message: "the project's computer is offline", Reason: "away"}
	}
	if wait <= 0 {
		return h.tun.Call(ctx, f)
	}
	return h.tun.CallFor(ctx, f, wait)
}

// FromMachine passes a request one of your computers made to the computer whose records hold what it is about, and
// returns that computer's response. It waits as long as the asking computer does, and for a computer that is
// taking its first mirror.
func (s *Service) FromMachine(ctx context.Context, owner, machine string, req *pb.Request) (*pb.Response, error) {
	h := s.readyHome(ctx, owner)
	if h == nil {
		return nil, &wire.Error{Code: "unavailable", Message: "the project's computer is offline", Reason: "away"}
	}
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, err
	}
	res, err := h.tun.CallFor(ctx, &pb.HostFrame{Kind: tunnel.KindMachineRequest, Machine: machine, Body: body}, time.Hour)
	if err != nil {
		return nil, err
	}
	out := &pb.Response{}
	if err := proto.Unmarshal(res, out); err != nil {
		return nil, wire.Errf("internal", "the project's computer sent an answer that does not parse")
	}
	// The secrets it granted this computer: it sent stand-ins, and the values go in here (broker/grants).
	s.control.Fill(owner, machine, out)
	return out, nil
}

// Names are the projects your computers hold, by id: the ones heard of since the broker started, and the ones
// whose computer is away.
func (s *Service) Names(ctx context.Context) map[string]string {
	out := map[string]string{}
	for _, pr := range s.AwayProjects(ctx) {
		out[pr.Id] = pr.Name
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, pr := range s.rows {
		out[id] = pr.Name
	}
	return out
}

// RunningHomes is every computer whose project side runs.
func (s *Service) RunningHomes() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for m, h := range s.homes {
		if h.ready {
			out = append(out, m)
		}
	}
	return out
}

// Tell sends every computer whose project side runs a frame nothing answers.
func (s *Service) Tell(ctx context.Context, f *pb.HostFrame) {
	s.mu.Lock()
	var to []*home
	for _, h := range s.homes {
		if h.ready {
			to = append(to, h)
		}
	}
	s.mu.Unlock()
	for _, h := range to {
		_ = h.tun.Send(ctx, proto.Clone(f).(*pb.HostFrame))
	}
}

// SetProjectHome records that a project's records are on a computer.
func (s *Service) SetProjectHome(ctx context.Context, project, machine string) error {
	if _, err := s.pool.Exec(ctx, `INSERT INTO project_homes (project_id, machine_id) VALUES ($1, $2)
		ON CONFLICT (project_id) DO UPDATE SET machine_id = EXCLUDED.machine_id`, project, machine); err != nil {
		return err
	}
	s.remember("project", project, machine)
	return nil
}

// SaveProject keeps a project's row as its computer last sent it.
func (s *Service) SaveProject(ctx context.Context, pr *pb.Project) {
	if pr.GetId() == "" || s.Deleted(ctx, pr.Id) {
		return
	}
	// What is stored says where the project is and what it is called, and nothing of what was said in it: the full
	// row is kept in memory, for the list while its computer is away.
	bare := proto.Clone(pr).(*pb.Project)
	if bare.LastMessage != nil {
		bare.LastMessage.Text, bare.LastMessage.ThreadTitle = "", ""
	}
	body, err := proto.Marshal(bare)
	if err != nil {
		return
	}
	s.mu.Lock()
	s.rows[pr.Id] = proto.Clone(pr).(*pb.Project)
	s.mu.Unlock()
	// The row before, read in the same statement: a project that is new here, or whose coordinator's computer
	// changed, changes what Machines shows under those computers.
	var before []byte
	err = s.pool.QueryRow(ctx, `UPDATE project_homes h SET project = $2 FROM (SELECT project FROM project_homes WHERE project_id = $1 FOR UPDATE) was
		WHERE h.project_id = $1 RETURNING was.project`, pr.Id, body).Scan(&before)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			s.logger.Error("save a project's row", "project", pr.Id, "err", err)
		}
		return
	}
	was := &pb.Project{}
	_ = proto.Unmarshal(before, was)
	if s.MachinesChanged != nil && was.CoordinatorMachine != pr.CoordinatorMachine {
		s.MachinesChanged(ctx, was.CoordinatorMachine, pr.CoordinatorMachine)
	}
}

// AwayProjects are the rows of the projects whose computer cannot be asked now, as each computer last sent them,
// marked away. silent names computers that still count as running and did not answer.
func (s *Service) AwayProjects(ctx context.Context, silent ...string) []*pb.Project {
	rows, err := s.pool.Query(ctx, `SELECT machine_id, project FROM project_homes WHERE project IS NOT NULL`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []*pb.Project
	for rows.Next() {
		var machine string
		var body []byte
		if rows.Scan(&machine, &body) != nil || (s.Running(machine) && !slices.Contains(silent, machine)) {
			continue
		}
		pr := &pb.Project{}
		if proto.Unmarshal(body, pr) != nil {
			continue
		}
		s.mu.Lock()
		if full := s.rows[pr.Id]; full != nil {
			pr = proto.Clone(full).(*pb.Project)
		}
		on := s.restoring[pr.Id]
		s.mu.Unlock()
		pr.CoordinatorState = "away"
		if on != "" {
			pr.CoordinatorState, pr.RestoringOn = "restoring", on
		}
		out = append(out, pr)
	}
	return out
}

// Known is every project there is: each is on a computer. What is kept of a project not in it (a copy, a backup)
// has nothing left to belong to.
func (s *Service) Known(ctx context.Context) (map[string]bool, error) {
	rows, err := s.pool.Query(ctx, `SELECT project_id FROM project_homes`)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

// RemovedComputers are the computers you removed, by id, with their names: none of them is ever here again.
func (s *Service) RemovedComputers(ctx context.Context) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name FROM machines WHERE status = 'revoked'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}

// ProjectHomes is the computer each project's records are on.
func (s *Service) ProjectHomes(ctx context.Context) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT project_id, machine_id FROM project_homes`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var p, m string
		if err := rows.Scan(&p, &m); err != nil {
			return nil, err
		}
		out[p] = m
	}
	return out, rows.Err()
}

func (s *Service) remember(kind, id, machine string) {
	s.mu.Lock()
	s.owners[kind+":"+id] = machine
	s.mu.Unlock()
}

// Owner is the computer whose records hold a thing (a project, thread, run, wake, approval, question or
// schedule), or "" when no computer's do. It remembers what it found.
func (s *Service) Owner(ctx context.Context, kind, id string) string {
	machine, _ := s.find(ctx, kind, id, true)
	return machine
}

// Whose is Owner, and whether the thing is nobody's for sure, which only the computers that hold projects can say
// together: one that is away, or has not said hello since the broker started, may hold it. Only a run that is
// nobody's for sure may be ended for having no owner.
func (s *Service) Whose(ctx context.Context, kind, id string) (machine string, nobodys bool) {
	machine, no := s.find(ctx, kind, id, false)
	if machine != "" || id == "" {
		return machine, false
	}
	holders, err := s.holders(ctx)
	return "", err == nil && everyoneSaidNo(holders, no)
}

// everyoneSaidNo is the rule Whose keeps: each computer that holds projects answered that the thing is not its own.
func everyoneSaidNo(holders []string, no map[string]bool) bool {
	for _, m := range holders {
		if !no[m] {
			return false
		}
	}
	return true
}

// holders are the computers that hold projects, connected or not. One you removed is left out: it never answers.
func (s *Service) holders(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT h.machine_id FROM project_homes h
		WHERE NOT EXISTS (SELECT 1 FROM machines m WHERE m.id = h.machine_id AND m.status = 'revoked')`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// find is Owner, with the computers that answered that the thing is not their own. coming waits for the ones that are
// connected and have yet to say hello, too: a heartbeat must not, or its computer is taken for gone.
func (s *Service) find(ctx context.Context, kind, id string, coming bool) (machine string, no map[string]bool) {
	if id == "" {
		return "", nil
	}
	key := kind + ":" + id
	s.mu.Lock()
	machine, known := s.owners[key]
	var ask, taking []string
	for m, h := range s.homes {
		if h.ready {
			ask = append(ask, m)
		} else if h.greeted {
			taking = append(taking, m)
		}
	}
	ask = append(ask, taking...)
	s.mu.Unlock()
	if known {
		return machine, nil
	}
	if kind == "project" {
		// Which computer holds a project is written down; a project that is not there is nobody's.
		_ = s.pool.QueryRow(ctx, `SELECT machine_id FROM project_homes WHERE project_id = $1`, id).Scan(&machine)
		if machine != "" {
			s.remember(kind, id, machine)
		}
		return machine, nil
	}
	if _, ok := tunnel.Tables[kind]; !ok {
		return "", nil
	}
	if coming {
		holders, _ := s.holders(ctx)
		for _, m := range holders {
			if !slices.Contains(ask, m) && s.online.Get(m) != nil {
				ask = append(ask, m)
			}
		}
	}
	no = map[string]bool{}
	// A computer that has not taken its first mirror (right after a broker restart) is waited for, as readyHome does.
	for _, m := range ask {
		h := s.readyHome(ctx, m)
		if h == nil {
			continue
		}
		res, err := h.tun.Call(ctx, &pb.HostFrame{Kind: tunnel.KindOwns, Body: []byte(key)})
		if err == nil && string(res) == "yes" {
			s.remember(kind, id, m)
			return m, nil
		}
		no[m] = err == nil
	}
	// Nobody's yet: not remembered, since it may be made a moment from now.
	return "", no
}

// Writes refuses a write to repo from host unless host holds a project whose repository it is: only the computer
// that holds a project writes to its repository (single-writer). A repository no project names, in this workspace
// or another (OtherWorkspaces), is anyone's.
func (s *Service) Writes(ctx context.Context, host, repo string) error {
	repo = repoName(repo)
	named, err := Naming(ctx, s.pool, "", repo)
	if err != nil {
		return err
	}
	for _, machine := range named {
		if machine == host {
			return nil
		}
	}
	if len(named) > 0 {
		return wire.Errf("forbidden", "%s is the repository of a project another computer holds: only that computer writes to it", repo)
	}
	if s.OtherWorkspaces == nil {
		return nil
	}
	other, err := s.OtherWorkspaces(ctx, repo)
	if err == nil && other != "" {
		err = wire.Errf("forbidden", "%s is the repository of a project in another workspace", repo)
	}
	return err
}

// Querier runs a query: a pool, or one of its connections.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Naming is each project in a schema's project_homes ("" for the querier's own) whose repository is repo, with the
// computer that holds it.
func Naming(ctx context.Context, q Querier, schema, repo string) (map[string]string, error) {
	table := "project_homes"
	if schema != "" {
		table = pgx.Identifier{schema, "project_homes"}.Sanitize()
	}
	rows, err := q.Query(ctx, `SELECT project_id, machine_id, project FROM `+table+` WHERE project IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	repo = repoName(repo)
	out := map[string]string{}
	for rows.Next() {
		var id, machine string
		var body []byte
		if err := rows.Scan(&id, &machine, &body); err != nil {
			return nil, err
		}
		pr := &pb.Project{}
		if proto.Unmarshal(body, pr) == nil && slices.ContainsFunc(append(pr.Repos, pr.Repository), func(r string) bool {
			return r != "" && repoName(r) == repo
		}) {
			out[id] = machine
		}
	}
	return out, rows.Err()
}

// repoName is a repository's one spelling, owner/name.
func repoName(r string) string {
	return strings.ToLower(strings.TrimSuffix(strings.Trim(r, "/ "), ".git"))
}

// StreamOwner is the computer whose records hold a stream, or "" for the broker's own.
func (s *Service) StreamOwner(ctx context.Context, stream string) string {
	kind, id, ok := strings.Cut(stream, ":")
	if !ok {
		return ""
	}
	switch kind {
	case "chat", "files", "schedules":
		return s.Owner(ctx, "project", id)
	case "thread":
		return s.Owner(ctx, "thread", id)
	}
	return ""
}
