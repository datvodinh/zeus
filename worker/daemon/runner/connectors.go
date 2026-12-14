package runner

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/runenv"
)

// connectionBrief names where the run's connections are used, so the agent knows which hosts each is for. Their
// values are in the run's file (putFile), as they are: nothing swaps them in on the way (D20).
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

// takeKeys takes every private key out of env, by the variable it came under: the run gets them through its own SSH
// agent, never as a value. Nil when there is none.
func takeKeys(env map[string]string) map[string]any {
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
