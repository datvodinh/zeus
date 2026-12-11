package gateway

import (
	"context"

	"example.com/app/broker/pkg/auth"
	pb "example.com/app/shared/gen/protocolv1"
)

// flagLost answers project.flags for a project lost with its removed computer (D5): nothing runs it, so the broker
// pins, mutes or archives the row it keeps. Nil for any other request, which goes where it goes.
func (r *Routed) flagLost(ctx context.Context, who auth.Identity, req *pb.Request) *pb.Response {
	f := req.GetProjectFlags()
	if f == nil {
		return nil
	}
	pr := r.Homes.FlagLost(ctx, f)
	if pr == nil {
		return nil
	}
	if r.Audit != nil {
		r.Audit(ctx, who.UserID, "project.flags", map[string]string{"id": pr.Id, "lost_with": pr.LostWith})
	}
	return &pb.Response{Result: &pb.Response_Project{Project: &pb.ProjectResult{Project: pr}}}
}
