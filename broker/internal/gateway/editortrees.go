package gateway

import (
	"context"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// projectTrees are the trees of the project an editor is asked for, from wherever the project's records are; nil
// when the request names no project or no thread.
func (a *session) projectTrees(ctx context.Context, open *pb.EditorOpen) ([]*pb.EditorTree, error) {
	if open.Project == "" || (open.Thread == "" && len(open.Threads) == 0) {
		return nil, nil
	}
	req := &pb.Request{Method: "editor.trees", Params: &pb.Request_EditorTreesGet{EditorTreesGet: &pb.EditorTreesGet{Project: open.Project}}}
	res, ok, err := a.s.Project.Request(ctx, a.who, a, req)
	switch {
	case err != nil:
		return nil, err
	case !ok:
		return nil, wire.Errf("not_found", "no such project")
	}
	return res.GetEditorTrees().GetTrees(), nil
}
