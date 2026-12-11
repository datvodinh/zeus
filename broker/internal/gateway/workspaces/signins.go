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
	if u.WorkspaceID == h.home && h.tokenGone.CompareAndSwap(false, true) {
		// The first sign-in of its owner claimed the workspace: the setup token has done its work.
		dropSetupToken(h.cfg.DataDir)
	}
	s, err := h.server(ctx, u.WorkspaceID)
	if err != nil {
		h.logger.Warn("sign-in not audited", "action", e.Action, "user", e.UserID, "err", err)
		return
	}
	s.Audit(ctx, e.UserID, e.Action, e.Detail())
}
