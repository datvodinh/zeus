package workplace

import (
	"context"
	"maps"
	"slices"
	"strings"
	"time"

	"example.com/app/shared/common/modelkeys"
	"example.com/app/shared/common/text"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/pushgate"
)

// Lease asks what the agent's connections give it now. A checkpoint leaves out the files that hold one of the values.
func (p *Place) Lease(ctx context.Context) error {
	if p.coordinates() {
		return nil // nothing is given to it
	}
	res, err := p.d.call(ctx, &pb.Request{Params: &pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{Run: p.id}}})
	if err != nil {
		return err
	}
	l := res.GetLease()
	given := doors.Given{Values: leased(l.GetEnv(), p.a.Run.Harness)}
	if ms := l.GetExpiresMs(); ms > 0 {
		given.Until = time.UnixMilli(ms)
	}
	p.knows(slices.Collect(maps.Values(given.Values))...)
	names, _ := given.Names()
	shown := make(map[string]string, len(names))
	for _, name := range names {
		shown[name] = given.Values[name]
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lease, p.given, p.hide = l, given, p.hide.And(shown)
	return nil
}

// knows is for values that no checkpoint may hold.
func (p *Place) knows(values ...string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, v := range values {
		if !slices.ContainsFunc(p.known, func(k []byte) bool { return string(k) == v }) {
			p.known = append(p.known, []byte(v))
		}
	}
}

// tell adds to the thread what was done here, without the values that the agent's connections gave it.
func (p *Place) tell(ev *pb.StreamEvent) {
	text.InMessage(ev.ProtoReflect(), p.hidden)
	p.stream.Tell(ev)
}

// hidden is s without those values.
func (p *Place) hidden(s string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.hide.String(s)
}

// Hidden is what one of our tools said without those values, also where JSON writes one in its own way.
func (p *Place) Hidden(s string) string { return p.hidden(doors.Texts(s, p.hidden)) }

// Given is what the last lease gave.
func (p *Place) Given() doors.Given {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.given
}

// File says that the values are in a file. A script is the command itself, so it keeps them in its environment.
func (p *Place) File() bool {
	values, _ := p.Given().Names()
	return !p.script() && (len(values) > 0 || len(p.named()) > 0)
}

// named are the connections the thread names.
func (p *Place) named() []string { return p.a.Thread.GetNeeds().GetSecrets() }

// leased is what an agent takes from a lease: never a variable that would sign it in. The broker stores no
// model key and sends none; should a secret of that name come all the same, the agent runs on this computer's own
// sign-in or key and not on it. A script has no agent to sign in and takes what its schedule named.
func leased(env map[string]string, harness string) map[string]string {
	out := map[string]string{}
	for k, v := range env {
		if harness == "script" || !modelkeys.Is(k) {
			out[k] = v
		}
	}
	return out
}

// Doors is what the agent's program reaches outside its folder. They are named by id.
func (p *Place) Doors(id string) doors.Config {
	if p.coordinates() {
		return p.itsTools(id)
	}
	return doors.Config{
		ID: id, Harness: p.a.Run.Harness, Cwd: p.cwd, Self: p.d.cfg.Self, Jail: p.jail(), Behind: p,
		Push: &pushgate.Forwarder{Broker: p.d.httpClient}, Given: p.Given(), File: p.File(),
	}
}

// jail is how the agent's program is kept in. Where bubblewrap works, an agent's gets its own network namespace whose
// only way out is its proxy, so a tool that ignores HTTPS_PROXY cannot connect directly. The computer-use agent is our
// own code and runs no commands, and a script that is let out of the sandbox is out of it.
func (p *Place) jail() doors.Jail {
	h := p.a.Run.Harness
	switch {
	case p.a.Sandbox:
		show := slices.Collect(maps.Values(p.d.repos()))
		if p.src != "" {
			// A worktree's .git points into the checkout it came from, which may be this computer's own clone.
			show = append(show, p.src)
		}
		return doors.Jail{Kind: doors.Files, Hide: []string{p.d.cfg.Dir}, Show: show}
	case h == "computer-use" || h == "script" || doors.SandboxBin() == "":
		return doors.Jail{}
	}
	return doors.Jail{Kind: doors.Net}
}

// connectionBrief names where the agent's connections are used, so it knows which hosts each is for. Their values are
// in its file, as they are: nothing swaps them in on the way (D20).
func connectionBrief(l *pb.Lease) string {
	var lines []string
	for _, c := range l.GetConnectors() {
		if len(c.Hosts) > 0 {
			lines = append(lines, "- "+c.Name+": "+strings.Join(c.Hosts, ", "))
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "Where your connections are used (you may reach these hosts without asking):\n" + strings.Join(lines, "\n")
}

func keyBrief(keys []string) string {
	return "SSH keys (" + strings.Join(keys, ", ") + ") are in your SSH agent (SSH_AUTH_SOCK), not in variables: ssh and git use them as they are."
}

// fileBrief names the agent's file, with every connection the thread names and those that are in it now.
func fileBrief(file string, named, values []string) string {
	now := "none yet"
	if len(values) > 0 {
		now = strings.Join(values, ", ")
	}
	return "The values of the connections this thread names (" + strings.Join(named, ", ") + ") are in the file " + file +
		" ($CONNECTORS_FILE), not in your environment. Its variables now: " + now + ". A connection the person has not " +
		"allowed this thread yet is added once they allow it in the Inbox. For a command that needs one, source the file " +
		"first in the same command: set -a; . \"$CONNECTORS_FILE\"; set +a. Never print the file or a value: command " +
		"output shows each value as [redacted NAME]."
}

// Keep asks, until over is closed, for each connection the thread names, and leases all again when half of a lease is
// over: an agent works for hours, and without the broker's word its values lapse. let hands on what is given from now
// on, and say tells the agent.
func (p *Place) Keep(ctx context.Context, over <-chan struct{}, let func(doors.Given) error, say func(text string)) {
	for _, name := range p.named() {
		go p.ask(ctx, name, over, let, say)
	}
	p.renew(ctx, over, let)
}

func (p *Place) ask(ctx context.Context, name string, over <-chan struct{}, let func(doors.Given) error, say func(text string)) {
	ap := &pb.Approval{Action: "secret", Detail: name, Why: "Hand the connection " + name + " to this thread until it resolves"}
	if ok, _ := p.AllowAs(ctx, "keep:"+p.id+":"+name, ap); !ok {
		return
	}
	if err := p.relet(ctx, over, let); err != nil {
		p.d.log.Warn("lease again", "run", p.id, "err", err)
		say("You were allowed the connection " + name + ", but its values could not be fetched (" + err.Error() +
			"). Its variables are not in $CONNECTORS_FILE: say so in your report rather than work around it.")
	}
}

// relet leases the agent's connections again. An error is that the broker gave no lease or the file could not be
// written.
func (p *Place) relet(ctx context.Context, over <-chan struct{}, let func(doors.Given) error) error {
	select {
	case <-over:
		return nil
	default:
	}
	if err := p.Lease(ctx); err != nil {
		return err
	}
	return let(p.Given())
}

// renewAfter is the shortest time between two leases.
var renewAfter = time.Minute

func (p *Place) renew(ctx context.Context, over <-chan struct{}, let func(doors.Given) error) {
	for until := p.Given().Until; !until.IsZero(); until = p.Given().Until {
		select {
		case <-over:
			return
		case <-time.After(max(time.Until(until)/2, renewAfter)):
		}
		if err := p.relet(ctx, over, let); err != nil {
			p.d.log.Warn("renew the lease", "run", p.id, "err", err)
		}
	}
}
