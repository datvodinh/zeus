package broker

import (
	"encoding/json"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/store"
)

func ms(t pgtype.Timestamptz) int64 {
	if !t.Valid {
		return 0
	}
	return t.Time.UnixMilli()
}

func text(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

func ptext(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

func projectPB(p store.Project, needsYou int32) *pb.Project {
	return &pb.Project{Id: p.ID, Name: p.Name, Instructions: p.Instructions, CreatedMs: ms(p.CreatedAt), NeedsYou: needsYou, Repos: p.Repos, Machines: p.Machines, Env: p.Env, SessionVisibility: p.SessionVisibility, Icon: p.Icon, Color: p.Color}
}

func needsFromJSON(b []byte) *pb.Needs {
	n := &pb.Needs{}
	_ = jsonIn.Unmarshal(b, n)
	return n
}

func threadPB(t store.Thread) *pb.Thread {
	return &pb.Thread{
		Id: t.ID, Project: t.ProjectID, Title: t.Title, Goal: t.Goal, State: t.State,
		Reason: t.Reason, Fix: t.Fix, Latest: t.Latest, Needs: needsFromJSON(t.Needs), Harness: t.Harness,
		Provider: t.Provider, Model: t.Model, CreatedMs: ms(t.CreatedAt), UpdatedMs: ms(t.UpdatedAt),
		ScheduleLabel: t.ScheduleLabel, PauseReason: pauseReason(t), Inbound: t.Inbound, Active: t.InTurn, SignIn: t.SignIn,
		PlanNow: t.PlanNow, PlanTotal: t.PlanTotal,
	}
}

// pauseReason: user when you paused it, no_computer when nothing fits (no machine, or no login headroom).
func pauseReason(t store.Thread) string {
	switch {
	case t.State != "paused":
		return ""
	case t.Reason == pausedByYou:
		return "user"
	default:
		return "no_computer"
	}
}

func runPB(r store.Run, machineName string) *pb.Run {
	return &pb.Run{
		Id: r.ID, Thread: r.ThreadID, Machine: text(r.MachineID), MachineName: machineName, State: r.State,
		Harness: r.Harness, Model: r.Model, StartedMs: ms(r.StartedAt), EndedMs: ms(r.EndedAt),
	}
}

// machineFacts is what a daemon reports about its host.
type machineFacts struct {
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

func (f machineFacts) hostOn() bool       { return f.HostScreen && f.HostOn }
func (f machineFacts) agentsOnHost() bool { return f.hostOn() && f.AgentsOnHost }

func factsOf(m store.Machine) machineFacts {
	var f machineFacts
	_ = json.Unmarshal(m.Facts, &f)
	return f
}

func machinePB(m store.Machine, online bool, running int, lastRun pgtype.Timestamptz) *pb.Machine {
	f := factsOf(m)
	activity := "off"
	if online {
		activity = "idle"
		if running > 0 {
			activity = "work"
		}
	}
	return &pb.Machine{
		Id: m.ID, Name: m.Name, Role: m.Role, Env: m.Env, Os: m.Os, Arch: m.Arch, Apps: f.Apps, Harnesses: usableHarnesses(m, f.Harnesses, nil),
		Repos: f.Repos, Status: m.Status, Online: online, Activity: activity, LastSeenMs: ms(m.LastSeen), Version: m.Version,
		Sandbox: f.Sandbox, HostScripts: f.HostScripts, Commands: f.Commands, LastActiveMs: ms(lastRun),
		Screen: &pb.MachineScreen{Sandbox: f.Desktops, Host: f.HostScreen, HostOn: f.hostOn(), AgentsOnHost: f.agentsOnHost()},
	}
}

func usagePB(u store.UsageMeter, running, maxParallel int32, capUSD float64) *pb.Usage {
	return &pb.Usage{
		Login: u.Login, Provider: u.Provider, Utilization: u.Utilization, Window: u.WindowName, ResetsMs: ms(u.ResetsAt),
		Status: u.Status, Running: running, MaxParallel: maxParallel, SpendTodayUsd: u.SpendTodayUsd, SpendCapUsd: capUSD,
	}
}

// providerOf maps a harness (and model) to its provider. A thread's provider is fixed at start.
func providerOf(harness, model string) string {
	switch harness {
	case "claude-code", "computer-use":
		return "anthropic"
	case "codex":
		return "openai"
	case "gemini-cli":
		return "google"
	case "grok-build":
		return "xai"
	case "opencode":
		if i := strings.Index(model, "/"); i > 0 {
			return model[:i]
		}
		return "opencode"
	}
	return harness
}

// sameProvider says whether model belongs to the thread's provider.
func sameProvider(harness, provider, model string) bool {
	m := strings.ToLower(model)
	switch provider {
	case "anthropic":
		return strings.Contains(m, "claude") || m == "opus" || m == "sonnet" || m == "haiku" || m == "fable" ||
			strings.HasPrefix(m, "opus") || strings.HasPrefix(m, "sonnet") || strings.HasPrefix(m, "haiku") || strings.HasPrefix(m, "fable")
	case "openai":
		return strings.HasPrefix(m, "gpt") || strings.HasPrefix(m, "o") || strings.HasPrefix(m, "codex")
	case "google":
		return strings.HasPrefix(m, "gemini")
	case "xai":
		return strings.HasPrefix(m, "grok")
	}
	return providerOf(harness, model) == provider
}
