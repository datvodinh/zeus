// Package credentials is what you gave the broker to hand to runs: secrets for outside systems (a deploy token, an
// SSH key, a site's login), each with a scope, and the leases that record who got one. Never a model key or sign-in:
// those are set on the worker and stay there.
package credentials

import (
	"context"
	"slices"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/lease"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/modelkeys"
	"example.com/app/services/internal/common/text"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/db/pgval"
)

// Host is what credentials needs from the rest of the broker.
type Host interface {
	Audit(ctx context.Context, actor, action string, detail any)
	// ReplacePaused places paused threads again.
	ReplacePaused(ctx context.Context)
	// CancelRevoked stops a live run whose credential was revoked; its thread goes on in a new run that leases again.
	CancelRevoked(ctx context.Context, r store.Run)
	// Run reads a run from whichever records hold it: the broker's own, or those of its project's computer.
	Run(ctx context.Context, id string) (store.Run, error)
}

type Service struct {
	q     *store.Queries
	lease *lease.Leaser
	host  Host
}

func New(q *store.Queries, leaser *lease.Leaser, host Host) *Service {
	return &Service{q: q, lease: leaser, host: host}
}

func bad(msg string) error { return wire.Errf("bad_request", "%s", msg) }

var Kinds = []string{"connection", "env_var", "ssh_key", "login", "github_token", "secret"}

// modelKinds are the kinds the broker stored once: a model provider's key and the Claude subscription token.
var modelKinds = []string{"api_key", "claude_token"}

func (s *Service) Set(ctx context.Context, who auth.Identity, c *pb.CredentialSet) error {
	if slices.Contains(modelKinds, c.Kind) {
		return bad("A model key or sign-in is set on the worker, not stored here")
	}
	if !slices.Contains(Kinds, c.Kind) {
		return bad("unknown credential kind")
	}
	name := strings.TrimSpace(c.Name)
	value := strings.TrimSpace(c.Value)
	switch {
	case c.Kind == "github_token":
		name, c.Provider, c.Env = "github", "github", ""
	case name == "":
		return bad("a credential needs a name")
	}
	if c.Env == "" && c.Kind != "github_token" {
		c.Env = "dev"
	}
	if c.Env != "" && !slices.Contains([]string{"dev", "staging", "prod"}, c.Env) {
		return bad("environment is dev, staging or prod")
	}
	_, existsErr := s.q.GetCredentialScope(ctx, store.GetCredentialScopeParams{Kind: c.Kind, Name: name, Env: c.Env})
	if c.Kind == "connection" {
		if err := s.setConnection(ctx, c, name); err != nil {
			return err
		}
	} else if value == "" && existsErr != nil {
		return bad("empty value")
	}
	hint := ""
	if value != "" && c.Kind != "connection" {
		var exp time.Time
		if c.ExpiresMs > 0 {
			exp = time.UnixMilli(c.ExpiresMs)
		}
		if err := s.lease.Put(ctx, c.Kind, name, c.Env, c.Provider, value, exp); err != nil {
			return err
		}
		if len(value) >= 12 {
			hint = value[len(value)-4:]
		}
	}
	lease := c.LeaseS
	if lease <= 0 {
		lease = 3600
	}
	if err := s.q.SetCredentialScope(ctx, store.SetCredentialScopeParams{
		Kind: c.Kind, Name: name, Env: c.Env, Machines: text.NonNil(c.Machines), Agents: text.NonNil(c.Agents), LeaseS: lease, AskEachTime: c.AskEachTime, Hint: hint,
	}); err != nil {
		return err
	}
	s.host.Audit(ctx, who.UserID, "credential.set", map[string]string{"kind": c.Kind, "name": name, "env": c.Env})
	// A new secret: paused threads waiting for one may fit now.
	go s.host.ReplacePaused(context.WithoutCancel(ctx))
	return nil
}

func (s *Service) List(ctx context.Context) (*pb.Credentials, error) {
	rows, err := s.q.ListCredentialInfo(ctx)
	if err != nil {
		return nil, err
	}
	leases, _ := s.q.ListLiveLeases(ctx)
	keys, _ := s.q.ListCredentialKeys(ctx)
	out := &pb.Credentials{}
	for _, r := range rows {
		ci := &pb.CredentialInfo{
			Kind: r.Kind, Name: r.Name, Env: r.Env, Provider: r.Provider, ExpiresMs: pgval.Ms(r.ExpiresAt), UpdatedMs: pgval.Ms(r.UpdatedAt),
			Machines: r.Machines, Agents: r.Agents, LeaseS: r.LeaseS, AskEachTime: r.AskEachTime, Hint: r.Hint, Description: r.Description,
			Hosts: r.Hosts, Plain: r.Plain,
		}
		for _, k := range keys {
			if k.Kind == r.Kind && k.Name == r.Name && k.Env == r.Env {
				ci.Keys = append(ci.Keys, &pb.CredentialKey{Key: k.Key, Hint: k.Hint})
			}
		}
		for _, l := range leases {
			if l.Kind == r.Kind && l.Name == r.Name && l.Env == r.Env {
				ci.Leases = append(ci.Leases, &pb.LeaseInfo{Run: l.RunID, MachineName: l.MachineName, Harness: l.Harness, ThreadTitle: l.ThreadTitle, IssuedMs: pgval.Ms(l.IssuedAt), ExpiresMs: pgval.Ms(l.ExpiresAt)})
			}
		}
		out.Credentials = append(out.Credentials, ci)
	}
	return out, nil
}

// Revoke ends every live lease: running harnesses holding it are cancelled and re-placed with a fresh lease.
func (s *Service) Revoke(ctx context.Context, who auth.Identity, c *pb.CredentialRevoke) error {
	runs, err := s.q.RevokeLeases(ctx, store.RevokeLeasesParams{Kind: c.Kind, Name: c.Name, Env: c.Env})
	if err != nil {
		return err
	}
	for _, run := range runs {
		if r, err := s.host.Run(ctx, run); err == nil && slices.Contains([]string{"starting", "running"}, r.State) {
			s.host.CancelRevoked(ctx, r)
		}
	}
	if c.Delete {
		if err := s.q.DeleteCredential(ctx, store.DeleteCredentialParams{Kind: c.Kind, Name: c.Name, Env: c.Env}); err != nil {
			return err
		}
	}
	s.host.Audit(ctx, who.UserID, "credential.revoke", map[string]string{"kind": c.Kind, "name": c.Name, "env": c.Env, "delete": boolWord(c.Delete)})
	return nil
}

func boolWord(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// RecordLease notes a credential handed to a run, for Credentials › Leases now.
func (s *Service) RecordLease(ctx context.Context, kind, name, env string, r store.Run, exp time.Time) {
	if name == "" {
		return
	}
	_ = s.q.AddLease(ctx, store.AddLeaseParams{
		ID: ids.New("ls"), Kind: kind, Name: name, Env: env, RunID: r.ID, MachineID: r.MachineID, Harness: r.Harness, ExpiresAt: pgval.Tsz(exp),
	})
}

// LeaseSecrets adds the thread's named secrets to a run's lease, within each credential's scope (environment,
// computers, agents). Each one handed out is recorded as a lease that Revoke All Leases can end.
func (s *Service) LeaseSecrets(ctx context.Context, d *computers.Machine, r store.Run, secrets []string, l *pb.Lease) {
	if l.Env == nil {
		l.Env = map[string]string{}
	}
	if len(secrets) == 0 {
		return
	}
	// Credentials are per environment: the computer's environment picks which ones apply.
	m, err := s.q.GetMachine(ctx, d.ID)
	if err != nil {
		return
	}
	creds, err := s.q.ListCredentialsForEnv(ctx, m.Env)
	if err != nil {
		return
	}
	for _, name := range secrets {
		for _, c := range creds {
			if c.Name != name {
				continue
			}
			if len(c.Machines) > 0 && !slices.Contains(c.Machines, d.Name) {
				continue
			}
			if len(c.Agents) > 0 && !slices.Contains(c.Agents, r.Harness) {
				continue
			}
			// A secret reaches a run as the variable its name spells. One that spells a model key variable
			// ("openrouter/api-key") never reaches an agent: it would sign the agent in with a key from here. A
			// script has no agent to sign in and gets what it named.
			if c.Kind == "connection" {
				if s.leaseConnection(ctx, c, r, l) {
					s.RecordLease(ctx, c.Kind, c.Name, c.Env, r, time.Now().Add(time.Duration(c.LeaseS)*time.Second))
				}
				break
			}
			if r.Harness != "script" && modelkeys.Is(envName(c.Name)) {
				continue
			}
			v, err := s.lease.Named(ctx, c.Kind, c.Name, c.Env)
			if err != nil {
				continue
			}
			l.Env[envName(c.Name)] = v
			s.RecordLease(ctx, c.Kind, c.Name, c.Env, r, time.Now().Add(time.Duration(c.LeaseS)*time.Second))
			break
		}
	}
}

// Scopes are the secrets of an environment by name and scope, without their values.
func (s *Service) Scopes(ctx context.Context, env string) []store.ListCredentialsForEnvRow {
	rows, _ := s.q.ListCredentialsForEnv(ctx, env)
	return rows
}

// envName turns "stripe/api-key" into STRIPE_API_KEY.
func envName(name string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(name) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}
