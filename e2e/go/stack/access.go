package stack

import (
	"context"
	"errors"
	"slices"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

// A test's projects may use every paired computer, so a test says what it is about and not which computers its
// project may use. A test of the asking sets Options.AskFirst: its projects then start, as yours do, with only the
// computer their coordinator runs on.

// allowMachines lets every project the app lists always use every approved computer that runs threads. A computer
// approved a moment ago may not have reached the computer that keeps the project yet, so a refusal is tried again.
func (b *Broker) allowMachines(a *App) {
	if b.askFirst {
		return
	}
	b.AllowMachines(a)
}

// AllowMachines is allowMachines for a stack another program drives: the web and Apple tests call it after they
// make a project or pair a computer, and a test of the asking does not.
func (b *Broker) AllowMachines(a *App) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for ctx.Err() == nil && !b.allowOnce(ctx, a) {
		time.Sleep(100 * time.Millisecond)
	}
}

// allowOnce is one pass of allowMachines; false when a project still misses a computer.
func (b *Broker) allowOnce(ctx context.Context, a *App) bool {
	call := func(p any) (*pb.Response, error) {
		req := &pb.Request{}
		setParams(req, p)
		return a.conn.call(ctx, req)
	}
	ms, err := call(&pb.Request_MachineList{MachineList: &pb.MachineList{}})
	if err != nil {
		return true
	}
	ps, err := call(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}})
	if err != nil {
		return true
	}
	done := true
	for _, p := range ps.GetProjects().GetProjects() {
		var missing []string
		for _, m := range ms.GetMachines().GetMachines() {
			if m.Status == "approved" && m.Role != "capability" && m.Id != p.CoordinatorMachine && !slices.Contains(p.Machines, m.Id) {
				missing = append(missing, m.Id)
			}
		}
		if len(missing) == 0 {
			continue
		}
		up := &pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{
			Id: p.Id, Name: p.Name, Instructions: p.Instructions, Repos: p.Repos, SessionVisibility: p.SessionVisibility,
			Icon: p.Icon, Color: p.Color, AllowMachines: missing,
		}}
		_, err := call(up)
		var e *RPCError
		if errors.As(err, &e) && e.Reason == "passkey" && a.br != nil {
			// Always allowing takes the passkey of a person who has one.
			_ = a.br.TryStepUp()
			_, err = call(up)
		}
		if errors.As(err, &e) && e.Code == "not_found" {
			done = false
		}
	}
	return done
}
