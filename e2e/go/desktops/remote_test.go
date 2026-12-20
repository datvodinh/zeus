package desktops

import (
	"errors"
	"testing"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A broker without the remote desktop's sessions offers none: a computer lists no remote desktop, and opening one,
// answering an offer or turning it on is refused as unavailable on this broker's version, not as a stranger's method.
func TestNoRemoteDesktopBeforeItsSessions(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	app.Subscribe("fleet")
	b.Pair(app, stack.MachineOpts{Name: "desk", Role: "computer"})
	var desk *pb.Machine
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == "desk" {
			desk = m
		}
	}
	if desk == nil || desk.GetScreen().GetRemote() != nil {
		t.Fatalf("machine %+v", desk)
	}
	kit.StepUp(t, br)
	on := true
	for what, p := range map[string]any{
		"opened":   &pb.Request_RemoteWatch{RemoteWatch: &pb.RemoteWatch{Machine: desk.Id, On: true, Codecs: []string{"h264"}}},
		"answered": &pb.Request_RemoteAnswer{RemoteAnswer: &pb.RemoteAnswer{Session: "s", Sdp: "v=0"}},
		"turned on": &pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{
			Machine: desk.Id, Decision: "update", RemoteDesktop: &on,
		}},
	} {
		_, err := app.Try(p)
		var re *stack.RPCError
		if !errors.As(err, &re) || re.Code != "unavailable" || re.Reason != "version" {
			t.Errorf("%s: %v", what, err)
		}
	}
}
