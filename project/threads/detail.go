package threads

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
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

// Trees are a project's threads with the computer that holds each one's work folder (its latest run's): the trees an
// editor can open. A thread that never ran has no computer.
func (s *Hub) Trees(ctx context.Context, project string) (*pb.EditorTrees, error) {
	rows, err := s.q.ListThreadTrees(ctx, project)
	if err != nil {
		return nil, err
	}
	out := &pb.EditorTrees{}
	for _, r := range rows {
		out.Trees = append(out.Trees, treeOf(r))
	}
	return out, nil
}

func treeOf(r store.ListThreadTreesRow) *pb.EditorTree {
	t := &pb.EditorTree{
		Thread: r.ID, Title: r.Title, State: r.State, Active: r.InTurn, Machine: r.TreeMachine,
		MachineName: r.TreeMachineName, Finished: r.State == "done" || r.State == "failed",
	}
	// The daemon makes a git worktree on this branch when the thread works in a repository.
	if NeedsFromJSON(r.Needs).GetRepo() != "" {
		t.Branch = "thread/" + r.ID
	}
	return t
}

// Usages are the usage meters per login, with what is running against each. What a key has cost is that of all your
// computers.
func (s *Hub) Usages(ctx context.Context) ([]*pb.Usage, error) {
	rows, err := s.q.ListUsage(ctx)
	if err != nil {
		return nil, err
	}
	st := s.host.Settings(ctx)
	var out []*pb.Usage
	for _, u := range rows {
		n, _ := s.q.CountActiveRunsByHarness(ctx, harnessOfLogin(u.Login))
		u.SpendTodayUsd += s.spentElsewhere(u.Login)
		out = append(out, UsagePB(u, int32(n), st.MaxParallelPerSubscription, st.DailySpendCapUsd))
	}
	return out, nil
}

// LastAgentText is the last message of a run.
func (s *Hub) LastAgentText(ctx context.Context, thread, run string) string {
	texts := s.runTexts(ctx, thread, run)
	if len(texts) == 0 {
		return ""
	}
	return strings.TrimSpace(texts[len(texts)-1])
}

// agentTexts are a run's messages, one after another.
func (s *Hub) agentTexts(ctx context.Context, thread, run string) string {
	return strings.Join(s.runTexts(ctx, thread, run), "\n")
}

// runTexts rebuilds the latest messages of a run from their pieces, oldest first. One message can have more pieces than
// are read here: the first ones of the oldest are read as well.
func (s *Hub) runTexts(ctx context.Context, thread, run string) []string {
	stream := eventlog.ThreadStream(thread)
	evs, err := s.log.Last(ctx, stream, []string{"agent_message"}, 400)
	if err != nil {
		return nil
	}
	if len(evs) > 0 && evs[0].GetAgentMessage().GetAppend() {
		whole, err := s.log.Pieces(ctx, stream, evs[0].Id)
		if err != nil {
			return nil
		}
		evs = append(slices.DeleteFunc(whole, func(ev *pb.StreamEvent) bool { return ev.Seq >= evs[0].Seq }), evs...)
	}
	var order []string
	texts := map[string]string{}
	for _, ev := range evs {
		if !strings.HasPrefix(ev.Id, run+":") {
			continue
		}
		m := ev.GetAgentMessage()
		if m == nil {
			continue
		}
		if _, ok := texts[ev.Id]; ok {
			order = slices.DeleteFunc(order, func(id string) bool { return id == ev.Id })
		}
		order = append(order, ev.Id)
		if m.Append {
			texts[ev.Id] += m.Text
		} else {
			texts[ev.Id] = m.Text
		}
	}
	out := make([]string, 0, len(order))
	for _, id := range order {
		out = append(out, texts[id])
	}
	return out
}
