// Package placement picks a computer and agent for a thread's needs: filter, then rank. Pure, no I/O.
package placement

import (
	"slices"
	"sort"
	"strings"
)

// Needs mirrors protocol.v1.Needs.
type Needs struct {
	Kind    string
	OS      string
	Apps    []string
	Repo    string
	Secrets []string
	Prefer  []string
	// Runtime for scripts: sandbox | host | "" (either); Script marks a script run.
	Runtime string
	Script  bool
}

// Machine is a placement candidate.
type Machine struct {
	ID        string
	Name      string
	Role      string
	OS        string
	Apps      []string
	Harnesses []string
	Repos     []string
	Secrets   []string
	Online    bool
	Approved  bool
	Running   int
	Capacity  int
	// Sandbox: can sandbox scripts. HostScripts: allowed to run scripts on the host.
	Sandbox     bool
	HostScripts bool
	// NoKey are the harnesses the computer has but cannot run: they run on a provider key only, and its daemon says
	// there is none in its environment. They are not in Harnesses.
	NoKey []string
	// Spent are the harnesses whose key has cost its day's limit. They are not in Harnesses either.
	Spent []string
	// Old: its daemon is older than the broker has it be, and gets no agent until it has updated itself.
	Old bool
}

// Decision is where a thread runs, or why it is paused and how to fix it.
type Decision struct {
	Machine string
	Harness string
	Reason  string
	Paused  bool
	Fix     string
}

// Request is one placement question.
type Request struct {
	Needs Needs
	// Harness fixed by the thread (a move keeps it), or empty for any.
	Harness string
	// Harnesses with headroom on their login, in preference order. Empty means any the machine has.
	Available []string
	// Machines to avoid (the one a run just left).
	Avoid []string
}

// Place filters the candidates, ranks the rest and returns the best.
func Place(req Request, machines []Machine) Decision {
	n := req.Needs
	kind := n.Kind
	if kind == "" {
		kind = "code"
	}
	var fits []Machine
	reasons := map[string]int{}
	noKey := ""
	for _, m := range machines {
		switch {
		case !m.Approved:
			continue
		case slices.Contains(req.Avoid, m.ID):
			reasons["avoid"]++
		case !m.Online:
			reasons["offline"]++
		case !roleFits(kind, m.Role):
			reasons["role"]++
		case n.OS != "" && !strings.EqualFold(n.OS, m.OS):
			reasons["os"]++
		case !containsAll(m.Apps, n.Apps):
			reasons["apps"]++
		case !containsAll(m.Secrets, n.Secrets):
			reasons["secrets"]++
		case kind != "capability" && pickHarness(req, m) == "":
			if h := oneOf(req, m.NoKey); h != "" {
				reasons["nokey"]++
				noKey = h
			} else if oneOf(req, m.Spent) != "" {
				reasons["spent"]++
			} else {
				reasons["harness"]++
			}
		case n.Script && !scriptFits(n.Runtime, m):
			reasons["sandbox"]++
		case m.Old:
			reasons["old"]++
		case m.Capacity > 0 && m.Running >= m.Capacity:
			reasons["busy"]++
		default:
			fits = append(fits, m)
		}
	}
	if len(fits) == 0 {
		return paused(req, reasons, noKey)
	}
	sort.SliceStable(fits, func(i, j int) bool { return better(n, fits[i], fits[j]) })
	best := fits[0]
	d := Decision{Machine: best.ID, Harness: pickHarness(req, best)}
	switch {
	case slices.Contains(n.Prefer, best.Name):
		d.Reason = "your preferred machine"
	case n.Repo != "" && slices.Contains(best.Repos, n.Repo):
		d.Reason = "has the repo and is " + idleWord(best)
	case len(fits) == 1:
		d.Reason = "the only machine that fits"
	default:
		d.Reason = idleWord(best) + " and fits"
	}
	return d
}

func idleWord(m Machine) string {
	if m.Running == 0 {
		return "idle"
	}
	return "least busy"
}

func better(n Needs, a, b Machine) bool {
	pa, pb := prefIndex(n.Prefer, a.Name), prefIndex(n.Prefer, b.Name)
	if pa != pb {
		return pa < pb
	}
	if n.Repo != "" {
		ra, rb := slices.Contains(a.Repos, n.Repo), slices.Contains(b.Repos, n.Repo)
		if ra != rb {
			return ra
		}
	}
	if (a.Running == 0) != (b.Running == 0) {
		return a.Running == 0
	}
	if a.Running != b.Running {
		return a.Running < b.Running
	}
	// Lowest cost: a code worker is cheaper than a computer worker for code work.
	if a.Role != b.Role {
		return a.Role == "code"
	}
	return a.Name < b.Name
}

func prefIndex(prefer []string, name string) int {
	if i := slices.Index(prefer, name); i >= 0 {
		return i
	}
	return len(prefer)
}

func roleFits(kind, role string) bool {
	switch kind {
	case "computer":
		return role == "computer"
	case "code":
		return role == "code" || role == "computer"
	case "capability":
		return role == "capability"
	}
	return false
}

func pickHarness(req Request, m Machine) string {
	if req.Harness != "" {
		if slices.Contains(m.Harnesses, req.Harness) && (len(req.Available) == 0 || slices.Contains(req.Available, req.Harness)) {
			return req.Harness
		}
		return ""
	}
	if len(req.Available) > 0 {
		for _, h := range req.Available {
			if slices.Contains(m.Harnesses, h) {
				return h
			}
		}
		return ""
	}
	if len(m.Harnesses) > 0 {
		return m.Harnesses[0]
	}
	return ""
}

func containsAll(have, want []string) bool {
	for _, w := range want {
		if !slices.ContainsFunc(have, func(h string) bool { return strings.EqualFold(h, w) }) {
			return false
		}
	}
	return true
}

// oneOf names the first of these harnesses, which a computer has but cannot run now, that the request could run on.
func oneOf(req Request, harnesses []string) string {
	for _, h := range harnesses {
		if req.Harness != "" && req.Harness != h {
			continue
		}
		if len(req.Available) == 0 || slices.Contains(req.Available, h) {
			return h
		}
	}
	return ""
}

// keyOf is what a harness that runs only on a provider key is missing, and the variable its daemon reads it from.
var keyOf = map[string][2]string{
	"gemini-cli":   {"a Gemini key", "GEMINI_API_KEY"},
	"computer-use": {"an Anthropic key", "ANTHROPIC_API_KEY"},
}

func paused(req Request, reasons map[string]int, noKey string) Decision {
	n := req.Needs
	what := "machine"
	if n.OS != "" {
		what = map[string]string{"macos": "Mac", "linux": "Linux machine", "windows": "Windows PC"}[strings.ToLower(n.OS)]
		if what == "" {
			what = n.OS + " machine"
		}
	}
	d := Decision{Paused: true}
	switch {
	case reasons["old"] > 0:
		d.Reason = "Every " + what + " that fits has an older version of the app"
		d.Fix = "It starts when one has updated itself"
	case reasons["spent"] > 0 && reasons["busy"] == 0:
		d.Reason = "The API key has reached its daily limit"
		d.Fix = "It goes on tomorrow, or when you raise the limit in the settings under Advanced"
	case reasons["offline"] > 0 && reasons["os"] == 0 && reasons["apps"] == 0:
		d.Reason = "No " + what + " is online"
		d.Fix = "Turn on a paired " + what + ", and the thread starts by itself"
	case reasons["busy"] > 0:
		d.Reason = "Every " + what + " that fits is busy"
		d.Fix = "It starts when one frees up"
	case reasons["nokey"] > 0 && reasons["harness"] == 0:
		k, ok := keyOf[noKey]
		if !ok {
			k = [2]string{"a key for " + noKey, "its provider's key"}
		}
		d.Reason = "No machine has " + k[0]
		d.Fix = "Set " + k[1] + " where a machine's daemon runs"
	case reasons["harness"] > 0 || reasons["nokey"] > 0:
		d.Reason = "No agent login has room right now"
		d.Fix = "It starts when a limit resets"
	case reasons["apps"] > 0 || (len(n.Apps) > 0 && reasons["role"] > 0):
		d.Reason = "No " + what + " has " + strings.Join(n.Apps, ", ")
		d.Fix = "Pair a " + what + " with " + strings.Join(n.Apps, ", ")
	case reasons["sandbox"] > 0 && n.Runtime == "host":
		d.Reason = "No machine allows scripts outside a sandbox"
		d.Fix = "Allow host scripts on a machine in Machines, or run it in a sandbox"
	case reasons["sandbox"] > 0:
		d.Reason = "No machine can run this script in a sandbox"
		d.Fix = "Pair a Linux machine with bubblewrap, or allow host scripts on a machine in Machines"
	case reasons["secrets"] > 0:
		d.Reason = "No machine holds the credentials it needs"
		d.Fix = "Add " + strings.Join(n.Secrets, ", ") + " in Connections"
	case n.Kind == "capability":
		d.Reason = "No capability node fits"
		d.Fix = "Pair a capability node"
	default:
		d.Reason = "No " + what + " fits"
		d.Fix = "Pair a " + what
	}
	return d
}

// scriptFits: a sandboxed script needs a sandbox, a host script needs your permission, and either works otherwise.
func scriptFits(runtime string, m Machine) bool {
	switch runtime {
	case "sandbox":
		return m.Sandbox
	case "host":
		return m.HostScripts
	}
	return m.Sandbox || m.HostScripts
}
