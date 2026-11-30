package host

import (
	"context"
	"net/http"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/who"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/seam"
)

// away stands in for the control side while this computer cannot ask it: every question is answered "no" or
// "unavailable", and nothing is sent.
type away struct{}

var errAway = &wire.Error{Code: "unavailable", Message: "this computer cannot reach the broker for that yet", Reason: "away"}

func (away) ModelLogin(context.Context, string, string, bool) (seam.Grant, error) {
	return seam.Grant{}, errAway
}
func (away) HasAPIKey(context.Context, string) bool                        { return false }
func (away) Named(context.Context, string, string, string) (string, error) { return "", errAway }

func (away) Lease(context.Context, *computers.Machine, string, string, string, *pb.Lease) bool {
	return false
}

func (away) Shared(context.Context, string) (store.SharedLogin, error) {
	return store.SharedLogin{}, seam.ErrNoLogin
}
func (away) CoordinatorReport(context.Context, *pb.LoginReport) {}

func (away) RecordLease(context.Context, string, string, string, store.Run, time.Time) {}

func (away) LeaseSecrets(context.Context, *computers.Machine, store.Run, []string, map[string]string) {
}

func (away) Lists(context.Context, string, string) bool          { return false }
func (away) Fits(context.Context, string, string, string) bool   { return false }
func (away) ForRun(context.Context, store.Thread, string) string { return "" }

func (away) SteppedUp(context.Context, who.Identity) bool { return false }

func (away) CertMachine(*http.Request) (machine string, code int, why string) {
	return "", http.StatusServiceUnavailable, errAway.Message
}

func (away) App() (web, host string, ok bool) { return "", "", false }

func (away) AppToken(context.Context, []string) (string, time.Time, error) {
	return "", time.Time{}, errAway
}

func (away) ChecksToken(context.Context, []string) (string, error) { return "", errAway }

func (away) On(string, string) seam.Repo { return awayRepo{} }

func (away) MachineView(_ context.Context, m store.Machine) *pb.Machine {
	return &pb.Machine{Id: m.ID, Name: m.Name}
}
func (away) Machines(context.Context) ([]*pb.Machine, error) { return nil, errAway }

func (away) DecideMachine(context.Context, who.Identity, string, string) error { return errAway }
func (away) MachinesChanged(context.Context, ...string)                        {}
func (away) PushApproval(*pb.Approval)                                         {}
func (away) PushQuestion(*pb.Question)                                         {}

// awayRepo is a repository this computer cannot ask GitHub about.
type awayRepo struct{}

func (awayRepo) Open(context.Context, seam.NewPull) (seam.Opened, error) {
	return seam.Opened{}, errAway
}
func (awayRepo) Pull(context.Context, int) (*seam.Pull, error)        { return nil, errAway }
func (awayRepo) Files(context.Context, int, int) ([]seam.File, error) { return nil, errAway }
func (awayRepo) Checks(context.Context, string) ([]seam.Check, error) { return nil, errAway }
func (awayRepo) Merge(context.Context, int, string) error             { return errAway }
