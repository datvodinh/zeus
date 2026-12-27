package gateway

import (
	"context"
	"errors"
	"log/slog"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// answer handles an app's request and notes one that failed: what the app shows for a few seconds stays in the log.
func (a *session) answer(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	res, err := a.handle(ctx, req)
	if err != nil && a.s.Logger != nil && !errors.Is(err, context.Canceled) {
		code, reason, level := "internal", "", slog.LevelInfo
		if we, ok := errors.AsType[*wire.Error](err); ok {
			code, reason = we.Code, we.Reason
		}
		if code == "internal" || code == "unavailable" {
			level = slog.LevelWarn
		}
		a.s.Logger.Log(ctx, level, "an app's request failed", "method", wire.MethodName(req), "code", code, "reason", reason, "user", a.who.UserID, "err", err)
	}
	return res, err
}
