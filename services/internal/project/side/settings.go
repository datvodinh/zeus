package side

import (
	"context"
	"encoding/json"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/db/pgval"
	"example.com/app/services/internal/project/policy"
)

func (s *Side) Settings(ctx context.Context) *pb.Settings {
	st := &pb.Settings{
		CoordinatorHosts:           []*pb.CoordinatorHost{{Harness: "claude-code", Login: "subscription"}},
		MaxParallelPerSubscription: 3, DailySpendCapUsd: 20, TimeZone: "UTC",
		SwitchOnLimit: true, SwitchBackAfterReset: true, BriefTime: "08:00", BriefTopics: []string{"threads", "approvals"},
		ApproveProdWith: "hold_passkey", ApprovalsOnPhone: true, QuietHours: "22:00-07:00",
		EnvDefaults: map[string]string{"dev": "auto", "staging": "auto", "prod": "auto"},
	}
	if b, err := s.q.GetSetting(ctx, "workspace"); err == nil {
		_ = jsonIn.Unmarshal(b, st)
	}
	modes := map[string]string{}
	for _, env := range []string{"dev", "staging", "prod"} {
		modes[env] = policy.Mode(st.EnvDefaults, env)
	}
	st.EnvDefaults = modes
	return st
}

// Envelope is the text a coordinator host reads for one wake.
func Envelope(kind, id, from, trust, name, text string) string {
	b, _ := json.Marshal(map[string]string{"kind": kind, "id": id, "from": from, "trust": trust, "name": name, "text": text})
	return string(b)
}

// OutputList is the project's library: what its threads reported as outputs.
func (s *Side) OutputList(ctx context.Context, project string) (*pb.Outputs, error) {
	rows, err := s.q.ListProjectOutputs(ctx, project)
	if err != nil {
		return nil, err
	}
	out := &pb.Outputs{}
	seen := map[string]bool{}
	for _, r := range rows {
		ev := &pb.StreamEvent{}
		if jsonIn.Unmarshal(r.Body, ev) != nil || ev.GetOutputAdded().GetOutput() == nil {
			continue
		}
		o := ev.GetOutputAdded().GetOutput()
		if seen[o.Id] {
			continue
		}
		seen[o.Id] = true
		out.Outputs = append(out.Outputs, &pb.OutputItem{Output: o, Thread: r.ThreadID, ThreadTitle: r.ThreadTitle, CreatedMs: pgval.Ms(r.Ts)})
	}
	return out, nil
}
