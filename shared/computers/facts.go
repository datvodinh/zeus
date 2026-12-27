package computers

import (
	"encoding/json"

	"example.com/app/shared/common/capability"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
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
	// Remote: the daemon has the remote desktop's capture helper, whose encoder gives RemoteCodecs. RemoteOn is your
	// switch for it.
	Remote       bool     `json:"remote,omitempty"`
	RemoteCodecs []string `json:"remoteCodecs,omitempty"`
	RemoteOn     bool     `json:"remoteOn,omitempty"`
	// Snapshots: the daemon can take pictures of its own screen; SnapshotsWhy says why it cannot (platform, display,
	// wayland, permission) and is empty for a daemon that does not say. SnapshotsOn is your switch for them,
	// SnapshotsStillMs when the newest was taken since it went on (unix ms; the picture itself is never stored).
	Snapshots    bool   `json:"snapshots,omitempty"`
	SnapshotsWhy string `json:"snapshotsWhy,omitempty"`
	SnapshotsOn  bool   `json:"snapshotsOn,omitempty"`

	SnapshotsStillMs int64 `json:"snapshotsStillMs,omitempty"`
	// Editor: the daemon offers an editor (VS Code) you may open from the web app.
	Editor bool `json:"editor,omitempty"`
	// Settings is what you chose on the computer's page, SettingsSaid what its daemon says holds; nil for one too old.
	Settings     *pb.MachineSettings      `json:"settings,omitempty"`
	SettingsSaid *pb.MachineSettingsState `json:"settingsSaid,omitempty"`
	// AllAgents: the daemon keeps a journal of every agent. An older one does not, and gets none until it has updated.
	AllAgents bool `json:"allAgents,omitempty"`
	// UpdateTo is the release its daemon is too old for, as the broker found; it gets no new agents until it has it. The
	// broker writes it, never the daemon.
	UpdateTo string `json:"updateTo,omitempty"`
	// Commands a capability node answers.
	Commands []*pb.CapabilityCommand `json:"commands,omitempty"`
	// Hardware is what the computer has, as its daemon read it.
	Hardware *pb.MachineHardware `json:"hardware,omitempty"`
	// Description and Labels are yours: what the computer is for, and free "key=value" notes. Placement reads neither.
	// SignIns: which agents are signed in there, as its daemon found. Never the sign-in itself.
	SignIns     []*pb.MachineSignIn `json:"signIns,omitempty"`
	Description string              `json:"description,omitempty"`
	Labels      []string            `json:"labels,omitempty"`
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

// CheckedSignIns keeps what a daemon said of its sign-ins: one row per harness, a known state and kind, names cut to
// a line. At most 16 rows.
func CheckedSignIns(in []*pb.MachineSignIn) []*pb.MachineSignIn {
	cut := func(s string) string {
		if r := []rune(s); len(r) > 120 {
			return string(r[:120])
		}
		return s
	}
	seen := map[string]bool{}
	var out []*pb.MachineSignIn
	for _, x := range in {
		if x.GetHarness() == "" || seen[x.Harness] || len(out) == 16 {
			continue
		}
		seen[x.Harness] = true
		o := &pb.MachineSignIn{Harness: cut(x.Harness), State: x.State, Account: cut(x.Account), Plan: cut(x.Plan), Starts: x.Starts}
		if o.State != "yes" && o.State != "no" {
			o.State = "unknown"
		}
		if o.State == "yes" && (x.Kind == "subscription" || x.Kind == "api_key") {
			o.Kind = x.Kind
		}
		out = append(out, o)
	}
	return out
}

// SignIn is the row a computer's daemon stored for a harness, or nil when it said nothing of it (an older daemon,
// or one that has not looked yet).
func SignIn(rows []*pb.MachineSignIn, harness string) *pb.MachineSignIn {
	for _, r := range rows {
		if r.GetHarness() == harness {
			return r
		}
	}
	return nil
}

// SignInState is yes | no | unknown for a harness on a computer, and "" when its daemon said nothing of it.
func SignInState(rows []*pb.MachineSignIn, harness string) string {
	return SignIn(rows, harness).GetState()
}
