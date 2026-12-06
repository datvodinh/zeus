package computers

import (
	"encoding/json"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/capability"
	"example.com/app/services/internal/db/gen/store"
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
	// Editor: the daemon was started with an editor's command (VS Code) you may open from the web app.
	Editor bool `json:"editor,omitempty"`
	// Commands a capability node answers.
	Commands []*pb.CapabilityCommand `json:"commands,omitempty"`
	// Hardware is what the computer has, as its daemon read it.
	Hardware *pb.MachineHardware `json:"hardware,omitempty"`
	// Description and Labels are yours: what the computer is for, and free "key=value" notes. Placement reads neither.
	Description string   `json:"description,omitempty"`
	Labels      []string `json:"labels,omitempty"`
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

// CheckedHardware keeps what a daemon said of its hardware, with names cut to a line and no number below 0.
func CheckedHardware(h *pb.MachineHardware) *pb.MachineHardware {
	if h == nil {
		return nil
	}
	cut := func(s string) string {
		if r := []rune(s); len(r) > 120 {
			return string(r[:120])
		}
		return s
	}
	return &pb.MachineHardware{Cpu: cut(h.Cpu), Cores: max(h.Cores, 0), MemoryBytes: max(h.MemoryBytes, 0), DiskBytes: max(h.DiskBytes, 0), Gpu: cut(h.Gpu)}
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
