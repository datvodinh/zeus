package chat

import (
	"context"
	"time"
)

// ThreadTools are the coordinator's tools that name a thread.
var ThreadTools = []string{
	"forward_message", "message_thread", "read_thread", "request_decision",
	"set_thread_model", "resolve_thread", "reopen_thread", "resume_thread",
}

// Pass is one pass of Loop.
func (s *Coordinator) Pass(ctx context.Context, passed time.Duration) { s.pass(ctx, passed) }
