package gateway

import (
	"context"
	"errors"
	"strings"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// errOldDaemon answers editor.trees when the project's computer runs a daemon from before it: the apps show it and
// open the editor as that daemon can.
var errOldDaemon = &wire.Error{
	Code:    "unavailable",
	Message: "The machine that holds this project runs an older daemon, so it cannot list the agents' trees. Update its daemon to see them.",
	Reason:  "old_daemon",
}

// fromOldDaemon is a daemon's answer to a request it was built before: every daemon says "<method> is not about a
// project" for one its project side does not know, and the relay may add both versions after it.
func fromOldDaemon(err error) bool {
	var we *wire.Error
	return errors.As(err, &we) && we.Code == "bad_request" && strings.Contains(we.Message, " is not about a project")
}

// projectTrees are the trees of the project an editor is asked for, from wherever the project's records are; nil
// when the request names no project or no thread.
func (a *session) projectTrees(ctx context.Context, open *pb.EditorOpen) ([]*pb.EditorTree, error) {
	if open.Project == "" || (open.Thread == "" && len(open.Threads) == 0) {
		return nil, nil
	}
	req := &pb.Request{Method: "editor.trees", Params: &pb.Request_EditorTreesGet{EditorTreesGet: &pb.EditorTreesGet{Project: open.Project}}}
	res, ok, err := a.s.Project.Request(ctx, a.who, a, req)
	switch {
	case errors.Is(err, errOldDaemon) || fromOldDaemon(err):
		return oldDaemonTree(open)
	case err != nil:
		return nil, err
	case !ok:
		return nil, wire.Errf("not_found", "no such project")
	}
	return res.GetEditorTrees().GetTrees(), nil
}

// oldDaemonTree opens one thread's folder on the computer asked, unnamed, as editors did before editor.trees; a
// workspace of several trees needs their records, so it is refused.
func oldDaemonTree(open *pb.EditorOpen) ([]*pb.EditorTree, error) {
	asked := open.Threads
	if len(asked) == 0 {
		asked = []string{open.Thread}
	}
	if len(asked) != 1 || asked[0] == "" || (open.Thread != "" && open.Thread != asked[0]) {
		return nil, errOldDaemon
	}
	return []*pb.EditorTree{{Thread: asked[0], Machine: open.Machine}}, nil
}
