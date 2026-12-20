package gateway

import (
	"context"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/broker/pkg/auth"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// wakeWait is how long a new project waits for its computer's project side when WakeWait is zero.
const wakeWait = 20 * time.Second

// NoHost is the refusal of a new project when no computer can run its coordinator.
func NoHost() error {
	return &wire.Error{Code: "unavailable", Message: "Pair a computer that can run a coordinator first", Reason: "no_host"}
}

// Away is the refusal of a new project whose computer cannot be woken.
func Away(name string) error {
	return &wire.Error{Code: "unavailable", Message: name + " is offline: choose another computer or wait for it", Reason: "away"}
}

// newProject makes a project on the computer that will hold its records: the one you named, or the one its
// coordinator would take. The broker keeps none itself, so with no such computer, or one that does not wake, the
// project is refused and nothing is written.
func (r *Routed) newProject(ctx context.Context, who auth.Identity, req *pb.Request) (*pb.Response, bool, error) {
	machine := req.GetProjectCreate().GetCoordinatorMachine()
	if machine != "" && r.CheckHost != nil {
		if err := r.CheckHost(ctx, machine); err != nil {
			return nil, true, err
		}
	}
	if machine == "" {
		if machine = r.PickHost(ctx); machine == "" {
			return nil, true, NoHost()
		}
		req = proto.Clone(req).(*pb.Request)
		req.GetProjectCreate().CoordinatorMachine = machine
	}
	if !r.wake(ctx, who, machine) {
		name := machine
		if r.MachineName != nil {
			if n := r.MachineName(ctx, machine); n != "" {
				name = n
			}
		}
		return nil, true, Away(name)
	}
	return r.create(ctx, who, machine, req)
}

// wake waits a moment for a computer's project side to run, asking the computer how it is first: that opens its
// records when it never held a project. False when it does not run in time.
func (r *Routed) wake(ctx context.Context, who auth.Identity, machine string) bool {
	if r.Homes.Running(machine) {
		return true
	}
	wait := r.WakeWait
	if wait == 0 {
		wait = wakeWait
	}
	deadline := time.Now().Add(wait)
	// A computer that was just approved connects a moment after: asking it before it is here would ask nobody.
	waiting, cancel := context.WithDeadline(ctx, deadline)
	here := r.Relay.Await(waiting, machine)
	cancel()
	if !here {
		return false
	}
	_, _ = r.Relay.To(ctx, who.UserID, machine, "", &pb.RelayCall{Call: &pb.RelayCall_HostInfo{HostInfo: &pb.HostInfoGet{}}})
	for time.Now().Before(deadline) {
		if r.Homes.Running(machine) {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(100 * time.Millisecond):
		}
	}
	return false
}

// create makes a project on the computer that will hold its records, and writes down that it is there.
func (r *Routed) create(ctx context.Context, who auth.Identity, machine string, req *pb.Request) (*pb.Response, bool, error) {
	res, err := r.Relay.Ask(r.stepped(ctx, who, req), who.UserID, who.Name, machine, "", req)
	if err != nil {
		return nil, true, err
	}
	pr := res.GetProject().GetProject()
	if err := r.Homes.SetProjectHome(ctx, pr.GetId(), machine); err != nil {
		return nil, true, err
	}
	r.Homes.SaveProject(ctx, pr)
	return res, true, nil
}
