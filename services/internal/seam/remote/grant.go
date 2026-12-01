package remote

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"strconv"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/wire"
)

// A secret never crosses to the computer that asks for it here (ADR 0007). That computer holds a project and
// decides which of your computers gets which secret for a run; it says so in a grant it signs with its machine
// key, and the answer is a stand-in for each value. The broker swaps a stand-in for its value only in what it
// passes on to the computer the grant names, or when the asking computer has the broker use it at GitHub.

// valued are the questions whose answer is a secret.
var valued = map[string]bool{
	"leases.model_login": true, "leases.named": true, "credentials.lease_secrets": true,
	"github.app_token": true, "github.checks_token": true,
}

// grantLife is how long a grant is good for.
const grantLife = time.Minute

// grant says which computer the secrets a question asks for are for.
type grant struct {
	// Machine is the computer that gets them; "" when none does and the broker only uses them for the asker.
	Machine   string `json:"machine"`
	ExpiresMs int64  `json:"expires_ms"`
	// Sig is the asking computer's signature over the question, the computer and the time (signed).
	Sig []byte `json:"sig"`
}

// signed is what a grant's signature covers: the question whole, so a grant fits no other secret.
func signed(method, machine string, expiresMs int64, args []json.RawMessage) []byte {
	h := sha256.New()
	for _, a := range args {
		h.Write([]byte(strconv.Itoa(len(a)) + ":"))
		h.Write(a)
	}
	return []byte("secret-grant-v1\n" + method + "\n" + machine + "\n" + strconv.FormatInt(expiresMs, 10) + "\n" + string(h.Sum(nil)))
}

// Stands keeps secret values on the control side and gives out stand-ins (broker/grants).
type Stands interface {
	Stand(host, machine, value string) string
	Token(host, s string) string
	Fill(host, machine string, res *pb.Response)
}

type forMachine struct{}

// For marks what the project side does as done for a request this computer made, so a secret asked for on the way
// is granted to it.
func For(ctx context.Context, machine string) context.Context {
	return context.WithValue(ctx, forMachine{}, machine)
}

type fromHost struct{}

// From marks a question as asked by this computer: the broker read its certificate.
func From(ctx context.Context, host string) context.Context {
	return context.WithValue(ctx, fromHost{}, host)
}

// Host is the computer a question came from; "" when the control side asks itself.
func Host(ctx context.Context) string {
	host, _ := ctx.Value(fromHost{}).(string)
	return host
}

// grantFor signs a grant for the question when its answer is a secret.
func (c *Client) grantFor(ctx context.Context, q *question) {
	if !valued[q.Method] || c.Sign == nil {
		return
	}
	machine, _ := ctx.Value(forMachine{}).(string)
	exp := time.Now().Add(grantLife).UnixMilli()
	q.Grant = &grant{Machine: machine, ExpiresMs: exp, Sig: c.Sign(signed(q.Method, machine, exp, q.Args))}
}

// granted reads the grant of a question whose answer is a secret: who asked, and which computer it is for.
func (s *Server) granted(ctx context.Context, q *question) (host, machine string, err error) {
	host, _ = ctx.Value(fromHost{}).(string)
	g := q.Grant
	if host == "" || g == nil || s.Stands == nil || s.Key == nil {
		return "", "", wire.Errf("forbidden", "a secret is given only against a grant")
	}
	left := time.Until(time.UnixMilli(g.ExpiresMs))
	if left <= 0 || left > 2*grantLife {
		return "", "", wire.Errf("forbidden", "the grant is out of date")
	}
	key := s.Key(ctx, host)
	if len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, signed(q.Method, g.Machine, g.ExpiresMs, q.Args), g.Sig) {
		return "", "", wire.Errf("forbidden", "the grant is not signed by the computer that asks")
	}
	return host, g.Machine, nil
}

// Fill puts the values in a response host sends to machine, in place of the stand-ins host granted that machine.
func (s *Server) Fill(host, machine string, res *pb.Response) {
	if s.Stands != nil {
		s.Stands.Fill(host, machine, res)
	}
}
