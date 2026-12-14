package runner

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"example.com/app/shared/common/modelkeys"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/egress"
	"example.com/app/worker/daemon/runenv"
)

// A connection bound to hosts never reaches the run: its variables hold stand-ins made for this run, and only the
// egress proxy holds the values, putting one in only in a request to the connection's hosts and back to the
// stand-in in an answer, so a secret never enters the agent's context.

// standIns puts a stand-in in env for each value of the lease's connectors and returns them for the proxy. A value
// under a model key variable never reaches an agent, as in leased.
func (r *run) standIns(l *pb.Lease, env map[string]string) []egress.Connector {
	var out []egress.Connector
	for _, c := range l.GetConnectors() {
		ec := egress.Connector{Hosts: c.Hosts, Values: map[string]string{}}
		for k, v := range c.Values {
			if v == "" || (r.a.Run.Harness != "script" && modelkeys.Is(k)) {
				continue
			}
			s := egress.StandIn(v)
			env[k] = s
			ec.Values[s] = v
			// Checkpoints still leave out a file that holds a value, should one get there.
			r.known = append(r.known, []byte(v))
		}
		if len(ec.Values) > 0 {
			out = append(out, ec)
		}
	}
	return out
}

// trustDir holds the files that make the run trust its proxy's CA.
func (r *run) trustDir() string { return filepath.Join(os.TempDir(), "ae-"+r.id+"-ca") }

// swap has the run's proxy swap the connectors' values in, and points the run's clients at its CA.
func (r *run) swap(env map[string]string, conns []egress.Connector) error {
	roots, err := egress.Roots(r.d.cfg.EgressRoots)
	if err != nil {
		return err
	}
	trust, err := r.egress.Swap(conns, roots, r.trustDir())
	if err != nil {
		return err
	}
	r.trusted = true
	maps.Copy(env, trust)
	return nil
}

// standInBrief tells the agent what its connections' variables hold, so a stand-in is not taken for a broken key.
func standInBrief(conns []egress.Connector) string {
	var hosts []string
	for _, c := range conns {
		for _, h := range c.Hosts {
			if !slices.Contains(hosts, h) {
				hosts = append(hosts, h)
			}
		}
	}
	return "Connection variables hold stand-ins, not the secrets: use them as they are in requests over HTTPS to " +
		strings.Join(hosts, ", ") + ", and your network proxy puts the real value in on the way. They work nowhere else; " +
		"a stand-in that looks unlike a real key is not a broken key."
}

// takeKeys takes every private key out of env and the lease's connectors, by the variable it came under: the run
// gets them through its own SSH agent, never as a value. Nil when there is none.
func takeKeys(env map[string]string, l *pb.Lease) map[string]any {
	var keys map[string]any
	take := func(vals map[string]string) {
		for k, v := range vals {
			if key, ok := runenv.PrivateKey(v); ok {
				if keys == nil {
					keys = map[string]any{}
				}
				keys[k] = key
				delete(vals, k)
			}
		}
	}
	take(env)
	for _, c := range l.GetConnectors() {
		take(c.Values)
	}
	return keys
}

// sshSock is where the run's SSH agent listens, beside its tool socket.
func (r *run) sshSock() string { return filepath.Join(os.TempDir(), "ak-"+r.id+".sock") }

// startAgent serves the run's keys and points SSH_AUTH_SOCK at them.
func (r *run) startAgent(env map[string]string, keys map[string]any) (string, error) {
	a, err := runenv.StartAgent(r.sshSock(), keys)
	if err != nil {
		return "", err
	}
	r.agent = a
	env["SSH_AUTH_SOCK"] = r.sshSock()
	names := slices.Sorted(maps.Keys(keys))
	return "SSH keys (" + strings.Join(names, ", ") + ") are in your SSH agent (SSH_AUTH_SOCK), not in variables: ssh and git use them as they are.", nil
}
