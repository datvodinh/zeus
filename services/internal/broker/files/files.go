// Package files is the project's files: what runs sync over their machine's certificate, what the apps browse,
// upload and restore, and the coordinator's file tools.
package files

import (
	"context"
	"net/http"
	"time"

	"example.com/app/services/internal/common/wire"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/blob"
	"example.com/app/services/internal/broker/db/gen/store"
)

// Host is what files needs from the rest of the broker.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	TimeZone(ctx context.Context) *time.Location
	// MemoryVisible reports whether a thread may see a memory entry (nil thread: the coordinator).
	MemoryVisible(e store.MemoryEntry, t *store.Thread) bool
	// CertMachine is the machine whose certificate signed the request, or an HTTP status and why not.
	CertMachine(r *http.Request) (machine string, code int, why string)
}

type Service struct {
	q     *store.Queries
	blobs *blob.Store
	host  Host
}

func New(q *store.Queries, blobs *blob.Store, host Host) *Service {
	return &Service{q: q, blobs: blobs, host: host}
}

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }
