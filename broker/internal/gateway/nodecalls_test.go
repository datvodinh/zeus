package gateway

import (
	"slices"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func nodeCalls(at ...int64) *pb.Response {
	l := &pb.NodeCallList{}
	for _, ms := range at {
		l.Calls = append(l.Calls, &pb.CapabilityCallInfo{AtMs: ms})
	}
	return &pb.Response{Result: &pb.Response_NodeCalls{NodeCalls: l}}
}

func TestAddNodeCallsKeepsTheLatestOfEveryPlaceNewestFirst(t *testing.T) {
	t.Parallel()
	all := nodeCalls(50, 30, 10)
	addNodeCalls(all, nodeCalls(40, 20))
	var got []int64
	for _, c := range all.GetNodeCalls().GetCalls() {
		got = append(got, c.AtMs)
	}
	if want := []int64{50, 40, 30, 20, 10}; !slices.Equal(got, want) {
		t.Errorf("calls at %v, want %v", got, want)
	}

	many := make([]int64, recentNodeCalls)
	for i := range many {
		many[i] = int64(1000 - i)
	}
	all = nodeCalls(many...)
	addNodeCalls(all, nodeCalls(2000, 1))
	if n := len(all.GetNodeCalls().GetCalls()); n != recentNodeCalls {
		t.Fatalf("%d calls, want %d", n, recentNodeCalls)
	}
	if first := all.GetNodeCalls().GetCalls()[0].AtMs; first != 2000 {
		t.Errorf("the newest call is at %d, want the other place's at 2000", first)
	}

	refused := &pb.Response{}
	addNodeCalls(refused, nodeCalls(1))
	if refused.GetNodeCalls() != nil {
		t.Errorf("a list was made up for an answer that had none: %v", refused)
	}
}
