package runner

import (
	"context"
	"maps"
	"slices"
	"strings"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/pushgate"
)

// lease asks what the run's connections give it now. A checkpoint leaves out the files that hold one of the values.
func (r *run) lease(ctx context.Context) (*pb.Lease, doors.Given, error) {
	res, err := r.d.call(ctx, &pb.Request{Params: &pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{Run: r.id}}})
	if err != nil {
		return nil, doors.Given{}, err
	}
	l := res.GetLease()
	given := doors.Given{Values: leased(l.GetEnv(), r.a.Run.Harness)}
	if ms := l.GetExpiresMs(); ms > 0 {
		given.Until = time.UnixMilli(ms)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, v := range given.Values {
		if !slices.ContainsFunc(r.known, func(k []byte) bool { return string(k) == v }) {
			r.known = append(r.known, []byte(v))
		}
	}
	return l, given, nil
}

// open opens what the run's program reaches outside its folder.
func (r *run) open(ctx context.Context, given doors.Given, file bool) error {
	// A run outlives the connection it was assigned on: a hook or tool call made later goes out on the next one.
	d, err := doors.Open(context.WithoutCancel(ctx), doors.Config{
		ID: r.id, Harness: r.a.Run.Harness, Cwd: r.cwd, Self: r.d.cfg.Self, Jail: r.jail(), Behind: r,
		Push: &pushgate.Forwarder{Broker: r.d.httpClient}, Given: given, File: file,
	})
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.doors, r.env = d, d.Env()
	return nil
}

// jail is how the run's program is kept in. Where bubblewrap works, an agent's gets its own network namespace whose only
// way out is the run's proxy, so a tool that ignores HTTPS_PROXY cannot connect directly. The built-in computer-use
// agent runs inside the daemon.
func (r *run) jail() doors.Jail {
	h := r.a.Run.Harness
	switch {
	case r.a.Sandbox:
		show := slices.Collect(maps.Values(r.d.cfg.Repos))
		if r.src != "" {
			// A worktree's .git points into the checkout it came from, which may be this computer's own clone.
			show = append(show, r.src)
		}
		return doors.Jail{Kind: doors.Files, Hide: []string{r.d.cfg.Dir}, Show: show}
	case h == "computer-use" || h == "script" || doors.SandboxBin() == "":
		return doors.Jail{}
	}
	return doors.Jail{Kind: doors.Net}
}

// connectionBrief names where the run's connections are used, so the agent knows which hosts each is for. Their
// values are in the run's file, as they are: nothing swaps them in on the way (D20).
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

// fileBrief names the run's file. named are the connections the thread names: one a person has not allowed yet is added
// once they do.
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

// askConnectors asks for each connection the thread names, in the background: one a person already allowed this
// thread, or its schedule names, is allowed at once; another waits for the Inbox. Each one allowed is leased again
// into the run's file.
func (r *run) askConnectors(ctx context.Context, names []string) {
	for _, name := range names {
		go func() {
			ap := &pb.Approval{Action: "secret", Detail: name, Why: "Hand the connection " + name + " to this thread until it resolves"}
			if ok, _ := r.Allow(ctx, ap); !ok {
				return
			}
			if _, err := r.relet(ctx); err != nil {
				r.d.log.Warn("lease again", "run", r.id, "err", err)
				r.input("You were allowed the connection "+name+", but its values could not be fetched ("+err.Error()+
					"). Its variables are not in $CONNECTORS_FILE: say so in your report rather than work around it.", "system", false)
			}
		}()
	}
}

// relet leases the run's connections again and writes its file whole. It says when they lapse; an error when the broker
// gave no lease or the file could not be written.
func (r *run) relet(ctx context.Context) (time.Time, error) {
	select {
	case <-r.ended:
		return time.Time{}, nil
	default:
	}
	_, given, err := r.lease(ctx)
	if err != nil {
		return time.Time{}, err
	}
	return given.Until, r.doors.Let(given)
}

// renewAfter is the shortest time between two leases.
var renewAfter = time.Minute

// renew leases the run's connections again when half of a lease is over, so that an agent that works for hours keeps
// them. Without the broker's word they lapse.
func (r *run) renew(ctx context.Context, until time.Time) {
	for !until.IsZero() {
		select {
		case <-r.ended:
			return
		case <-time.After(max(time.Until(until)/2, renewAfter)):
		}
		next, err := r.relet(ctx)
		if err != nil {
			r.d.log.Warn("renew the lease", "run", r.id, "err", err)
			continue
		}
		until = next
	}
}
