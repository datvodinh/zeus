package remote

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/who"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/seam"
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

func (c *Client) ModelLogin(ctx context.Context, harness, model string, useAPIKey bool) (seam.Grant, error) {
	var g seam.Grant
	err := c.do(ctx, "leases.model_login", &g, harness, model, useAPIKey)
	return g, err
}

func (c *Client) HasAPIKey(ctx context.Context, provider string) bool {
	var ok bool
	_ = c.do(ctx, "leases.has_api_key", &ok, provider)
	return ok
}

func (c *Client) Named(ctx context.Context, kind, name, env string) (string, error) {
	var v string
	err := c.do(ctx, "leases.named", &v, kind, name, env)
	return v, err
}

func (c *Client) Lease(ctx context.Context, d *computers.Machine, h, model, ref string, l *pb.Lease) bool {
	var out leased
	if c.do(ctx, "logins.lease", &out, d.ID, h, model, ref, l) != nil || len(out.Lease) == 0 {
		return false
	}
	return decode(out.Lease, l) == nil && out.OK
}

func (c *Client) Shared(ctx context.Context, h string) (store.SharedLogin, error) {
	var sl store.SharedLogin
	err := c.do(ctx, "logins.shared", &sl, h)
	return sl, err
}

func (c *Client) CoordinatorReport(ctx context.Context, l *pb.LoginReport) {
	_ = c.do(ctx, "logins.coordinator_report", nil, l)
}

func (c *Client) RecordLease(ctx context.Context, kind, name, env string, r store.Run, exp time.Time) {
	_ = c.do(ctx, "credentials.record_lease", nil, kind, name, env, r, exp)
}

func (c *Client) LeaseSecrets(ctx context.Context, d *computers.Machine, r store.Run, secrets []string, env map[string]string) {
	// What comes back are stand-ins: the broker puts the values in on the way to the run's computer.
	got := map[string]string{}
	if c.do(For(ctx, d.ID), "credentials.lease_secrets", &got, d.ID, r, secrets, map[string]string{}) != nil {
		return
	}
	maps.Copy(env, got)
}

func (c *Client) Scopes(ctx context.Context, env string) []store.ListCredentialsForEnvRow {
	var rows []store.ListCredentialsForEnvRow
	_ = c.do(ctx, "credentials.scopes", &rows, env)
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
