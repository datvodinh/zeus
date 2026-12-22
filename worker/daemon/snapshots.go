package daemon

import (
	"context"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/media"
	"example.com/app/worker/daemon/capture/still"
	"example.com/app/worker/daemon/snapshots"
)

// newSnapshots takes the pictures of this computer's own screen once the broker says on; nothing is taken before.
func (d *Daemon) newSnapshots() *snapshots.Service {
	return snapshots.New(snapshots.Config{
		Rules: snapshots.Default, Poll: 10 * time.Second,
		Can: snapshots.Can, Read: snapshots.Read,
		Take:   func() (media.Still, error) { return still.Take("") },
		Send:   d.sendSnapshot,
		Report: d.reportSnapshots,
	})
}

func (d *Daemon) sendSnapshot(ctx context.Context, s media.Still) {
	_, _ = d.Call(ctx, &pb.Request{Params: &pb.Request_ScreenFrame{ScreenFrame: &pb.ScreenFrame{
		Desktop: "snapshot:" + d.st.MachineID, Jpeg: s.JPEG, Width: int32(s.Width), Height: int32(s.Height),
	}}})
}

func (d *Daemon) reportSnapshots(ctx context.Context, state, reason string) {
	_, _ = d.Call(ctx, &pb.Request{Params: &pb.Request_SnapshotReport{SnapshotReport: &pb.SnapshotReport{State: state, Reason: reason}}})
}

// snapshotFacts says whether this computer can take pictures of its own screen, off until the broker turns them on.
func snapshotFacts() *pb.ScreenSnapshots {
	if why := snapshots.Support(); why != "" {
		return &pb.ScreenSnapshots{State: "unavailable", Reason: why}
	}
	return &pb.ScreenSnapshots{State: "off"}
}
