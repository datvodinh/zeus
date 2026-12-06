// Package remote carries the seam (internal/seam) between two computers: the project side on a computer that holds
// records asks, and the broker's control side answers (ADR 0007). Client is the asking end and Server the
// answering end; both are here so that what one writes the other reads.
package remote

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/who"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/seam"
)

// Control is what the project side asks of the control side beyond the seam's services (side.Control, less the
// HTTP certificate check, which does not cross).
type Control interface {
	MachineView(ctx context.Context, m store.Machine) *pb.Machine
	Machines(ctx context.Context) ([]*pb.Machine, error)
	DecideMachine(ctx context.Context, who who.Identity, id, decision string) error
	MachinesChanged(ctx context.Context, machines ...string)
	SaveRule(ctx context.Context, rule []byte) error
	PushApproval(ap *pb.Approval)
	PushQuestion(q *pb.Question)
	Projects(ctx context.Context) ([]seam.ProjectName, error)
	MessageProject(ctx context.Context, m seam.ProjectMessage) error
}

// question is one call: the method and its arguments, each as JSON (a protobuf message as protojson).
type question struct {
	Method string            `json:"method"`
	Args   []json.RawMessage `json:"args"`
	// Grant is there when the answer is a secret (grant.go).
	Grant *grant `json:"grant,omitempty"`
}

// Errors that cross as a code, so the asking end gets the same sentinel back.
const (
	codeNoLogin = "seam_no_login"
	codeNoRows  = "seam_no_rows"
	codeMoved   = "seam_moved"
	// codeGitHub is followed by the status GitHub refused with.
	codeGitHub = "seam_github_"
)

// leased is a pb.Lease with whether there was one to give.
type leased struct {
	OK    bool            `json:"ok"`
	Lease json.RawMessage `json:"lease"`
}

// token is an installation token and when it ends.
type token struct {
	Value   string    `json:"value"`
	Expires time.Time `json:"expires"`
}

// ghApp is where the GitHub App lives.
type ghApp struct {
	Web  string `json:"web"`
	Host string `json:"host"`
	OK   bool   `json:"ok"`
}

// identity is who.Identity as it crosses.
type identity struct {
	UserID  string `json:"user_id"`
	Name    string `json:"name"`
	Session []byte `json:"session"`
}

func (i identity) who() who.Identity {
	return who.Identity{UserID: i.UserID, Name: i.Name, Session: i.Session}
}

var pbIn = protojson.UnmarshalOptions{DiscardUnknown: true}

// encode writes one value: a protobuf message as protojson, anything else as JSON.
func encode(v any) (json.RawMessage, error) {
	if m, ok := v.(proto.Message); ok {
		return protojson.Marshal(m)
	}
	return json.Marshal(v)
}

// decode reads one value written by encode.
func decode(raw json.RawMessage, v any) error {
	if m, ok := v.(proto.Message); ok {
		return pbIn.Unmarshal(raw, m)
	}
	return json.Unmarshal(raw, v)
}

// crossed turns an error into what crosses.
func crossed(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, seam.ErrNoLogin):
		return &wire.Error{Code: codeNoLogin, Message: err.Error()}
	case errors.Is(err, pgx.ErrNoRows):
		return &wire.Error{Code: codeNoRows, Message: err.Error()}
	case errors.Is(err, seam.ErrMoved):
		return &wire.Error{Code: codeMoved, Message: err.Error()}
	}
	if ge, ok := errors.AsType[*seam.GitHubError](err); ok {
		return &wire.Error{Code: codeGitHub + strconv.Itoa(ge.Status), Message: ge.Message}
	}
	return err
}

// uncrossed gives the asking end the error the answering end had.
func uncrossed(err error) error {
	if we, ok := errors.AsType[*wire.Error](err); ok {
		switch we.Code {
		case codeNoLogin:
			return seam.ErrNoLogin
		case codeNoRows:
			return pgx.ErrNoRows
		case codeMoved:
			return seam.ErrMoved
		}
		if status, ok := strings.CutPrefix(we.Code, codeGitHub); ok {
			n, _ := strconv.Atoi(status)
			return &seam.GitHubError{Status: n, Message: we.Message}
		}
	}
	return err
}
