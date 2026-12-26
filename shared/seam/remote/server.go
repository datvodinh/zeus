package remote

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"strings"
	"time"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// Server answers with the control side's own services.
type Server struct {
	Leases      seam.Leases
	Logins      seam.Logins
	Credentials seam.Credentials
	Models      seam.Models
	StepUp      seam.StepUp
	GitHub      seam.GitHub
	Control     Control
	// Online finds the connected computer a question names.
	Online *computers.Online
	// Stands keeps the secrets a question asks for and answers with stand-ins; Key is a computer's machine key, which
	// signs its grants. Audit notes each secret granted.
	Stands Stands
	Key    func(ctx context.Context, machine string) ed25519.PublicKey
	Audit  func(ctx context.Context, actor, action string, detail any)
	// Permits keeps the permits to push a project's computer grants (broker/pushgate); nil grants none.
	Permits Permits
	// Writes refuses to have the broker write repo for host: only the computer that holds the project the
	// repository belongs to may, and any while no project has it. Nil refuses none.
	Writes func(ctx context.Context, host, repo string) error
	// Bucket writes the projects' assets for the computer that holds each; nil when the broker keeps no bucket.
	Bucket seam.Bucket
}

// Permits gives out permits to push.
type Permits interface {
	Issue(machine, repo string, refs []string) string
}

// stand answers with a stand-in for a secret host granted to machine, and notes the grant.
func (s *Server) stand(ctx context.Context, host, machine, what, value string) string {
	if value == "" {
		return ""
	}
	if s.Audit != nil {
		s.Audit(ctx, "machine:"+host, "secret.grant", map[string]string{"what": what, "machine": machine})
	}
	return s.Stands.Stand(host, machine, value)
}

// in reads a question's arguments in order.
type in struct {
	args []json.RawMessage
	err  error
}

func (a *in) next(v any) {
	if a.err != nil {
		return
	}
	if len(a.args) == 0 {
		a.err = wire.Errf("bad_request", "an argument is missing")
		return
	}
	a.err = decode(a.args[0], v)
	a.args = a.args[1:]
}

func (a *in) str() (s string) { a.next(&s); return s }

// later reads an argument a newer computer sends and an older one does not: left as it is when it is missing.
func (a *in) later(v any) {
	if len(a.args) > 0 {
		a.next(v)
	}
}

// Answer answers one question from a computer whose project side runs.
//
//nolint:gocyclo,funlen // one case per method of the seam
func (s *Server) Answer(ctx context.Context, body []byte) ([]byte, error) {
	var q question
	if err := json.Unmarshal(body, &q); err != nil {
		return nil, wire.Errf("bad_request", "the question does not parse")
	}
	a := &in{args: q.Args}
	var out any
	var err error
	// A secret is answered with a stand-in, against a grant the asking computer signed.
	var host, to string
	if valued[q.Method] {
		if host, to, err = s.granted(ctx, &q); err != nil {
			return nil, err
		}
	}
	switch q.Method {
	case "leases.named":
		if kind, name := a.str(), a.str(); a.err == nil {
			var v string
			v, err = s.Leases.Named(ctx, kind, name)
			out = s.stand(ctx, host, to, kind+" "+name, v)
		}
	case "logins.coordinator_report":
		l := &pb.LoginReport{}
		if a.next(l); a.err == nil {
			s.Logins.CoordinatorReport(ctx, l)
		}
	case "credentials.record_lease":
		kind, name := a.str(), a.str()
		var r store.Run
		var exp time.Time
		a.next(&r)
		a.next(&exp)
		if a.err == nil {
			s.Credentials.RecordLease(ctx, kind, name, r, exp)
		}
	case "credentials.lease_secrets":
		machine := a.str()
		var r store.Run
		var secrets []string
		var env map[string]string
		a.next(&r)
		a.next(&secrets)
		a.next(&env)
		// The thread's secrets, for the computer the grant names and no other.
		got := map[string]string{}
		if d := s.Online.Get(machine); a.err == nil && d != nil && machine == to {
			// An older project computer: plain values only, never a connection bound to hosts.
			l := &pb.Lease{Env: got}
			err = s.Credentials.LeaseSecrets(ctx, d, r, "", secrets, l)
			for k, v := range got {
				got[k] = s.stand(ctx, host, to, "secret "+k, v)
			}
		}
		out = got
	case "credentials.lease":
		// The same, as a whole lease: every value a stand-in, and each connection's hosts.
		machine := a.str()
		var r store.Run
		var secrets []string
		var title string
		a.next(&r)
		a.next(&secrets)
		a.later(&title)
		got := leaseParts{Env: map[string]string{}}
		if d := s.Online.Get(machine); a.err == nil && d != nil && machine == to {
			l := &pb.Lease{Env: map[string]string{}}
			err = s.Credentials.LeaseSecrets(ctx, d, r, title, secrets, l)
			for k, v := range l.Env {
				got.Env[k] = s.stand(ctx, host, to, "secret "+k, v)
			}
			got.Connectors = l.Connectors
		}
		out = got
	case "credentials.connections":
		out = s.Credentials.Connections(ctx)
	case "credentials.allow":
		var at seam.ConnectionAt
		a.next(&at)
		if name := a.str(); a.err == nil {
			s.Credentials.Allow(ctx, at, name)
		}
	case "credentials.release":
		var at seam.ConnectionAt
		if a.next(&at); a.err == nil {
			s.Credentials.Release(ctx, at)
		}
	case "credentials.scopes":
		out = s.Credentials.Scopes(ctx)
	case "models.lists":
		if h, id := a.str(), a.str(); a.err == nil {
			out = s.Models.Lists(ctx, h, id)
		}
	case "models.fits":
		if h, p, id := a.str(), a.str(), a.str(); a.err == nil {
			out = s.Models.Fits(ctx, h, p, id)
		}
	case "models.for_run":
		var t store.Thread
		a.next(&t)
		if h := a.str(); a.err == nil {
			out = s.Models.ForRun(ctx, t, h)
		}
	case "step_up.stepped_up":
		var id identity
		if a.next(&id); a.err == nil {
			out = s.StepUp.SteppedUp(ctx, id.who())
		}
	case "github.app":
		web, host, ok := s.GitHub.App()
		out = ghApp{Web: web, Host: host, OK: ok}
	case "github.app_token":
		var repos []string
		if a.next(&repos); a.err == nil {
			var t token
			t.Value, t.Expires, err = s.GitHub.AppToken(ctx, repos)
			t.Value = s.standToken(ctx, host, to, repos, t.Value)
			out = t
		}
	case "github.read_token":
		var repos []string
		if a.next(&repos); a.err == nil {
			var t token
			t.Value, t.Expires, err = s.GitHub.ReadToken(ctx, repos)
			t.Value = s.stand(ctx, host, to, "github read token "+strings.Join(repos, " "), t.Value)
			out = t
		}
	case "github.push_permit":
		repo := a.str()
		var refs []string
		if a.next(&refs); a.err == nil {
			out, err = s.pushPermit(ctx, host, to, repo, refs)
		}
	case "github.checks_token":
		var repos []string
		if a.next(&repos); a.err == nil {
			var v string
			v, err = s.GitHub.ChecksToken(ctx, repos)
			// It only reads checks, and only through the broker: no computer is given it.
			out = s.Stands.Stand(host, "", v)
		}
	case "github.repositories":
		var r reposAnswer
		r.Repos, r.Owners, err = s.GitHub.Repositories(ctx)
		out = r
	case "github.make_repository":
		if owner, name := a.str(), a.str(); a.err == nil {
			err = s.GitHub.MakeRepository(ctx, owner, name)
		}
	case "github.repo.open", "github.repo.pull", "github.repo.files", "github.repo.checks", "github.repo.merge", "github.repo.can_push",
		"github.repo.default_branch", "github.repo.branch", "github.repo.ahead", "github.repo.open_pull", "github.repo.read_file", "github.repo.commit",
		"github.repo.list_files", "github.repo.branch_from", "github.repo.close", "github.repo.blob":
		out, err = s.repo(ctx, q.Method, a)
	case "control.machine_view":
		var m store.Machine
		if a.next(&m); a.err == nil {
			out = s.Control.MachineView(ctx, m)
		}
	case "control.machines":
		// Only daemons of before 1.30 ask this.
		var ms []*pb.Machine
		ms, err = s.Control.Machines(ctx)
		out = &pb.Machines{Machines: ms}
	case "control.decide_machine":
		var id identity
		a.next(&id)
		if machine, decision := a.str(), a.str(); a.err == nil {
			err = s.Control.DecideMachine(ctx, id.who(), machine, decision)
		}
	case "control.machines_changed":
		var ids []string
		if a.next(&ids); a.err == nil {
			s.Control.MachinesChanged(ctx, ids...)
		}
	case "control.save_rule":
		var rule json.RawMessage
		if a.next(&rule); a.err == nil {
			err = s.Control.SaveRule(ctx, rule)
		}
	case "control.push_approval":
		ap := &pb.Approval{}
		if a.next(ap); a.err == nil {
			s.Control.PushApproval(ap)
		}
	case "control.push_question":
		qu := &pb.Question{}
		if a.next(qu); a.err == nil {
			s.Control.PushQuestion(qu)
		}
	case "control.projects":
		out, err = s.Control.Projects(ctx)
	case "control.message_project":
		var m seam.ProjectMessage
		if a.next(&m); a.err == nil {
			err = s.Control.MessageProject(ctx, m)
		}
	case "bucket.promote", "bucket.remove", "bucket.unstage":
		out, err = s.bucket(ctx, q.Method, a)
	default:
		return nil, wire.Errf("bad_request", "the control side does not know %q", q.Method)
	}
	if a.err != nil {
		return nil, a.err
	}
	if err != nil {
		return nil, crossed(err)
	}
	if out == nil {
		return nil, nil
	}
	return encode(out)
}
