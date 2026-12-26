// Package credentials is what you gave the broker to hand to runs: secrets for outside systems (a deploy token, an
// SSH key, a site's login), each with a scope, and the leases that record who got one. Never a model key or sign-in:
// those are set on the worker and stay there.
package credentials

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/broker/pkg/auth"
	"example.com/app/broker/pkg/lease"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/text"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// Host is what credentials needs from the rest of the broker.
type Host interface {
	Audit(ctx context.Context, actor, action string, detail any)
	// ReplacePaused places paused threads again.
	ReplacePaused(ctx context.Context)
	// CancelRevoked stops a live run whose credential was revoked; its thread goes on in a new run that leases again.
	CancelRevoked(ctx context.Context, r store.Run)
	// Run reads a run from the records of its project's computer.
	Run(ctx context.Context, id string) (store.Run, error)
	// Disallow has the computer that holds a thread revoke its approval of a connection and stop its run (D26).
	Disallow(ctx context.Context, thread, name string) error
	// DropFromSchedules has the computer that holds a project remove a connection from its schedules.
	DropFromSchedules(ctx context.Context, project, name string) error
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

// Kinds are what may be stored: connections, and the owner's GitHub token, which is not one (git hosting is the
// platform's own).
var Kinds = []string{"connection", "github_token"}

// leaseFor is how long a lease is recorded for: the run's lease (LeaseGet) is good for an hour.
const leaseFor = time.Hour

// modelKinds are the kinds the broker stored once: a model provider's key and the Claude subscription token.
var modelKinds = []string{"api_key", "claude_token"}

// oldKinds became connections in contract v1.77.
var oldKinds = []string{"env_var", "secret", "ssh_key", "login"}

func (s *Service) Set(ctx context.Context, who auth.Identity, c *pb.CredentialSet) error {
	switch {
	case slices.Contains(modelKinds, c.Kind):
		return bad("A model key or sign-in is set on the machine, not stored here")
	case slices.Contains(oldKinds, c.Kind):
		return bad("Add it as a connection: what it is for, and its value under the variable a run gets it as")
	case !slices.Contains(Kinds, c.Kind):
		return bad("unknown credential kind")
	}
	name := strings.TrimSpace(c.Name)
	value := strings.TrimSpace(c.Value)
	if c.Kind == "github_token" {
		name, c.Provider = "github", "github"
	} else if name == "" {
		return bad("a credential needs a name")
	}
	_, existsErr := s.q.GetCredentialScope(ctx, store.GetCredentialScopeParams{Kind: c.Kind, Name: name})
	if c.Kind == "connection" {
		if err := s.setConnection(ctx, c, name); err != nil {
			return err
		}
	} else if value == "" && existsErr != nil {
		return bad("empty value")
	}
	hint := ""
	if value != "" && c.Kind != "connection" {
		var exp pgtype.Timestamptz
		if c.ExpiresMs > 0 {
			exp = pgval.Tsz(time.UnixMilli(c.ExpiresMs))
		}
		if err := s.lease.PutNamed(ctx, c.Kind, name, value); err != nil {
			return err
		}
		if err := s.q.PutCredential(ctx, store.PutCredentialParams{Kind: c.Kind, Name: name, Provider: c.Provider, ExpiresAt: exp}); err != nil {
			return err
		}
		hint = hintOf(value)
	}
	if err := s.q.SetCredentialScope(ctx, store.SetCredentialScopeParams{
		Kind: c.Kind, Name: name, Machines: text.NonNil(c.Machines), Hint: hint,
	}); err != nil {
		return err
	}
	s.host.Audit(ctx, who.UserID, "credential.set", map[string]string{"kind": c.Kind, "name": name})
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
			Kind: r.Kind, Name: r.Name, Provider: r.Provider, ExpiresMs: pgval.Ms(r.ExpiresAt), UpdatedMs: pgval.Ms(r.UpdatedAt),
			Machines: r.Machines, Hint: r.Hint, Description: r.Description,
			Hosts: r.Hosts,
		}
		for _, k := range keys {
			if k.Kind == r.Kind && k.Name == r.Name {
				ci.Keys = append(ci.Keys, &pb.CredentialKey{Key: k.Key, Hint: k.Hint})
			}
		}
		for _, l := range leases {
			if l.Kind == r.Kind && l.Name == r.Name {
				ci.Leases = append(ci.Leases, &pb.LeaseInfo{Run: l.RunID, MachineName: l.MachineName, Harness: l.Harness, ThreadTitle: l.ThreadTitle, IssuedMs: pgval.Ms(l.IssuedAt), ExpiresMs: pgval.Ms(l.ExpiresAt)})
			}
		}
		out.Credentials = append(out.Credentials, ci)
	}
	s.fillAllowed(ctx, out.Credentials, leases)
	return out, nil
}

// Revoke ends every live lease: running harnesses holding it are cancelled and re-placed with a fresh lease.
func (s *Service) Revoke(ctx context.Context, who auth.Identity, c *pb.CredentialRevoke) error {
	runs, err := s.q.RevokeLeases(ctx, store.RevokeLeasesParams{Kind: c.Kind, Name: c.Name})
	if err != nil {
		return err
	}
	for _, run := range runs {
		if r, err := s.host.Run(ctx, run); err == nil && slices.Contains([]string{"starting", "running"}, r.State) {
			s.host.CancelRevoked(ctx, r)
		}
	}
	if c.Delete {
		if err := s.forget(ctx, c.Name); err != nil {
			return err
		}
		// OpenBao first: while its values are there the row stays, so a delete it refused can be asked again.
		if err := s.lease.Delete(ctx, c.Kind, c.Name); err != nil {
			return err
		}
		if err := s.q.DeleteCredential(ctx, store.DeleteCredentialParams{Kind: c.Kind, Name: c.Name}); err != nil {
			return err
		}
	}
	s.host.Audit(ctx, who.UserID, "credential.revoke", map[string]string{"kind": c.Kind, "name": c.Name, "delete": boolWord(c.Delete)})
	return nil
}

func boolWord(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// RecordLease notes a credential handed to a run, for Credentials › Leases now.
func (s *Service) RecordLease(ctx context.Context, kind, name string, r store.Run, exp time.Time) {
	s.recordLease(ctx, kind, name, r, "", exp)
}

// recordLease keeps the title of the run's thread with the lease: the broker holds no thread, so Leases now could
// not look it up.
func (s *Service) recordLease(ctx context.Context, kind, name string, r store.Run, title string, exp time.Time) {
	if name == "" {
		return
	}
	// A run that leases again (a connection allowed during it) keeps one lease of each, its time extended.
	if n, err := s.q.RenewLease(ctx, store.RenewLeaseParams{RunID: r.ID, Kind: kind, Name: name, ExpiresAt: pgval.Tsz(exp)}); err == nil && n > 0 {
		return
	}
	_ = s.q.AddLease(ctx, store.AddLeaseParams{
		ID: ids.New("ls"), Kind: kind, Name: name, RunID: r.ID, MachineID: r.MachineID, Harness: r.Harness, ExpiresAt: pgval.Tsz(exp),
		ThreadTitle: title, ThreadID: r.ThreadID,
	})
}

// LeaseSecrets adds the thread's named connections to a run's lease, within each one's computers. Each one handed
// out is recorded as a lease that Revoke All Leases can end. One OpenBao cannot read fails the whole lease, so the
// run does not start without values its thread was allowed.
func (s *Service) LeaseSecrets(ctx context.Context, d *computers.Machine, r store.Run, title string, secrets []string, l *pb.Lease) error {
	if l.Env == nil {
		l.Env = map[string]string{}
	}
	if len(secrets) == 0 {
		return nil
	}
	// Only a computer this workspace knows gets any.
	if _, err := s.q.GetMachine(ctx, d.ID); errors.Is(err, pgx.ErrNoRows) {
		return nil
	} else if err != nil {
		return err
	}
	creds, err := s.q.ListRunCredentials(ctx)
	if err != nil {
		return err
	}
	env := map[string]string{}
	got := &pb.Lease{Env: env}
	var leased []string
	for _, c := range creds {
		if !slices.Contains(secrets, c.Name) || (len(c.Machines) > 0 && !slices.Contains(c.Machines, d.Name())) {
			continue
		}
		ok, err := s.leaseConnection(ctx, c, r, got)
		if err != nil {
			return err
		}
		if ok {
			leased = append(leased, c.Name)
		}
	}
	maps.Copy(l.Env, env)
	l.Connectors = append(l.Connectors, got.Connectors...)
	for _, name := range leased {
		s.recordLease(ctx, "connection", name, r, title, time.Now().Add(leaseFor))
	}
	return nil
}

// Scopes are the secrets by name and scope, without their values.
func (s *Service) Scopes(ctx context.Context) []store.ListRunCredentialsRow {
	rows, _ := s.q.ListRunCredentials(ctx)
	return rows
}
