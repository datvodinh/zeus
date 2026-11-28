package threads

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/common/wire"
)

// Detail is a thread with its runs.
func (s *Hub) Detail(ctx context.Context, id string) (*pb.ThreadDetail, error) {
	t, err := s.q.GetThread(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, wire.Errf("not_found", "no such thread")
	} else if err != nil {
		return nil, err
	}
	rs, err := s.q.ListRuns(ctx, id)
	if err != nil {
		return nil, err
	}
	d := &pb.ThreadDetail{Thread: PB(t)}
	for _, r := range rs {
		d.Runs = append(d.Runs, RunPB(store.Run{ID: r.ID, ThreadID: r.ThreadID, MachineID: r.MachineID, State: r.State, Harness: r.Harness, Model: r.Model, StartedAt: r.StartedAt, EndedAt: r.EndedAt}, r.MachineName))
	}
	return d, nil
}

// Usages are the usage meters per login, with what is running against each.
func (s *Hub) Usages(ctx context.Context) ([]*pb.Usage, error) {
	rows, err := s.q.ListUsage(ctx)
	if err != nil {
		return nil, err
	}
	st := s.host.Settings(ctx)
	var out []*pb.Usage
	for _, u := range rows {
		n, _ := s.q.CountActiveRunsByHarness(ctx, harnessOfLogin(u.Login))
		out = append(out, UsagePB(u, int32(n), st.MaxParallelPerSubscription, st.DailySpendCapUsd))
	}
	return out, nil
}
