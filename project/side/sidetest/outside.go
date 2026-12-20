package sidetest

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"example.com/app/shared/common/who"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// Control is the control side as the project side sees it. It records what it is told, and answers with what a
// test put in its fields.
type Control struct {
	mu      sync.Mutex
	changed []string
	sent    []seam.ProjectMessage
	reports []*pb.LoginReport
	Others  []seam.ProjectName
	Fleet   []*pb.Machine
	// away are the projects whose computer is away (SetAway): a message to one is not handed over.
	away map[string]bool
}

// CertMachine knows no certificate.
func (*Control) CertMachine(*http.Request) (machine string, code int, why string) {
	return "", http.StatusUnauthorized, "no certificate"
}

// MachineView is a computer by id and name only.
func (*Control) MachineView(_ context.Context, m store.Machine) *pb.Machine {
	return &pb.Machine{Id: m.ID, Name: m.Name}
}

// Machines are the computers in Fleet.
func (c *Control) Machines(context.Context) ([]*pb.Machine, error) { return c.Fleet, nil }

// DecideMachine accepts every decision.
func (*Control) DecideMachine(context.Context, who.Identity, string, string) error { return nil }

// MachinesChanged records the computers whose rows were sent again.
func (c *Control) MachinesChanged(_ context.Context, machines ...string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.changed = append(c.changed, machines...)
}

// SaveRule accepts every rule.
func (*Control) SaveRule(context.Context, []byte) error { return nil }

// PushApproval sends nothing.
func (*Control) PushApproval(*pb.Approval) {}

// PushQuestion sends nothing.
func (*Control) PushQuestion(*pb.Question) {}

// Projects are the projects in Others.
func (c *Control) Projects(context.Context) ([]seam.ProjectName, error) { return c.Others, nil }

// MessageProject records the message, or refuses it with seam.ErrAway for a project whose computer is away.
func (c *Control) MessageProject(_ context.Context, m seam.ProjectMessage) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.away[m.To] {
		return seam.ErrAway
	}
	c.sent = append(c.sent, m)
	return nil
}

// CoordinatorReport records a coordinator host's sign-in report.
func (c *Control) CoordinatorReport(_ context.Context, l *pb.LoginReport) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.reports = append(c.reports, l)
}

// Changed are the computers whose rows were sent again, in order.
func (c *Control) Changed() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.changed...)
}

// SetAway says whether a project's computer is away.
func (c *Control) SetAway(project string, away bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.away == nil {
		c.away = map[string]bool{}
	}
	c.away[project] = away
}

// Sent are the messages handed over for other projects.
func (c *Control) Sent() []seam.ProjectMessage {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]seam.ProjectMessage(nil), c.sent...)
}

// Reports are the sign-in reports received.
func (c *Control) Reports() []*pb.LoginReport {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]*pb.LoginReport(nil), c.reports...)
}

var errOutside = errors.New("sidetest: nothing outside the project side is there")

// outside stands for the seam's services with nothing behind them: no secrets, no models, no GitHub.
type outside struct{}

func (outside) Named(context.Context, string, string) (string, error) { return "", errOutside }

func (outside) RecordLease(context.Context, string, string, store.Run, time.Time) {}

func (outside) LeaseSecrets(context.Context, *computers.Machine, store.Run, string, []string, *pb.Lease) error {
	return nil
}

func (outside) Scopes(context.Context) []store.ListRunCredentialsRow { return nil }

// Credentials stands for the control side's connections: their names, scopes and hosts, never a value.
type Credentials struct {
	outside
	Rows []store.ListRunCredentialsRow
	mu   sync.Mutex
	// Uses are what the project side reported as allowed, "<thread or schedule>|<name>", in the order reported.
	Uses []string
}

func (c *Credentials) Scopes(context.Context) []store.ListRunCredentialsRow { return c.Rows }

func (c *Credentials) Allow(_ context.Context, at seam.ConnectionAt, name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if u := at.Thread + at.Schedule + "|" + name; !slices.Contains(c.Uses, u) {
		c.Uses = append(c.Uses, u)
	}
}

func (c *Credentials) Release(_ context.Context, at seam.ConnectionAt) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Uses = slices.DeleteFunc(c.Uses, func(u string) bool { return strings.HasPrefix(u, at.Thread+at.Schedule+"|") })
}

// Allowed is a copy of Uses.
func (c *Credentials) Allowed() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.Uses)
}

func (outside) Connections(context.Context) []*pb.CredentialInfo { return nil }

func (outside) Lists(context.Context, string, string) bool { return true }

func (outside) Fits(context.Context, string, string, string) bool { return true }

func (outside) ForRun(_ context.Context, t store.Thread, _ string) string { return t.Model }

func (outside) SteppedUp(context.Context, who.Identity) bool { return false }

func (outside) App() (web, host string, ok bool) { return "", "", false }

func (outside) AppToken(context.Context, []string) (value string, expires time.Time, err error) {
	return "", time.Time{}, errOutside
}

func (outside) ChecksToken(context.Context, []string) (string, error) { return "", errOutside }

func (outside) ReadToken(context.Context, []string) (value string, expires time.Time, err error) {
	return "", time.Time{}, errOutside
}

func (outside) PushPermit(context.Context, string, string, []string) (string, error) {
	return "", errOutside
}

func (outside) On(string, string) seam.Repo { return nil }

func (outside) Repositories(context.Context) (repos []seam.RepoInfo, owners []string, err error) {
	return nil, nil, errOutside
}

func (outside) MakeRepository(context.Context, string, string) error { return errOutside }
