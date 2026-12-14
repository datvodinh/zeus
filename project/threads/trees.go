package threads

import (
	"context"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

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
