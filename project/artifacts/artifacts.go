// Package artifacts is what worker threads publish for people to look at (docs/product/artifacts.md): the intake
// that checks a version again on the project's computer, the records of every version, each file a sealed blob of
// the project, the source kept in .zeus/artifacts/<name>/ through the state writer, and the routes that serve them.
package artifacts

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/project/blob"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

const (
	// projectMax is every version of every artifact of a project, counted as published.
	projectMax = 2 << 30
	// hourMax is the versions one artifact takes in an hour.
	hourMax = 30
	// excerptMax is a doc's first bytes on its card.
	excerptMax = 600
)

// Host is what artifacts need from the rest of the project side.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	// CertMachine is the machine whose certificate signed the request, or an HTTP status and why not.
	CertMachine(r *http.Request) (machine string, code int, why string)
	// Deliver hands a message to a thread: into its running process, or a new run.
	Deliver(ctx context.Context, thread, msg, trust string, steer bool)
	// Wake queues a coordinator turn for the project, with an envelope of what happened.
	Wake(ctx context.Context, project, kind, env string)
	Envelope(kind, id, from, trust, name, text string) string
}

// Git is the state writer, which keeps an artifact's source in the project's repository.
type Git interface {
	Write(ctx context.Context, project, p string, body []byte, message string) error
	Delete(ctx context.Context, project, p, message string) error
}

type Service struct {
	pool  *pgxpool.Pool
	q     *store.Queries
	blobs *blob.Store
	host  Host
	git   Git
	log   *slog.Logger
	now   func() time.Time
}

func New(pool *pgxpool.Pool, q *store.Queries, blobs *blob.Store, host Host, git Git, log *slog.Logger) *Service {
	return &Service{pool: pool, q: q, blobs: blobs, host: host, git: git, log: log, now: time.Now}
}

// entry is one file of a version as its row lists it; Git says its bytes are in git as they are, not a reference.
type entry struct {
	Path   string `json:"path"`
	Sha256 string `json:"sha256"`
	Size   int64  `json:"size"`
	Mime   string `json:"mime"`
	Git    bool   `json:"git,omitempty"`
}

func entries(raw []byte) []entry {
	var out []entry
	_ = json.Unmarshal(raw, &out)
	return out
}

func shaHex(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

// PB is an artifact as the apps see it, from its row and its live version.
func PB(r store.ListArtifactsLiveRow, threadTitle string) *pb.Artifact {
	return &pb.Artifact{
		Project: r.ProjectID, Name: r.Name, Kind: r.Kind, Title: r.Title, Version: r.Version, Note: r.Note,
		Thread: r.ThreadID, ThreadTitle: threadTitle, Entry: r.Entry, Size: r.Size, Excerpt: r.Excerpt,
		CreatedMs: pgval.Ms(r.CreatedAt), UpdatedMs: pgval.Ms(r.UpdatedAt), RowsMs: pgval.Ms(r.RowsAt),
	}
}

func liveRow(a store.Artifact, v store.ArtifactVersion) store.ListArtifactsLiveRow {
	return store.ListArtifactsLiveRow{
		ProjectID: a.ProjectID, Name: a.Name, ThreadID: a.ThreadID, CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt,
		RowsAt: a.RowsAt, Version: v.Version, Kind: v.Kind, Title: v.Title, Note: v.Note, Entry: v.Entry, Size: v.Size, Excerpt: v.Excerpt,
	}
}

// List is every artifact of a project, newest first.
func (s *Service) List(ctx context.Context, project string) ([]*pb.Artifact, error) {
	rows, err := s.q.ListArtifactsLive(ctx, project)
	if err != nil {
		return nil, err
	}
	titles := map[string]string{}
	out := make([]*pb.Artifact, 0, len(rows))
	for _, r := range rows {
		if _, ok := titles[r.ThreadID]; !ok && r.ThreadID != "" {
			if t, err := s.q.GetThread(ctx, r.ThreadID); err == nil {
				titles[r.ThreadID] = t.Title
			}
		}
		out = append(out, PB(r, titles[r.ThreadID]))
	}
	return out, nil
}

// announce tells the apps about a new version: the artifact's record in the project's chat, and where it was
// published in its thread, unless a person made it in an app.
func (s *Service) announce(ctx context.Context, a *pb.Artifact, inThread bool) {
	ev := func(id string) *pb.StreamEvent {
		return &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_ArtifactChanged{ArtifactChanged: &pb.ArtifactChanged{Artifact: a}}}
	}
	s.host.Emit(ctx, eventlog.ChatStream(a.Project), ev("art:"+a.Name))
	if a.Thread != "" && inThread {
		s.host.Emit(ctx, eventlog.ThreadStream(a.Thread), ev("art:"+a.Name+"@"+itoa(a.Version)))
	}
}
