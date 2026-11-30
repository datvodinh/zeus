package logins

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/sealbox"
)

// A shared sign-in is kept here and nowhere else (ADR 0007, contract section 17): the computer the sign-in ran on
// keeps what the CLI produced in its own state folder. The broker learns only who is signed in and until when. A
// run on another computer gets what it needs sealed for that computer's box key, after this one checked the key
// against the broker CA it pinned at pairing; the broker carries the sealed bytes and cannot open them.

// kept is one harness's sign-in as this computer keeps it: the CLI's login file, or Claude's long-lived token.
type kept struct {
	File  string `json:"file,omitempty"`
	Token string `json:"token,omitempty"`
}

func (d *Service) keptPath(h string) string { return filepath.Join(d.dir, "kept", h+".json") }

// keep stores a sign-in, replacing the file whole.
func (d *Service) keep(h string, k kept) error {
	b, err := json.Marshal(k)
	if err != nil {
		return err
	}
	path := d.keptPath(h)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Kept is the sign-in kept here for a harness, if any.
func (d *Service) kept(h string) (kept, bool) {
	var k kept
	b, err := os.ReadFile(d.keptPath(h))
	if err != nil || json.Unmarshal(b, &k) != nil || (k.File == "" && k.Token == "") {
		return kept{}, false
	}
	return k, true
}

// Keeps says whether this computer keeps the harness's sign-in.
func (d *Service) Keeps(h string) bool {
	_, ok := d.kept(h)
	return ok
}

func (d *Service) forget(h string) { _ = os.Remove(d.keptPath(h)) }

// describe fills a report with what the kept sign-in says about itself: who, which plan, until when.
func describe(h string, k kept, rep *pb.LoginReport) {
	if k.Token != "" {
		// setup-token lasts about a year.
		rep.TokenExpiresMs = time.Now().AddDate(1, 0, 0).UnixMilli()
		return
	}
	li := readLoginFile(h, k.File)
	rep.Account, rep.Plan = li.Account, li.Plan
	if !li.Expires.IsZero() {
		rep.TokenExpiresMs = li.Expires.UnixMilli()
	}
}

// Grant is what a run needs from the sign-in kept here: Codex gets only the access token, Grok Build and OpenCode
// the login file, Claude Code its token as a variable.
func (d *Service) Grant(h string) (*pb.LoginGrant, error) {
	k, ok := d.kept(h)
	if !ok {
		return nil, errors.New("no sign-in for " + h + " is kept on this computer")
	}
	switch h {
	case "claude-code":
		return &pb.LoginGrant{Env: map[string]string{"CLAUDE_CODE_OAUTH_TOKEN": k.Token}}, nil
	case "codex":
		li := readLoginFile(h, k.File)
		if li.Access == "" {
			return nil, errors.New("the kept Codex sign-in has no token")
		}
		exp := int64(0)
		if !li.Expires.IsZero() {
			exp = li.Expires.UnixMilli()
		}
		return &pb.LoginGrant{Token: &pb.LoginToken{AccessToken: li.Access, AccountId: li.AccountID, Plan: li.Plan, ExpiresMs: exp}}, nil
	default:
		return &pb.LoginGrant{File: k.File}, nil
	}
}

// checkBox checks a computer's box key against the CA pinned at pairing.
func (d *Service) checkBox(b *pb.BoxKey) error {
	ca, err := d.host.CA()
	if err != nil {
		return err
	}
	return sealbox.Check(ca, b.GetMachine(), b.GetCert(), b.GetKey(), b.GetSig(), time.Now())
}

// OnSeal seals what a run needs for the computer that runs it. It refuses a request the broker CA did not sign for
// this computer and these exact bytes, and a key that is not a paired computer's.
func (d *Service) OnSeal(m *pb.LoginSeal) {
	go func() {
		out := &pb.LoginSealed{Id: m.Id}
		sealed, err := d.seal(m)
		if err != nil {
			out.Error = err.Error()
			d.log.Warn("sign-in not sealed", "harness", m.Harness, "to", m.GetTo().GetMachine(), "err", err)
		}
		out.Sealed = sealed
		ctx, cancel := context.WithTimeout(d.Life(), 30*time.Second)
		defer cancel()
		if _, err := d.host.Call(ctx, &pb.Request{Params: &pb.Request_LoginSealed{LoginSealed: out}}); err != nil {
			d.log.Warn("sealed sign-in not sent", "err", err)
		}
	}()
}

func (d *Service) seal(m *pb.LoginSeal) ([]byte, error) {
	if err := d.host.CheckToken(m.Token, sealbox.SealCall(m.Harness, m.Ref, m.GetTo().GetMachine(), m.GetTo().GetKey())); err != nil {
		return nil, err
	}
	if err := d.checkBox(m.To); err != nil {
		return nil, err
	}
	g, err := d.Grant(m.Harness)
	if err != nil {
		return nil, err
	}
	plain, err := proto.Marshal(g)
	if err != nil {
		return nil, err
	}
	return sealbox.Seal(m.To.Key, sealbox.GrantInfo(m.Harness, m.Ref), plain)
}

// OpenGrant opens the sign-in a lease carries for this computer. ref is the run or turn it was sealed for.
func (d *Service) OpenGrant(l *pb.Lease, harness, ref string) (*pb.LoginGrant, error) {
	plain, err := sealbox.Open(d.host.Box(), sealbox.GrantInfo(harness, ref), l.GetSealed())
	if err != nil {
		return nil, errors.New("the sign-in was not sealed for this computer")
	}
	var g pb.LoginGrant
	if err := proto.Unmarshal(plain, &g); err != nil {
		return nil, err
	}
	return &g, nil
}

// SealForKeeper seals a login file the CLI renewed here for the computer that keeps the sign-in, after checking
// that computer's key.
func (d *Service) SealForKeeper(keeper *pb.BoxKey, harness, file string) ([]byte, error) {
	if err := d.checkBox(keeper); err != nil {
		return nil, err
	}
	return sealbox.Seal(keeper.Key, sealbox.KeepInfo(harness), []byte(file))
}

// OnKeep takes a login file a run elsewhere sent back: the CLI renewed it there, so it is the only valid copy.
func (d *Service) OnKeep(m *pb.LoginKeep) {
	go func() {
		rep := &pb.LoginReport{LoginId: m.Id, Harness: m.Harness, Renewed: true, Done: true}
		defer func() { d.Report(d.Life(), rep) }()
		if err := d.host.CheckToken(m.Token, sealbox.KeepCall(m.Harness, m.Sealed)); err != nil {
			rep.Error = err.Error()
			return
		}
		if !d.Keeps(m.Harness) {
			rep.Error = "no sign-in for " + m.Harness + " is kept on this computer"
			return
		}
		file, err := sealbox.Open(d.host.Box(), sealbox.KeepInfo(m.Harness), m.Sealed)
		if err != nil || len(file) == 0 {
			rep.Error = "the renewed sign-in was not sealed for this computer"
			return
		}
		k := kept{File: string(file)}
		if err := d.keep(m.Harness, k); err != nil {
			rep.Error = err.Error()
			return
		}
		rep.Ok = true
		describe(m.Harness, k, rep)
	}()
}
