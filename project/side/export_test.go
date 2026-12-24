package side

import (
	"context"
	"time"
)

// ThreadEgress is the hosts a thread's run may reach beyond the default list, as the inbox asks for them.
func ThreadEgress(ctx context.Context, s *Side, thread string) []string {
	return inboxHost{s}.ThreadEgress(ctx, thread)
}

// StraysNow has the next Tick look for the threads that nobody works on.
func StraysNow(s *Side) { s.lastStrays = time.Time{} }
