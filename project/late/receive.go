package late

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// WakeKind is the coordinator's wake for a report of late records.
const WakeKind = "late.records"

// Host is what the late records need from the rest of the project side.
type Host interface {
	// PutFile writes a project file as the thread's, and is its ref.
	PutFile(ctx context.Context, project, path string, body io.Reader, thread string) (*pb.FileRef, error)
	// Started tells the apps a thread is there, with its outputs, and puts line in the project's chat.
	Started(ctx context.Context, t store.Thread, outputs []*pb.Output, line string)
	QueueWake(ctx context.Context, q *store.Queries, project, kind, env string) error
	KickWakes()
	Envelope(kind, id, from, trust, name, text string) string
}

// Service makes a report of late records a thread on the computer that holds the project.
type Service struct {
	pool   *pgxpool.Pool
	q      *store.Queries
	host   Host
	logger *slog.Logger
}

func New(pool *pgxpool.Pool, q *store.Queries, host Host, logger *slog.Logger) *Service {
	return &Service{pool: pool, q: q, host: host, logger: logger}
}

// Record writes down in tx that project was taken from a computer, from a copy that ended at t.
func Record(ctx context.Context, tx pgx.Tx, project, from string, t Took) error {
	heads, err := json.Marshal(t)
	if err != nil {
		return err
	}
	return store.New(tx).AddProjectTake(ctx, store.AddProjectTakeParams{
		ProjectID: project, FromMachine: from, TakenAt: pgval.Tsz(time.UnixMilli(t.TakenMs)), Heads: heads,
	})
}

// Heads is where the copy this computer last took project from a computer ended, as late.heads answers it.
func (s *Service) Heads(ctx context.Context, project, from string) ([]byte, error) {
	tk, err := s.q.LatestProjectTake(ctx, store.LatestProjectTakeParams{ProjectID: project, FromMachine: from})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, wire.Errf("not_found", "this machine took that project from no copy of that machine's")
	}
	return tk.Heads, err
}

// In is a report on its way in.
type In struct {
	Project, From, FromName string
	TakenMs                 int64
}

// InFile is one file of a report: its path in the report (ReportName, or under FilesDir), and its bytes.
type InFile struct {
	Path string
	Open func() (io.ReadCloser, error)
}

// Have says whether the report for in's take arrived before: it is not made a thread again.
func (s *Service) Have(ctx context.Context, in In) (bool, error) {
	tk, err := s.take(ctx, s.q, in)
	return tk.ReportedThread != "", err
}

func (s *Service) take(ctx context.Context, q *store.Queries, in In) (store.ProjectTake, error) {
	tk, err := q.GetProjectTake(ctx, store.GetProjectTakeParams{ProjectID: in.Project, FromMachine: in.From, TakenAt: pgval.Tsz(time.UnixMilli(in.TakenMs))})
	if errors.Is(err, pgx.ErrNoRows) {
		return tk, wire.Errf("not_found", "this machine did not take that project from that machine then")
	}
	return tk, err
}

// Receive makes a report a thread for the coordinator: its files go in the project's files, beside each other, the
// thread names them as its outputs, and the coordinator is woken to review them. A report that arrived before is
// made nothing again: the take keeps the thread it became, written with the thread in one transaction.
func (s *Service) Receive(ctx context.Context, in In, files []InFile) (string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	q := s.q.WithTx(tx)
	tk, err := s.take(ctx, q, in)
	if err != nil {
		return "", err
	}
	if tk.ReportedThread != "" {
		return tk.ReportedThread, nil
	}
	id := ids.New("th")
	title := "Work from " + in.FromName + " after the takeover"
	dir := "late/" + in.FromName + " " + time.UnixMilli(in.TakenMs).UTC().Format("2006-01-02 15.04")
	var outputs []*pb.Output
	var kept, refused []string
	for _, f := range files {
		ref, err := s.put(ctx, in.Project, dir, f, id)
		if err != nil {
			if f.Path == ReportName {
				return "", err
			}
			refused = append(refused, strings.TrimPrefix(f.Path, FilesDir)+" ("+err.Error()+")")
			continue
		}
		kept = append(kept, ref.Path)
		outputs = append(outputs, &pb.Output{Id: ids.New("out"), Kind: "file", Name: path.Base(ref.Path), Url: "project:" + ref.Path, File: ref})
	}
	brief := fmt.Sprintf("%s kept working on this project after its last copy to the standby, which took the project over at %s. "+
		"What it wrote after that copy is not in the project: %s/%s says what it was", in.FromName,
		time.UnixMilli(in.TakenMs).UTC().Format("2006-01-02 15:04 UTC"), dir, ReportName)
	if len(kept) > 1 {
		brief += ", and the files it changed are beside it: " + strings.Join(kept[1:], ", ")
	}
	brief += ". Review it, merge what matters with your own tools (memory, files, schedules, a chat post), then resolve this thread."
	if len(refused) > 0 {
		brief += " Not kept here: " + strings.Join(refused, "; ") + "."
	}
	t, err := q.CreateThread(ctx, store.CreateThreadParams{ID: id, ProjectID: in.Project, Title: title, Goal: brief, State: "review_ready", Needs: []byte(`{}`)})
	if err != nil {
		return "", err
	}
	if err := q.SetTakeReported(ctx, store.SetTakeReportedParams{ProjectID: in.Project, FromMachine: in.From, TakenAt: tk.TakenAt, ReportedThread: id}); err != nil {
		return "", err
	}
	if err := s.host.QueueWake(ctx, q, in.Project, WakeKind, s.host.Envelope(WakeKind, id, "thread", "relay", title, brief)); err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	s.host.Started(context.WithoutCancel(ctx), t, outputs, in.FromName+" had work from after the takeover: "+title)
	s.host.KickWakes()
	s.logger.Info("late records became a thread", "project", in.Project, "from", in.From, "thread", id, "files", len(kept))
	return id, nil
}

func (s *Service) put(ctx context.Context, project, dir string, f InFile, thread string) (*pb.FileRef, error) {
	body, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = body.Close() }()
	return s.host.PutFile(ctx, project, dir+"/"+f.Path, body, thread)
}
