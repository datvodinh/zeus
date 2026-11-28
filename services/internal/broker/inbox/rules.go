package inbox

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/policy"
	"example.com/app/services/internal/common/wire"
)

// Standing rules: the "always allow" answers you saved.

func (s *Service) savedRules(ctx context.Context) []policy.Rule {
	var saved []policy.Rule
	if b, err := s.q.GetSetting(ctx, "policy.saved"); err == nil {
		_ = json.Unmarshal(b, &saved)
	}
	return saved
}

func (s *Service) RuleList(ctx context.Context) []*pb.RuleInfo {
	var out []*pb.RuleInfo
	now := time.Now().UnixMilli()
	for _, r := range s.savedRules(ctx) {
		if r.ExpiresMs > 0 && r.ExpiresMs <= now {
			continue
		}
		ri := &pb.RuleInfo{Id: r.ID, Pattern: r.Cmd, Project: r.Project, ExpiresMs: r.ExpiresMs, CreatedBy: r.CreatedBy, CreatedMs: r.CreatedMs}
		if len(r.Action) > 0 {
			ri.Action = r.Action[0]
		}
		if len(r.Env) > 0 {
			ri.Env = r.Env[0]
		}
		if len(r.Harness) > 0 {
			ri.Harness = r.Harness[0]
		}
		out = append(out, ri)
	}
	return out
}

func (s *Service) DeleteRule(ctx context.Context, who auth.Identity, id string) error {
	saved := s.savedRules(ctx)
	n := slices.DeleteFunc(saved, func(r policy.Rule) bool { return r.ID == id })
	if len(n) == len(saved) {
		return wire.Errf("not_found", "no such rule")
	}
	b, _ := json.Marshal(n)
	s.host.Audit(ctx, who.UserID, "rule.delete", map[string]string{"id": id})
	return s.q.PutSetting(ctx, store.PutSettingParams{Key: "policy.saved", Value: b})
}
