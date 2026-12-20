package remote

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// control is the control side as a test sees it: it notes each call it gets and answers with fixed values.
type control struct {
	mu    sync.Mutex
	calls []string
	// titles are the thread titles the leases asked for came with, in order.
	titles []string
	// err is what the next failing call returns.
	err error
	// leaseErr is what LeaseSecrets returns: a connection the control side could not read.
	leaseErr error
}

func (c *control) note(format string, args ...any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls = append(c.calls, fmt.Sprintf(format, args...))
}

func (c *control) got() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return strings.Join(c.calls, "\n")
}

func (c *control) Named(_ context.Context, kind, name string) (string, error) {
	c.note("named %s %s", kind, name)
	if name == "unset" {
		return "", c.err
	}
	return "value-of-" + name, c.err
}

func (c *control) CoordinatorReport(_ context.Context, l *pb.LoginReport) {
	c.note("report %s %s %v", l.Harness, l.Code, l.Done)
}

func (c *control) RecordLease(_ context.Context, kind, name string, r store.Run, exp time.Time) {
	c.note("record %s %s %s %d", kind, name, r.ID, exp.UnixMilli())
}

func (c *control) LeaseSecrets(_ context.Context, d *computers.Machine, r store.Run, title string, secrets []string, l *pb.Lease) error {
	c.note("lease %s %s %v", d.ID, r.ID, secrets)
	if c.leaseErr != nil {
		return c.leaseErr
	}
	c.mu.Lock()
	c.titles = append(c.titles, title)
	c.mu.Unlock()
	for _, s := range secrets {
		l.Env[s] = "value-of-" + s
	}
	l.Connectors = append(l.Connectors, &pb.LeasedConnector{Name: "stripe", Hosts: []string{"api.stripe.com"}})
	return nil
}

func (c *control) Scopes(context.Context) []store.ListRunCredentialsRow {
	return []store.ListRunCredentialsRow{{Kind: "connection", Name: "db", Machines: []string{"m1"}}}
}

func (c *control) Allow(_ context.Context, at seam.ConnectionAt, name string) {
	c.note("allow %s %s %s %s %s %s", at.Project, at.ProjectName, at.Thread, at.Schedule, at.Title, name)
}

func (c *control) Release(_ context.Context, at seam.ConnectionAt) {
	c.note("release %s %s", at.Thread, at.Schedule)
}

func (c *control) Connections(context.Context) []*pb.CredentialInfo {
	return []*pb.CredentialInfo{{Kind: "connection", Name: "stripe", ExpiresMs: 5}}
}

func (c *control) Lists(_ context.Context, h, id string) bool { return h == "codex" && id == "gpt" }
func (c *control) Fits(_ context.Context, h, provider, id string) bool {
	return h == "opencode" && provider == "openai" && id == "gpt"
}

func (c *control) ForRun(_ context.Context, t store.Thread, h string) string {
	return "model-for-" + t.ID + "-" + h
}

func (c *control) SteppedUp(_ context.Context, id who.Identity) bool {
	c.note("stepped %s %s %s", id.UserID, id.Name, id.Session)
	return id.UserID == "u1"
}

func (c *control) App() (web, host string, ok bool) { return "https://github.com", "github.com", true }

func (c *control) AppToken(_ context.Context, repos []string) (string, time.Time, error) {
	return "ghs_app_" + strings.Join(repos, "+"), time.UnixMilli(1_800_000_000_000).UTC(), c.err
}

func (c *control) ReadToken(_ context.Context, repos []string) (string, time.Time, error) {
	return "ghs_read_" + strings.Join(repos, "+"), time.UnixMilli(1_800_000_000_000).UTC(), c.err
}

func (c *control) ChecksToken(_ context.Context, repos []string) (string, error) {
	return "ghs_checks_" + strings.Join(repos, "+"), c.err
}

func (c *control) On(repo, token string) seam.Repo { return &repoFake{c: c, repo: repo, token: token} }

func (c *control) Repositories(context.Context) ([]seam.RepoInfo, []string, error) {
	return []seam.RepoInfo{{Name: "o/r", Private: true}}, []string{"o"}, c.err
}

func (c *control) MakeRepository(_ context.Context, owner, name string) error {
	c.note("make %s/%s", owner, name)
	return c.err
}

// PushPermit is asked of the broker through the seam, never of its own GitHub.
func (c *control) PushPermit(context.Context, string, string, []string) (string, error) {
	return "", errors.New("asked of the control side's own GitHub")
}

func (c *control) MachineView(_ context.Context, m store.Machine) *pb.Machine {
	return &pb.Machine{Id: m.ID, Name: "view of " + m.Name}
}

func (c *control) Machines(context.Context) ([]*pb.Machine, error) {
	return []*pb.Machine{{Id: "m1"}, {Id: "m2"}}, c.err
}

func (c *control) DecideMachine(_ context.Context, id who.Identity, machine, decision string) error {
	c.note("decide %s %s %s", id.UserID, machine, decision)
	return c.err
}

func (c *control) MachinesChanged(_ context.Context, machines ...string) {
	c.note("changed %v", machines)
}

func (c *control) SaveRule(_ context.Context, rule []byte) error {
	c.note("rule %s", rule)
	return c.err
}

func (c *control) PushApproval(ap *pb.Approval) { c.note("approval %s", ap.Id) }
func (c *control) PushQuestion(q *pb.Question)  { c.note("question %s", q.Id) }

func (c *control) Projects(context.Context) ([]seam.ProjectName, error) {
	return []seam.ProjectName{{ID: "p1", Name: "One"}}, c.err
}

func (c *control) MessageProject(_ context.Context, m seam.ProjectMessage) error {
	c.note("message %s>%s %s", m.From, m.To, m.Text)
	return c.err
}

// stands gives out stand-ins that name who was granted what, so a test can read them.
type stands struct{ filled []string }

func (s *stands) Stand(host, machine, value string) string {
	return "stand(" + host + "," + machine + "," + value + ")"
}

// StandOut names what leaves as well: "stand(host,machine,value) out(read)".
func (s *stands) StandOut(host, machine, value, out string) string {
	return s.Stand(host, machine, value) + " out(" + out + ")"
}

func (s *stands) Token(host, v string) string {
	if rest, ok := strings.CutPrefix(v, "stand("+host+","); ok {
		rest, _, _ = strings.Cut(rest, ")")
		_, value, _ := strings.Cut(rest, ",")
		return value
	}
	return v
}

func (s *stands) Fill(host, machine string, _ *pb.Response) {
	s.filled = append(s.filled, host+">"+machine)
}

// side is a control side and a project side's client joined as the tunnel joins them.
type side struct {
	*control
	client *Client
	server *Server
	stands *stands
	audit  []string
	// asked is the last question as it crossed; tamper changes one before it is answered.
	asked  []byte
	tamper func(body []byte) []byte
	// from is the computer the broker read off the certificate; "" for none.
	from string
}

func newSide(t *testing.T) *side {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	s := &side{control: &control{}, stands: &stands{}, from: "host1"}
	online := computers.NewOnline()
	online.Add(computers.NewMachine("m1", "mac", nil))
	s.server = &Server{
		Leases: s.control, Logins: s.control, Credentials: s.control, Models: s.control, StepUp: s.control,
		GitHub: s.control, Control: s.control, Online: online, Stands: s.stands,
		Key: func(_ context.Context, machine string) ed25519.PublicKey {
			if machine == "host1" {
				return pub
			}
			return nil
		},
		Audit: func(_ context.Context, actor, action string, detail any) {
			s.audit = append(s.audit, fmt.Sprintf("%s %s %v", actor, action, detail))
		},
	}
	s.client = &Client{
		Sign: func(msg []byte) []byte { return ed25519.Sign(priv, msg) },
		Ask: func(ctx context.Context, body []byte) ([]byte, error) {
			if s.tamper != nil {
				body = s.tamper(body)
			}
			s.asked = body
			if s.from != "" {
				ctx = From(ctx, s.from)
			}
			res, err := s.server.Answer(ctx, body)
			return res, overTunnel(err)
		},
	}
	return s
}

// overTunnel is an error as the tunnel carries it: a code and a message, nothing else.
func overTunnel(err error) error {
	if err == nil {
		return nil
	}
	if we, ok := errors.AsType[*wire.Error](err); ok {
		return &wire.Error{Code: we.Code, Message: we.Message}
	}
	return &wire.Error{Code: "internal", Message: err.Error()}
}
