package credentials

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	pb "example.com/app/services/gen/protocolv1"
)

// A connection's hosts are where its values may go. A run never holds a value of a connection bound to hosts: it
// holds a stand-in, and its egress proxy puts the value in only in a request to one of these hosts. A plain
// connection's values reach the run as they are (a database password, a key that signs requests on the client).

const maxHosts = 16

// hostPattern is a host name, or *. and a domain for every name under it. No scheme, port or path.
var hostPattern = regexp.MustCompile(`^(\*\.)?([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*$`)

// checkedHosts is a connection's hosts, trimmed, lower case and each once, or why they are refused.
func checkedHosts(c *pb.CredentialSet) ([]string, error) {
	out := []string{}
	for _, h := range c.Hosts {
		h = strings.ToLower(strings.TrimSpace(h))
		if h == "" || slices.Contains(out, h) {
			continue
		}
		if len(h) > 253 || !hostPattern.MatchString(h) {
			return nil, bad(fmt.Sprintf("%q is not a host name: write it like api.stripe.com or *.supabase.co, without https:// or a path", h))
		}
		out = append(out, h)
	}
	if len(out) > maxHosts {
		return nil, bad(fmt.Sprintf("A connection has at most %d hosts", maxHosts))
	}
	if len(out) == 0 && !c.Plain {
		return nil, bad("Say where the connection is used: the hosts its values are sent to, like api.stripe.com. Or let agents see its values")
	}
	return out, nil
}
