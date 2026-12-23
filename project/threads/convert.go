package threads

import (
	"encoding/json"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

var jsonIn = protojson.UnmarshalOptions{DiscardUnknown: true}

// NeedsFromJSON reads a thread's stored needs.
func NeedsFromJSON(b []byte) *pb.Needs {
	n := &pb.Needs{}
	_ = jsonIn.Unmarshal(b, n)
	return n
}

// PB is a thread as the apps see it.
func PB(t store.Thread) *pb.Thread {
	return &pb.Thread{
		Id: t.ID, Project: t.ProjectID, Title: t.Title, Goal: t.Goal, State: t.State,
		Reason: t.Reason, Fix: t.Fix, Latest: t.Latest, Needs: NeedsFromJSON(t.Needs), Harness: t.Harness,
		Provider: t.Provider, Model: t.Model, CreatedMs: pgval.Ms(t.CreatedAt), UpdatedMs: pgval.Ms(t.UpdatedAt),
		ScheduleLabel: t.ScheduleLabel, PauseReason: pauseReason(t), Inbound: t.Inbound, Active: t.InTurn, SignIn: t.SignIn,
		PlanNow: t.PlanNow, PlanTotal: t.PlanTotal, PlanStep: t.PlanStep,
		Changes: changesOf(t),
	}
}

// changesOf is what the thread's work changes, nil when nothing is known or nothing changed.
func changesOf(t store.Thread) *pb.Changes {
	c := &pb.Changes{}
	if jsonIn.Unmarshal(t.Changes, c) != nil || c.Files == 0 {
		return nil
	}
	return c
}

// pauseReason: user when you paused it, no_computer when nothing fits (no machine, or no login headroom).
func pauseReason(t store.Thread) string {
	switch {
	case t.State != "paused":
		return ""
	case t.Reason == PausedByYou:
		return "user"
	default:
		return "no_computer"
	}
}

// RunPB is a run as the apps see it.
func RunPB(r store.Run, machineName string) *pb.Run {
	return &pb.Run{
		Id: r.ID, Thread: r.ThreadID, Machine: pgval.Text(r.MachineID), MachineName: machineName, State: r.State,
		Harness: r.Harness, Model: r.Model, StartedMs: pgval.Ms(r.StartedAt), EndedMs: pgval.Ms(r.EndedAt),
	}
}

// UsagePB is a login's usage as the apps see it.
func UsagePB(u store.UsageMeter, running, maxParallel int32, capUSD float64) *pb.Usage {
	return &pb.Usage{
		Login: u.Login, Provider: u.Provider, Utilization: u.Utilization, Window: u.WindowName, ResetsMs: pgval.Ms(u.ResetsAt),
		Status: u.Status, Running: running, MaxParallel: maxParallel, SpendTodayUsd: u.SpendTodayUsd, SpendCapUsd: capUSD,
		Windows: windowsPB(u.Windows),
	}
}

type usageWindow struct {
	Utilization float64 `json:"utilization"`
	ResetsMs    int64   `json:"resetsMs"`
}

var usageWindows = []string{"session", "week"}

func WindowsJSON(u *pb.Usage) []byte {
	all := map[string]usageWindow{}
	for _, w := range u.Windows {
		all[w.Name] = usageWindow{Utilization: w.Utilization, ResetsMs: w.ResetsMs}
	}
	b, _ := json.Marshal(all)
	return b
}

func windowsPB(b []byte) []*pb.UsageWindow {
	all := map[string]usageWindow{}
	_ = json.Unmarshal(b, &all)
	var out []*pb.UsageWindow
	for _, name := range usageWindows {
		if w, ok := all[name]; ok {
			out = append(out, &pb.UsageWindow{Name: name, Utilization: w.Utilization, ResetsMs: w.ResetsMs})
		}
	}
	return out
}

// ProviderOf maps a harness (and model) to its provider. A thread's provider is fixed at start.
func ProviderOf(harness, model string) string {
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
