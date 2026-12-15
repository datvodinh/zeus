// Package files is the project's files: what runs sync over their machine's certificate, what the apps browse,
// upload and restore, and the coordinator's file tools.
package files

import (
	"context"
	"io"
	"net/http"
	"time"

	"example.com/app/shared/common/wire"

	"example.com/app/project/blob"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// Host is what files needs from the rest of the broker.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	TimeZone(ctx context.Context) *time.Location
	// CertMachine is the machine whose certificate signed the request, or an HTTP status and why not.
	CertMachine(r *http.Request) (machine string, code int, why string)
}

type Service struct {
	q     *store.Queries
	blobs *blob.Store
	host  Host
	// git keeps the text files of a project with a repository (git.go); nil keeps every file in the bucket.
	git Git
	// assets is the bucket folders of projects with a repository (assets.go); nil keeps their binaries sealed.
	assets Assets
	cache  gitCache
}

func New(q *store.Queries, blobs *blob.Store, host Host, git Git) *Service {
	return &Service{q: q, blobs: blobs, host: host, git: git}
}

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

// Put writes a new version of p as the thread's, whatever version is there, and is its ref. The same bytes again
// make no new version.
func (s *Service) Put(ctx context.Context, project, p string, body io.Reader, thread string) (*pb.FileRef, error) {
	f, _, err := s.putFile(ctx, project, p, -1, body, "thread", thread, "thread")
	if err != nil {
		return nil, err
	}
	return &pb.FileRef{Path: f.Path, Size: f.Size, Mime: Mime(f.Path)}, nil
}
