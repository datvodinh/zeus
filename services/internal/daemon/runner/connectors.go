package runner

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/modelkeys"
	"example.com/app/services/internal/daemon/egress"
)

// A connection bound to hosts never reaches the run: each of its variables holds a stand-in made here for this run,
// and the run's egress proxy alone holds the values. It puts a value in only in a request to one of the
// connection's hosts, and puts the stand-in back where an answer holds the value (ADR 0009: a secret never enters
// an agent's context).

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
