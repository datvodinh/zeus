package remote

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"time"

	"example.com/app/shared/common/who"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// Client asks the control side. It is every seam service and Control at once.
type Client struct {
	// Ask sends one question and returns its answer.
	Ask func(ctx context.Context, body []byte) ([]byte, error)
	// Sign signs with this computer's machine key: a grant for each secret asked for (grant.go).
	Sign func(msg []byte) []byte
}

func (c *Client) do(ctx context.Context, method string, out any, args ...any) error {
	q := question{Method: method}
	for _, a := range args {
		raw, err := encode(a)
		if err != nil {
			return err
		}
		q.Args = append(q.Args, raw)
	}
	c.grantFor(ctx, &q)
	body, err := json.Marshal(q)
	if err != nil {
		return err
	}
	res, err := c.Ask(ctx, body)
	if err != nil {
		return uncrossed(err)
	}
	if out == nil {
		return nil
	}
	return decode(res, out)
}

// short bounds a question asked where the caller has no context to give.
func short() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 10*time.Second)
}

func (c *Client) Named(ctx context.Context, kind, name string) (string, error) {
	var v string
	err := c.do(ctx, "leases.named", &v, kind, name)
	return v, err
}

func (c *Client) CoordinatorReport(ctx context.Context, l *pb.LoginReport) {
	_ = c.do(ctx, "logins.coordinator_report", nil, l)
}

func (c *Client) RecordLease(ctx context.Context, kind, name string, r store.Run, exp time.Time) {
	_ = c.do(ctx, "credentials.record_lease", nil, kind, name, r, exp)
}

func (c *Client) LeaseSecrets(ctx context.Context, d *computers.Machine, r store.Run, title string, secrets []string, l *pb.Lease) error {
	// What comes back are stand-ins: the broker puts the values in on the way to the run's computer.
	var got leaseParts
	if err := c.do(For(ctx, d.ID), "credentials.lease", &got, d.ID, r, secrets, title); err != nil {
		return err
	}
	if l.Env == nil {
		l.Env = map[string]string{}
	}
	maps.Copy(l.Env, got.Env)
	l.Connectors = append(l.Connectors, got.Connectors...)
	return nil
}

func (c *Client) Connections(ctx context.Context) []*pb.CredentialInfo {
	var out []*pb.CredentialInfo
	_ = c.do(ctx, "credentials.connections", &out)
	return out
}

func (c *Client) Allow(ctx context.Context, at seam.ConnectionAt, name string) {
	_ = c.do(ctx, "credentials.allow", nil, at, name)
}

func (c *Client) Release(ctx context.Context, at seam.ConnectionAt) {
	_ = c.do(ctx, "credentials.release", nil, at)
}

func (c *Client) Scopes(ctx context.Context) []store.ListRunCredentialsRow {
	var rows []store.ListRunCredentialsRow
	_ = c.do(ctx, "credentials.scopes", &rows)
	return rows
}

func (c *Client) Lists(ctx context.Context, h, id string) bool {
	var ok bool
	_ = c.do(ctx, "models.lists", &ok, h, id)
	return ok
}

func (c *Client) Fits(ctx context.Context, h, provider, id string) bool {
	var ok bool
	_ = c.do(ctx, "models.fits", &ok, h, provider, id)
	return ok
}

func (c *Client) ForRun(ctx context.Context, t store.Thread, h string) string {
	var m string
	_ = c.do(ctx, "models.for_run", &m, t, h)
	return m
}

func (c *Client) SteppedUp(ctx context.Context, id who.Identity) bool {
	if id.SteppedUp {
		return true
	}
	var ok bool
	_ = c.do(ctx, "step_up.stepped_up", &ok, identity{UserID: id.UserID, Name: id.Name, Session: id.Session})
	return ok
}

type asMachine struct{}

// AsMachine marks a request the broker passed on as made by this computer: the broker checked its certificate.
func AsMachine(ctx context.Context, machine string) context.Context {
	return context.WithValue(ctx, asMachine{}, machine)
}

// CertMachine does not cross: a computer's HTTP requests go to the broker, which checks their certificate itself
// and says who asked when it passes one on (AsMachine).
func (c *Client) CertMachine(r *http.Request) (machine string, code int, why string) {
	if m, _ := r.Context().Value(asMachine{}).(string); m != "" {
		return m, 0, ""
	}
	return "", http.StatusServiceUnavailable, "this computer takes no requests from other computers"
}

func (c *Client) App() (web, host string, ok bool) {
	ctx, cancel := short()
	defer cancel()
	var a ghApp
	_ = c.do(ctx, "github.app", &a)
	return a.Web, a.Host, a.OK
}

func (c *Client) AppToken(ctx context.Context, repos []string) (string, time.Time, error) {
	var t token
	err := c.do(ctx, "github.app_token", &t, repos)
	return t.Value, t.Expires, err
}

// ReadToken is a token that only reads repos, for the computer this request is for.
func (c *Client) ReadToken(ctx context.Context, repos []string) (string, time.Time, error) {
	var t token
	err := c.do(ctx, "github.read_token", &t, repos)
	return t.Value, t.Expires, err
}

// MachineView is the computer as the apps see it; when the control side cannot be asked, its name alone.
func (c *Client) MachineView(ctx context.Context, m store.Machine) *pb.Machine {
	out := &pb.Machine{}
	if c.do(ctx, "control.machine_view", out, m) != nil {
		return &pb.Machine{Id: m.ID, Name: m.Name}
	}
	return out
}

func (c *Client) Machines(ctx context.Context) ([]*pb.Machine, error) {
	out := &pb.Machines{}
	if err := c.do(ctx, "control.machines", out); err != nil {
		return nil, err
	}
	return out.Machines, nil
}

func (c *Client) DecideMachine(ctx context.Context, id who.Identity, machine, decision string) error {
	return c.do(ctx, "control.decide_machine", nil, identity{UserID: id.UserID, Name: id.Name, Session: id.Session}, machine, decision)
}

func (c *Client) MachinesChanged(ctx context.Context, machines ...string) {
	_ = c.do(ctx, "control.machines_changed", nil, machines)
}

func (c *Client) SaveRule(ctx context.Context, rule []byte) error {
	return c.do(ctx, "control.save_rule", nil, json.RawMessage(rule))
}

func (c *Client) PushApproval(ap *pb.Approval) {
	ctx, cancel := short()
	defer cancel()
	_ = c.do(ctx, "control.push_approval", nil, ap)
}

func (c *Client) PushQuestion(q *pb.Question) {
	ctx, cancel := short()
	defer cancel()
	_ = c.do(ctx, "control.push_question", nil, q)
}

func (c *Client) Projects(ctx context.Context) ([]seam.ProjectName, error) {
	var ps []seam.ProjectName
	err := c.do(ctx, "control.projects", &ps)
	return ps, err
}

func (c *Client) MessageProject(ctx context.Context, m seam.ProjectMessage) error {
	return c.do(ctx, "control.message_project", nil, m)
}
