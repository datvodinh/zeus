package chat

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"example.com/app/project/agents"
	"example.com/app/project/placement"
	"example.com/app/shared/common/text"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// standing is how a project stands right now, as its coordinator sees it: the fleet and list_threads tools answer with
// it, a program that knows nothing yet is told it, and it comes with a person's words and with a machine that is gone.
type standing struct {
	machines []machineNow
	threads  []threadNow
}

// machineNow is a machine. Of one that the project has to ask for, no more is said than these fields.
type machineNow struct {
	Name   string `json:"name"`
	OS     string `json:"os"`
	Access string `json:"access"`
	Online bool   `json:"online"`
	Away   string `json:"away_for,omitempty"`
	*machineMore
}

type machineMore struct {
	Role string `json:"role"`
	// Agents are those that it has, each with what keeps a thread from starting with it there.
	Agents  []string `json:"agents"`
	Running int      `json:"running"`
	Room    int      `json:"room"`
	// Threads are this project's that have an agent there.
	Threads []string `json:"threads,omitempty"`
	Apps    []string `json:"apps,omitempty"`
	// What you wrote about it, and what it has: for the coordinator to read, not a rule for placing work.
	Description string         `json:"description,omitempty"`
	Labels      []string       `json:"labels,omitempty"`
	Hardware    map[string]any `json:"hardware,omitempty"`
}

type threadNow struct {
	Thread string `json:"thread"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Agent  string `json:"agent,omitempty"`
	Model  string `json:"model,omitempty"`
	// Machine is where its agent is, if it is anywhere.
	Machine string `json:"machine,omitempty"`
	// Alive says whether its agent is there, or why not; LastSign when that did something last, and Latest what.
	Alive    string `json:"alive,omitempty"`
	LastSign string `json:"last_sign"`
	Latest   string `json:"latest"`
}

func (s *Coordinator) now(ctx context.Context, project string) (*standing, error) {
	access, err := s.Inbox.MachineAccess(ctx, project)
	if err != nil {
		return nil, err
	}
	rows, err := s.q.ListMachines(ctx)
	if err != nil {
		return nil, err
	}
	fits, err := s.Hub.Candidates(ctx)
	if err != nil {
		return nil, err
	}
	threads, err := s.q.ThreadsNow(ctx, project)
	if err != nil {
		return nil, err
	}
	st, away, as := &standing{}, map[string]string{}, s.Hub.Agents.List(ctx)
	for _, m := range rows {
		n := machineNow{Name: m.Name, OS: m.Os, Access: access[m.ID], Online: s.online.Is(m.ID)}
		if gone, yes := s.online.AwayFor(m.ID); yes {
			if m.LastSeen.Valid {
				gone = time.Since(m.LastSeen.Time)
			}
			n.Away = span(gone)
			away[m.ID] = n.Away
		}
		k := slices.IndexFunc(fits, func(c placement.Machine) bool { return c.ID == m.ID })
		if n.Access == "" || k < 0 {
			continue
		}
		if n.Access != "ask" {
			n.machineMore = more(m, &fits[k], as)
			for i := range threads {
				if t := &threads[i]; t.Machine == m.ID && active(t) {
					n.Threads = append(n.Threads, t.Thread.Title)
				}
			}
		}
		st.machines = append(st.machines, n)
	}
	for i := range threads {
		t := &threads[i]
		n := threadNow{
			Thread: t.Thread.ID, Title: t.Thread.Title, State: t.Thread.State,
			LastSign: span(time.Since(t.Sign.Time)) + " ago", Latest: t.Thread.Latest,
		}
		if n.State != "done" {
			n.Agent, n.Model, n.Alive = t.Thread.Harness, t.Thread.Model, alive(t, away[t.Machine])
		}
		if active(t) {
			n.Machine = t.MachineName
		}
		st.threads = append(st.threads, n)
	}
	return st, nil
}

func more(m store.Machine, c *placement.Machine, as []*pb.Agent) *machineMore {
	f := computers.FactsOf(m)
	o := &machineMore{
		Role: m.Role, Agents: []string{}, Running: c.Running, Room: max(0, c.Capacity-c.Running), Apps: f.Apps,
		Description: f.Description, Labels: f.Labels,
	}
	if !runsThreads(m.Role) {
		o.Room = 0
	}
	for _, h := range agents.Usable(m, f.Harnesses, as) {
		in := computers.SignIn(f.SignIns, h)
		switch {
		case h == "script":
			continue
		case slices.Contains(c.NoKey, h):
			h += " (no key)"
		case !slices.Contains(c.Harnesses, h):
			h += " (at its limit)"
		case in.GetState() == "no" && in.GetStarts():
			h += " (not signed in: the person signs it in from the app, under Machines, Agents)"
		case in.GetState() == "no":
			h += " (not signed in)"
		}
		o.Agents = append(o.Agents, h)
	}
	if h := f.Hardware; h != nil {
		o.Hardware = map[string]any{"cpu": h.Cpu, "cores": h.Cores, "memory_gb": h.MemoryBytes >> 30, "disk_gb": h.DiskBytes >> 30, "gpu": h.Gpu}
	}
	return o
}

// runsThreads is not so for a machine that has coordinators only, or that only answers commands.
func runsThreads(role string) bool { return role == "code" || role == "computer" }

func active(t *store.ThreadsNowRow) bool {
	return slices.Contains([]string{"queued", "starting", "running", "handing_off"}, t.RunState)
}

// alive says whether a thread's agent is there. away is for how long its machine is not, if so.
func alive(r *store.ThreadsNowRow, away string) string {
	t := &r.Thread
	switch {
	case !active(r) && t.Reason != "":
		return "no (" + strings.TrimSpace(strings.TrimSuffix(t.Reason, ".")+". "+t.Fix) + ")"
	case !t.InTurn:
		return "between turns"
	case active(r) && away != "":
		return "no (" + r.MachineName + " has been away for " + away + ")"
	case t.SignIn != "":
		return "no (it waits for a sign-in)"
	case r.RunState != "running":
		return "starting"
	}
	return "yes"
}

// span is how long something is, in its largest unit.
func span(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", max(0, int(d.Seconds())))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

// brief leaves out the threads that are done, and of many others those that changed last stay.
func (st *standing) brief() *standing {
	open := slices.DeleteFunc(slices.Clone(st.threads), func(t threadNow) bool { return t.State == "done" })
	return &standing{machines: st.machines, threads: open[:min(len(open), 20)]}
}

// machineGone is the event of a machine whose threads go elsewhere: it is waited for no more, or takes none now.
const machineGone = "machine.gone"

// MachineLost tells the coordinators of such a machine, each one which threads of its project were at work there.
func (s *Coordinator) MachineLost(ctx context.Context, machine, why string, went []store.Thread) {
	in := map[string][]string{}
	for _, t := range went {
		if t.Harness != "script" {
			in[t.ProjectID] = append(in[t.ProjectID], fmt.Sprintf("%s %q", t.ID, text.OneLine(t.Title, 100)))
		}
	}
	name := s.Hub.MachineName(ctx, machine)
	for project, threads := range in {
		s.Wake(ctx, project, machineGone, s.host.Envelope(machineGone, machine, "machine", "coordinator", name,
			why+". These threads were at work there: "+strings.Join(threads, ", ")+". Each goes on with a new agent, from what was saved last, as soon as a machine can take it."))
	}
}

// String has a line for each machine that the project may use, and for each thread. Whatever an agent wrote stays in its
// line.
func (st *standing) String() string {
	var sb strings.Builder
	sb.WriteString("Machines:\n")
	for _, m := range st.machines {
		switch {
		case m.Access == "ask":
		case !m.Online:
			fmt.Fprintf(&sb, "- %s (%s, %s): away for %s\n", m.Name, m.OS, m.Role, m.Away)
		case !runsThreads(m.Role):
			fmt.Fprintf(&sb, "- %s (%s, %s): connected, takes no threads\n", m.Name, m.OS, m.Role)
		default:
			fmt.Fprintf(&sb, "- %s (%s, %s): connected, %d running, room for %d more, agents: %s\n", m.Name, m.OS, m.Role, m.Running, m.Room, strings.Join(m.Agents, ", "))
		}
	}
	sb.WriteString("Threads:\n")
	for _, t := range st.threads {
		sb.WriteString(t.String() + "\n")
	}
	return sb.String()
}

func (t threadNow) String() string {
	s := fmt.Sprintf("- %s %q [%s]", t.Thread, text.OneLine(t.Title, 100), t.State)
	if t.Alive != "" {
		s += " alive: " + text.OneLine(t.Alive, 200) + ", " + strings.TrimSpace(t.Agent+" "+t.Model)
		if t.Machine != "" {
			s += " on " + t.Machine
		}
		s += ", last sign " + t.LastSign
	}
	return s + ": " + text.OneLine(t.Latest, 140)
}
