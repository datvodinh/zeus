package webstack

import (
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

// canHost says whether a connected computer of the broker can take a new project already.
func (ws *webStack) canHost(wb *webBroker) bool {
	if wb.app == nil {
		return false
	}
	res, err := wb.app.Try(&pb.Request_MachineList{MachineList: &pb.MachineList{}})
	if err != nil {
		return false
	}
	for _, m := range res.GetMachines().GetMachines() {
		if m.CanHost && m.Online {
			return true
		}
	}
	return false
}

// waitHost waits until a computer can take a project: one paired a moment ago reports its sign-ins after it joined.
func (ws *webStack) waitHost(wb *webBroker) {
	for end := time.Now().Add(30 * time.Second); !ws.canHost(wb) && time.Now().Before(end); {
		time.Sleep(200 * time.Millisecond)
	}
}
