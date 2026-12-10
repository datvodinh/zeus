package gateway

import (
	"cmp"
	"slices"

	pb "example.com/app/shared/gen/protocolv1"
)

// recentNodeCalls is how many calls a node's detail lists, as each place's own query keeps.
const recentNodeCalls = 20

// addNodeCalls folds one place's calls to a node into the list: each place keeps the calls its own projects' threads
// made, and the detail shows the latest of them all.
func addNodeCalls(all, theirs *pb.Response) {
	if all.GetNodeCalls() == nil {
		return
	}
	l := all.GetNodeCalls()
	l.Calls = append(l.Calls, theirs.GetNodeCalls().GetCalls()...)
	slices.SortStableFunc(l.Calls, func(a, b *pb.CapabilityCallInfo) int { return cmp.Compare(b.AtMs, a.AtMs) })
	l.Calls = l.Calls[:min(len(l.Calls), recentNodeCalls)]
}
