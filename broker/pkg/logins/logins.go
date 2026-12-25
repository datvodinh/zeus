// Package logins shows a computer's own device-code sign-in in the Inbox. A daemon whose agent CLI is not signed in
// runs the CLI's own sign-in on itself and reports the code and the page; the broker passes them on and holds nothing
// of the sign-in: what the CLI writes stays on that computer.
package logins

import (
	"context"
	"sync"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// Host is what logins needs from the rest of the broker.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	// Card is the last event of a card in the Inbox, nil when it has none.
	Card(ctx context.Context, id string) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	MachineName(ctx context.Context, id string) string
	// OwnRun is a run, when it is on that computer.
	OwnRun(ctx context.Context, d *computers.Machine, run string) (store.Run, error)
	// Thread reads a thread from the records of the computer that holds its project.
	Thread(ctx context.Context, id string) (store.Thread, error)
	SetThreadState(ctx context.Context, id, state, reason, fix string) store.Thread
	// SetThreadSignIn writes down the sign-in a thread waits for and tells the apps.
	SetThreadSignIn(ctx context.Context, id, signIn string)
	// ReplacePaused places paused threads again.
	ReplacePaused(ctx context.Context)
	// Online is a computer's session, nil while it is offline.
	Online(id string) *computers.Machine
}

type Service struct {
	host Host

	mu     sync.Mutex
	asking map[string][]chan *pb.LoginReport
}

func New(host Host) *Service {
	return &Service{host: host, asking: map[string][]chan *pb.LoginReport{}}
}
