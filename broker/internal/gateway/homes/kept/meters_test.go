package kept

import (
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestAMeterFoldsWhatEachComputerSaw(t *testing.T) {
	t.Parallel()
	minute := time.Minute.Milliseconds()
	const at = int64(1_700_000_000_000)
	cases := []struct {
		name   string
		theirs *pb.Usage
		want   *pb.Usage
	}{
		{
			"a later window is the news, even when emptier",
			&pb.Usage{Login: "claude", Running: 1, Utilization: 0.1, Window: "7d", ResetsMs: at + minute + 1, Status: "fresh"},
			&pb.Usage{Login: "claude", Running: 3, Utilization: 0.1, Window: "7d", ResetsMs: at + minute + 1, Status: "fresh", MaxParallel: 4},
		},
		{
			"within one window the fuller reading wins",
			&pb.Usage{Login: "claude", Running: 1, Utilization: 0.9, Window: "5h", ResetsMs: at + 10, Status: "limited"},
			&pb.Usage{Login: "claude", Running: 3, Utilization: 0.9, Window: "5h", ResetsMs: at + 10, Status: "limited", MaxParallel: 4},
		},
		{
			"within one window an emptier reading changes nothing",
			&pb.Usage{Login: "claude", Running: 1, Utilization: 0.2, Window: "x", ResetsMs: at - 10, Status: "stale"},
			&pb.Usage{Login: "claude", Running: 3, Utilization: 0.4, Window: "5h", ResetsMs: at, Status: "ok", MaxParallel: 4},
		},
		{
			"an earlier window is old news, even when fuller",
			&pb.Usage{Login: "claude", Utilization: 1, Window: "old", ResetsMs: at - minute, Status: "limited"},
			&pb.Usage{Login: "claude", Running: 2, Utilization: 0.4, Window: "5h", ResetsMs: at, Status: "ok", MaxParallel: 4},
		},
		{
			"exactly a minute later is still the same window",
			&pb.Usage{Login: "claude", Utilization: 0.1, Window: "next", ResetsMs: at + minute, Status: "fresh"},
			&pb.Usage{Login: "claude", Running: 2, Utilization: 0.4, Window: "5h", ResetsMs: at, Status: "ok", MaxParallel: 4},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := &pb.Usage{Login: "claude", Running: 2, Utilization: 0.4, Window: "5h", ResetsMs: at, Status: "ok", MaxParallel: 4}
			if add(got, c.theirs); !proto.Equal(got, c.want) {
				t.Errorf("usage = %v\nwant    %v", got, c.want)
			}
		})
	}
}

func TestAMeterFoldsEachWindowOnItsOwn(t *testing.T) {
	t.Parallel()
	const at = int64(1_700_000_000_000)
	window := func(name string, used float64, resets int64) *pb.UsageWindow {
		return &pb.UsageWindow{Name: name, Utilization: used, ResetsMs: resets}
	}
	got := &pb.Usage{Login: "claude", Windows: []*pb.UsageWindow{window("session", 0.4, at)}}
	add(got, &pb.Usage{Login: "claude", Windows: []*pb.UsageWindow{window("session", 0.6, at), window("week", 0.2, at)}})
	add(got, &pb.Usage{Login: "claude", Windows: []*pb.UsageWindow{window("session", 0.5, at), window("week", 0.1, at+time.Hour.Milliseconds())}})
	want := &pb.Usage{Login: "claude", Windows: []*pb.UsageWindow{window("session", 0.6, at), window("week", 0.1, at+time.Hour.Milliseconds())}}
	if !proto.Equal(got, want) {
		t.Errorf("usage = %v\nwant    %v", got, want)
	}
}
