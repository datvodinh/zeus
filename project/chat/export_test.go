package chat

import (
	"context"
	"time"
)

// Pass is one pass of Loop.
func (s *Coordinator) Pass(ctx context.Context, passed time.Duration) { s.pass(ctx, passed) }
