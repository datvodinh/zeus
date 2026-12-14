package editor

import (
	"slices"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// Pick is the trees an editor on machine opens: the threads asked (or the one thread of an older app), each one of
// the project's trees and held by that computer. Nil when no thread is named: the computer's own folder, as before.
func Pick(project []*pb.EditorTree, machine string, req *pb.EditorOpen) ([]*pb.EditorTree, error) {
	asked := req.Threads
	if len(asked) == 0 && req.Thread != "" {
		asked = []string{req.Thread}
	}
	var out []*pb.EditorTree
	for _, id := range asked {
		if slices.ContainsFunc(out, func(t *pb.EditorTree) bool { return t.Thread == id }) {
			continue
		}
		i := slices.IndexFunc(project, func(t *pb.EditorTree) bool { return t.Thread == id })
		switch {
		case i < 0:
			return nil, &wire.Error{Code: "forbidden", Message: "that thread is not one of this project's", Reason: "tree"}
		case project[i].Machine == "":
			return nil, &wire.Error{Code: "forbidden", Message: "“" + project[i].Title + "” has not run yet: it has no folder", Reason: "tree"}
		case project[i].Machine != machine:
			return nil, &wire.Error{Code: "forbidden", Message: "“" + project[i].Title + "” works on " + project[i].MachineName, Reason: "tree"}
		}
		out = append(out, project[i])
	}
	return out, nil
}
