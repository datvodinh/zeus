package credentials

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"example.com/app/broker/pkg/auth"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

func wantBad(t *testing.T, err error, part string) {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != "bad_request" || !strings.Contains(we.Message, part) {
		t.Fatalf("error = %v, want bad_request with %q", err, part)
	}
}

func values(kv ...string) []*pb.CredentialValue {
	var out []*pb.CredentialValue
	for i := 0; i < len(kv); i += 2 {
		out = append(out, &pb.CredentialValue{Key: kv[i], Value: kv[i+1]})
	}
	return out
}

func TestCheckedConnectionRefusals(t *testing.T) {
	t.Parallel()
	many := []*pb.CredentialValue{}
	for i := range maxValues + 1 {
		many = append(many, &pb.CredentialValue{Key: fmt.Sprintf("KEY_%d", i), Value: "v"})
	}
	for name, c := range map[string]struct {
		set      *pb.CredentialSet
		existing []string
		want     string
	}{
		"no description":             {&pb.CredentialSet{Description: "  ", Values: values("A", "1")}, nil, "Say what the connection is for"},
		"an oversized description":   {&pb.CredentialSet{Description: strings.Repeat("é", maxDescription+1), Values: values("A", "1")}, nil, "at most 1000 characters"},
		"a new one with no value":    {&pb.CredentialSet{Description: "Stripe"}, nil, "needs at least one value"},
		"too many values":            {&pb.CredentialSet{Description: "Stripe", Values: many}, nil, "at most 32 values"},
		"a lower-case key":           {&pb.CredentialSet{Description: "Stripe", Values: values("stripe_key", "1")}, nil, "is not a variable name"},
		"a key that starts a digit":  {&pb.CredentialSet{Description: "Stripe", Values: values("1KEY", "1")}, nil, "is not a variable name"},
		"a key with a dash":          {&pb.CredentialSet{Description: "Stripe", Values: values("API-KEY", "1")}, nil, "is not a variable name"},
		"an empty key":               {&pb.CredentialSet{Description: "Stripe", Values: values("", "1")}, nil, "is not a variable name"},
		"an oversized key":           {&pb.CredentialSet{Description: "Stripe", Values: values(strings.Repeat("K", 65), "1")}, nil, "is not a variable name"},
		"a key twice":                {&pb.CredentialSet{Description: "Stripe", Values: values("A", "1", " A ", "2")}, nil, "A is in the connection twice"},
		"a model key":                {&pb.CredentialSet{Description: "Models", Values: values("ANTHROPIC_API_KEY", "sk")}, nil, "is a model key"},
		"a new key with no value":    {&pb.CredentialSet{Description: "Stripe", Values: values("A", "  ")}, nil, "A needs a value"},
		"a key it has not, no value": {&pb.CredentialSet{Description: "Stripe", Values: values("A", "", "B", "")}, []string{"A"}, "B needs a value"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := checkedConnection(c.set, c.existing)
			wantBad(t, err, c.want)
		})
	}
}

func TestCheckedConnectionAccepts(t *testing.T) {
	t.Parallel()
	full := []*pb.CredentialValue{}
	for i := range maxValues {
		full = append(full, &pb.CredentialValue{Key: fmt.Sprintf("KEY_%d", i), Value: "v"})
	}
	for name, c := range map[string]struct {
		set      *pb.CredentialSet
		existing []string
	}{
		"a new one with values":                {&pb.CredentialSet{Description: " Stripe, for refunds ", Values: values("STRIPE_API_KEY", "sk", "_PRIVATE", "x")}, nil},
		"as many values as allowed":            {&pb.CredentialSet{Description: "Stripe, for refunds", Values: full}, nil},
		"a description of the longest length":  {&pb.CredentialSet{Description: strings.Repeat("é", maxDescription), Values: values("A", "1")}, nil},
		"an existing one, only described anew": {&pb.CredentialSet{Description: "Stripe, for refunds"}, []string{}},
		"an existing key kept with no value":   {&pb.CredentialSet{Description: "Stripe, for refunds", Values: values("A", "")}, []string{"A"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			desc, err := checkedConnection(c.set, c.existing)
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			if desc != strings.TrimSpace(c.set.Description) {
				t.Fatalf("description = %q, want it trimmed", desc)
			}
		})
	}
}

func TestCheckedHostsTrimsLowersAndKeepsEachOnce(t *testing.T) {
	t.Parallel()
	got, err := checkedHosts(&pb.CredentialSet{Hosts: []string{" API.Stripe.com ", "api.stripe.com", "", "*.supabase.co", "localhost", "a-b.example.io"}})
	if err != nil {
		t.Fatalf("checkedHosts: %v", err)
	}
	if want := "api.stripe.com *.supabase.co localhost a-b.example.io"; strings.Join(got, " ") != want {
		t.Fatalf("hosts = %v, want %s", got, want)
	}
	if got, err := checkedHosts(&pb.CredentialSet{Plain: true}); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("a plain connection with no host = %v, %v; want an empty list", got, err)
	}
}

func TestCheckedHostsRefusals(t *testing.T) {
	t.Parallel()
	many := []string{}
	for i := range maxHosts + 1 {
		many = append(many, fmt.Sprintf("h%d.example.com", i))
	}
	for name, c := range map[string]struct {
		set  *pb.CredentialSet
		want string
	}{
		"a URL":                    {&pb.CredentialSet{Hosts: []string{"https://api.stripe.com"}}, "is not a host name"},
		"a path":                   {&pb.CredentialSet{Hosts: []string{"api.stripe.com/v1"}}, "is not a host name"},
		"a port":                   {&pb.CredentialSet{Hosts: []string{"api.stripe.com:443"}}, "is not a host name"},
		"a star in the middle":     {&pb.CredentialSet{Hosts: []string{"api.*.com"}}, "is not a host name"},
		"only a star":              {&pb.CredentialSet{Hosts: []string{"*"}}, "is not a host name"},
		"a label that ends a dash": {&pb.CredentialSet{Hosts: []string{"api-.stripe.com"}}, "is not a host name"},
		"an underscore":            {&pb.CredentialSet{Hosts: []string{"my_host.com"}}, "is not a host name"},
		"a trailing dot":           {&pb.CredentialSet{Hosts: []string{"api.stripe.com."}}, "is not a host name"},
		"an oversized name":        {&pb.CredentialSet{Hosts: []string{strings.Repeat("a.", 127) + "com"}}, "is not a host name"},
		"an oversized label":       {&pb.CredentialSet{Hosts: []string{strings.Repeat("a", 64) + ".com"}}, "is not a host name"},
		"too many":                 {&pb.CredentialSet{Hosts: many}, "at most 16 hosts"},
		"none and not plain":       {&pb.CredentialSet{Hosts: []string{" "}}, "Say where the connection is used"},
		"a bad one though plain":   {&pb.CredentialSet{Plain: true, Hosts: []string{"http://x"}}, "is not a host name"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := checkedHosts(c.set)
			wantBad(t, err, c.want)
		})
	}
}

func TestHintOfShowsTheEndOfALongValueOnly(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]string{"": "", "short": "", "elevenchars": "", "twelve_chars": "hars", "sk_live_0123456789abcd": "abcd"} {
		if got := hintOf(value); got != want {
			t.Errorf("hintOf(%q) = %q, want %q", value, got, want)
		}
	}
}

func TestEnvNameSpellsANameAsAVariable(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"stripe/api-key": "STRIPE_API_KEY", "DEPLOY_TOKEN": "DEPLOY_TOKEN", "db.password 2": "DB_PASSWORD_2", "": "", "clé": "CL_",
	} {
		if got := envName(name); got != want {
			t.Errorf("envName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestSetRefusesBeforeItStoresAnything(t *testing.T) {
	t.Parallel()
	s := New(nil, nil, nil)
	for name, c := range map[string]struct {
		set  *pb.CredentialSet
		want string
	}{
		"a model provider's key":    {&pb.CredentialSet{Kind: "api_key", Name: "anthropic", Value: "sk"}, "set on the worker"},
		"a Claude subscription":     {&pb.CredentialSet{Kind: "claude_token", Name: "claude", Value: "tok"}, "set on the worker"},
		"an unknown kind":           {&pb.CredentialSet{Kind: "password", Name: "x", Value: "v"}, "unknown credential kind"},
		"no kind":                   {&pb.CredentialSet{Name: "x", Value: "v"}, "unknown credential kind"},
		"no name":                   {&pb.CredentialSet{Kind: "secret", Name: "  ", Value: "v"}, "a credential needs a name"},
		"an unknown environment":    {&pb.CredentialSet{Kind: "secret", Name: "x", Value: "v", Env: "production"}, "environment is dev, staging or prod"},
		"a connection with no name": {&pb.CredentialSet{Kind: "connection", Description: "d"}, "a credential needs a name"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			wantBad(t, s.Set(t.Context(), auth.Identity{UserID: "u1"}, c.set), c.want)
		})
	}
}

func TestBoolWord(t *testing.T) {
	t.Parallel()
	if boolWord(true) != "yes" || boolWord(false) != "no" {
		t.Fatal("boolWord is not yes and no")
	}
}
