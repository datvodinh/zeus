package side

import "context"

// ThreadEgress is the hosts a thread's run may reach beyond the default list, as the inbox asks for them.
func ThreadEgress(ctx context.Context, s *Side, thread string) []string {
	return inboxHost{s}.ThreadEgress(ctx, thread)
}
