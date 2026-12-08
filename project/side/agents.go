package side

import (
	"context"
)

// agentsHost is what the agents package may use from the rest of the project side.
type agentsHost struct{ s *Side }

func (h agentsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.Audit(ctx, actor, action, detail)
}

func (h agentsHost) ReplacePaused(ctx context.Context) { h.s.Hub.ReplacePaused(ctx) }
