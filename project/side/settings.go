package side

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"example.com/app/project/policy"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// Settings are your workspace's, or the ones it begins with: also when they cannot be read.
func (s *Side) Settings(ctx context.Context) *pb.Settings {
	st, _ := s.settings(ctx)
	return st
}

func (s *Side) settings(ctx context.Context) (*pb.Settings, error) {
	st := &pb.Settings{
		MaxParallelPerSubscription: 3, DailySpendCapUsd: 20, TimeZone: "UTC",
		ApprovalsOnPhone: true, QuietHours: "22:00-07:00", AgentMode: "auto",
	}
	b, err := s.q.GetSetting(ctx, "workspace")
	if err == nil {
		_ = jsonIn.Unmarshal(b, st)
	} else if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if len(st.CoordinatorHosts) == 0 {
		st.CoordinatorHosts = []*pb.CoordinatorHost{{Harness: "claude-code"}}
	}
	st.AgentMode = policy.Mode(st.AgentMode)
	return st, err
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
