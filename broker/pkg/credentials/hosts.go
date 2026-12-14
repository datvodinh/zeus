package credentials

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	pb "example.com/app/shared/gen/protocolv1"
)

// A connection's hosts are where its values are used, and they are optional. The run's brief names them and its
// egress allowlist admits them (D20); the values reach the run as they are either way.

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
	return out, nil
}
