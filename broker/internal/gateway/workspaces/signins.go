package workspaces

import (
	"context"

	"example.com/app/broker/pkg/auth"
)

// signedIn writes a sign-in step to the audit of the person's own workspace. A workspace that cannot be opened
// keeps the step in the broker's log only.
func (h *Host) signedIn(ctx context.Context, e auth.SignIn) {
	u, err := h.q.GetUser(ctx, e.UserID)
	if err != nil {
		h.logger.Warn("sign-in not audited", "action", e.Action, "user", e.UserID, "err", err)
		return
	}
	s, err := h.server(ctx, u.WorkspaceID)
	if err != nil {
		h.logger.Warn("sign-in not audited", "action", e.Action, "user", e.UserID, "err", err)
		return
	}
	s.Audit(ctx, e.UserID, e.Action, e.Detail())
}
