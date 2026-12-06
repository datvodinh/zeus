// Package logins shows a computer's own device-code sign-in in the Inbox. A daemon whose agent CLI is not signed in
// runs the CLI's own sign-in on itself and reports the code and the page; the broker passes them on and holds nothing
// of the sign-in: what the CLI writes stays on that computer.
package logins

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
)

// Host is what logins needs from the rest of the broker.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	MachineName(ctx context.Context, id string) string
	// BackOnPrimary sends projects back to the coordinator's first host once it is signed in.
	BackOnPrimary(ctx context.Context)
	// OwnRun is a run, when it is on that computer.
	OwnRun(ctx context.Context, d *computers.Machine, run string) (store.Run, error)
	// Thread reads a thread from whichever records hold it: the broker's own, or those of the computer that holds
	// its project.
	Thread(ctx context.Context, id string) (store.Thread, error)
	SetThreadState(ctx context.Context, id, state, reason, fix string) store.Thread
	// SetThreadSignIn writes down the sign-in a thread waits for and tells the apps.
	SetThreadSignIn(ctx context.Context, id, signIn string)
	// ReplacePaused places paused threads again.
	ReplacePaused(ctx context.Context)
}

type Service struct {
	host Host
}

func New(host Host) *Service { return &Service{host: host} }
