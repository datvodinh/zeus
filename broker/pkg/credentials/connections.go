package credentials

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"example.com/app/shared/common/modelkeys"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// A connection is an outside system your agents may use: a description that says what it is and what for, and its
// values, each reaching a run as its own variable. Nothing here connects to that system:
// the agent reads the description and works out how.

const (
	maxValues      = 32
	maxDescription = 1000
)

var keyPattern = regexp.MustCompile(`^[A-Z_][A-Z0-9_]{0,63}$`)

// checkedConnection checks what a connection set asks for. existing is the keys it has now; nil when it is new.
func checkedConnection(c *pb.CredentialSet, existing []string) (desc string, err error) {
	desc = strings.TrimSpace(c.Description)
	if desc == "" {
		return "", bad("Say what the connection is for: the outside system it connects to and what agents do with it")
	}
	if utf8.RuneCountInString(desc) > maxDescription {
		return "", bad(fmt.Sprintf("A description is at most %d characters", maxDescription))
	}
	if len(c.Values) == 0 {
		if existing == nil {
			return "", bad("A connection needs at least one value")
		}
		return desc, nil
	}
	if len(c.Values) > maxValues {
		return "", bad(fmt.Sprintf("A connection has at most %d values", maxValues))
	}
	seen := map[string]bool{}
	for _, v := range c.Values {
		k := strings.TrimSpace(v.Key)
		switch {
		case !keyPattern.MatchString(k):
			return "", bad(fmt.Sprintf("%q is not a variable name: use capitals, digits and _, like STRIPE_API_KEY", v.Key))
		case seen[k]:
			return "", bad(k + " is in the connection twice")
		case modelkeys.Is(k):
			return "", bad(k + " is a model key: it is set on the worker, not stored here")
		case strings.TrimSpace(v.Value) == "" && !slices.Contains(existing, k):
			return "", bad(k + " needs a value")
		}
		seen[k] = true
	}
	return desc, nil
}

// keysOf is the keys a connection has now; nil when there is no such connection.
func (s *Service) keysOf(ctx context.Context, name string) []string {
	if _, err := s.q.GetCredentialScope(ctx, store.GetCredentialScopeParams{Kind: "connection", Name: name}); err != nil {
		return nil
	}
	keys := []string{}
	rows, _ := s.q.ListCredentialKeys(ctx)
	for _, r := range rows {
		if r.Kind == "connection" && r.Name == name {
			keys = append(keys, r.Key)
		}
	}
	return keys
}

// setConnection stores a connection: its row (with no value of its own), its description and its values.
func (s *Service) setConnection(ctx context.Context, c *pb.CredentialSet, name string) error {
	existing := s.keysOf(ctx, name)
	desc, err := checkedConnection(c, existing)
	if err != nil {
		return err
	}
	hosts, err := checkedHosts(c)
	if err != nil {
		return err
	}
	if existing == nil {
		if err := s.q.PutCredential(ctx, store.PutCredentialParams{Kind: "connection", Name: name}); err != nil {
			return err
		}
	}
	if err := s.q.SetCredentialDescription(ctx, store.SetCredentialDescriptionParams{Kind: "connection", Name: name, Description: desc}); err != nil {
		return err
	}
	if err := s.q.SetCredentialHosts(ctx, store.SetCredentialHostsParams{Kind: "connection", Name: name, Hosts: hosts, Plain: c.Plain}); err != nil {
		return err
	}
	if len(c.Values) == 0 {
		return nil
	}
	// The connector is one secret in OpenBao, written whole: kept values carried over, the ones left out gone.
	stored := map[string]string{}
	if existing != nil {
		if stored, err = s.lease.Values(ctx, "connection", name); err != nil {
			return err
		}
	}
	values := map[string]string{}
	keep := make([]string, 0, len(c.Values))
	for _, v := range c.Values {
		k, value := strings.TrimSpace(v.Key), strings.TrimSpace(v.Value)
		keep = append(keep, k)
		if value == "" {
			value = stored[k]
		}
		values[k] = value
	}
	if err := s.lease.SetValues(ctx, "connection", name, values); err != nil {
		return err
	}
	for _, v := range c.Values {
		k, value := strings.TrimSpace(v.Key), strings.TrimSpace(v.Value)
		if value == "" {
			continue
		}
		if err := s.q.PutCredentialKey(ctx, store.PutCredentialKeyParams{Kind: "connection", Name: name, Key: k, Hint: hintOf(value)}); err != nil {
			return err
		}
	}
	return s.q.KeepCredentialValues(ctx, store.KeepCredentialValuesParams{Kind: "connection", Name: name, Keep: keep})
}

// hintOf is the last characters of a long value, for recognizing it; nothing of a short one.
func hintOf(value string) string {
	if len(value) >= 12 {
		return value[len(value)-4:]
	}
	return ""
}

// Connections are the connections as an agent may read them: name, description, the variables their values reach a run as and the scope. Never a value.
func (s *Service) Connections(ctx context.Context) []*pb.CredentialInfo {
	all, err := s.List(ctx)
	if err != nil {
		return nil
	}
	var out []*pb.CredentialInfo
	for _, c := range all.Credentials {
		if c.Kind == "connection" {
			out = append(out, &pb.CredentialInfo{Kind: c.Kind, Name: c.Name, Description: c.Description, Keys: c.Keys, Machines: c.Machines, Hosts: c.Hosts, Plain: c.Plain})
		}
	}
	return out
}

// leaseConnection adds a connection's values to a run's lease: a plain one's to its env, as they are; one bound to
// hosts as a connector, whose values the run's egress proxy alone holds. A value under a model key variable never
// reaches an agent (none can be stored; this holds should one be there all the same).
func (s *Service) leaseConnection(ctx context.Context, c store.ListRunCredentialsRow, r store.Run, l *pb.Lease) bool {
	vs, err := s.lease.Values(ctx, c.Kind, c.Name)
	if err != nil || len(vs) == 0 {
		return false
	}
	bound := &pb.LeasedConnector{Name: c.Name, Hosts: c.Hosts, Values: map[string]string{}}
	for k, v := range vs {
		if r.Harness != "script" && modelkeys.Is(k) {
			continue
		}
		if c.Plain {
			l.Env[k] = v
		} else {
			bound.Values[k] = v
		}
	}
	if len(bound.Values) > 0 {
		l.Connectors = append(l.Connectors, bound)
	}
	return true
}
