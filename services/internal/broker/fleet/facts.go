package fleet

import (
	"encoding/json"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/common/capability"
)

// Facts is what a daemon reports about its host.
type Facts struct {
	Apps      []string `json:"apps"`
	Harnesses []string `json:"harnesses"`
	Repos     []string `json:"repos"`
	Secrets   []string `json:"secrets"`
	Capacity  int      `json:"capacity"`
	// Sandbox: the daemon can sandbox scripts. HostScripts: you allowed scripts on the host.
	Sandbox bool `json:"sandbox"`
	// Desktops: the daemon runs sandbox desktops (Docker or Podman and the sidecar).
	Desktops    bool `json:"desktops"`
	HostScripts bool `json:"hostScripts"`
	// HostScreen: the daemon can show the computer's real screen. HostOn and AgentsOnHost are your two switches for it.
	HostScreen   bool `json:"hostScreen"`
	HostOn       bool `json:"hostOn"`
	AgentsOnHost bool `json:"agentsOnHost"`
	// Commands a capability node answers.
	Commands []*pb.CapabilityCommand `json:"commands,omitempty"`
}

// HostShown: the real screen is there and you switched it on.
func (f Facts) HostShown() bool { return f.HostScreen && f.HostOn }

// AgentsOnScreen: agents may also use the real screen.
func (f Facts) AgentsOnScreen() bool { return f.HostShown() && f.AgentsOnHost }

// FactsOf reads a machine's stored facts.
func FactsOf(m store.Machine) Facts {
	var f Facts
	_ = json.Unmarshal(m.Facts, &f)
	return f
}

// CheckedCommands keeps the commands a capability node may declare; any other role declares none.
func CheckedCommands(role string, cmds []*pb.CapabilityCommand) []*pb.CapabilityCommand {
	if role != "capability" {
		return nil
	}
	var out []*pb.CapabilityCommand
	for _, c := range cmds {
		if capability.Check(c) == nil && capability.Find(out, c.Name) == nil {
			out = append(out, c)
		}
	}
	return out
}
