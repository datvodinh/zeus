package logins

import (
	"context"
	"errors"
	"slices"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/relaytoken"
	"example.com/app/services/internal/common/sealbox"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/db/pgval"
)

// The keeper (ADR 0007, contract section 17): each shared sign-in is kept on one of your own computers, the one its
// sign-in ran on. The broker's row says which computer and what that computer read from the sign-in. A run on
// another computer gets what it needs sealed by the keeper for that computer's box key; the broker asks, carries the
// sealed bytes and cannot open them.

// kept are the harnesses whose subscription sign-in a computer keeps for the others.
var kept = []string{"claude-code", "codex", "grok-build", "opencode"}

// sealWait is one seal on its way: the keeper that was asked, and where its answer goes.
type sealWait struct {
	machine string
	answer  chan *pb.LoginSealed
}

// Shared is the record of a harness's shared sign-in: who keeps it and how it stands.
func (s *Service) Shared(ctx context.Context, h string) (store.SharedLogin, error) {
	return s.q.GetSharedLogin(ctx, h)
}

// Keeper is the computer that keeps a harness's shared sign-in, or "".
func (s *Service) Keeper(ctx context.Context, h string) string {
	row, err := s.Shared(ctx, h)
	if err != nil {
		return ""
	}
	return row.MachineID
}

// keeperFor is where a sign-in runs and is kept, among the connected computers that have the CLI: the one that keeps
// it now, else one that hosts a project, else one paired to run coordinators, else the most recently connected.
func (s *Service) keeperFor(ctx context.Context, h string) *computers.Machine {
	now := s.Keeper(ctx, h)
	var best *computers.Machine
	bestRank := -1
	ds := s.online.All()
	slices.SortStableFunc(ds, func(a, b *computers.Machine) int { return b.Connected.Compare(a.Connected) })
	for _, d := range ds {
		m, err := s.q.GetMachine(ctx, d.ID)
		if err != nil || m.Status != "approved" || d.Box == nil || !s.host.HasCLI(m, h) {
			continue
		}
		rank := 0
		switch {
		case d.ID == now:
			rank = 3
		case s.host.Hosts(ctx, d.ID) > 0:
			rank = 2
		case m.Role == computers.RoleCoordinator:
			rank = 1
		}
		if rank > bestRank {
			best, bestRank = d, rank
		}
	}
	return best
}

// keptBy records that a computer keeps the sign-in now. A computer that kept it before is told to forget its copy.
func (s *Service) keptBy(ctx context.Context, d *computers.Machine, h string, l *pb.LoginReport) error {
	prev := s.Keeper(ctx, h)
	exp := pgval.Tsz(time.UnixMilli(l.TokenExpiresMs))
	exp.Valid = l.TokenExpiresMs > 0
	if err := s.q.PutSharedLogin(ctx, store.PutSharedLoginParams{Harness: h, MachineID: d.ID, Account: l.Account, Plan: l.Plan, ExpiresAt: exp}); err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.pendingToken, h)
	s.mu.Unlock()
	if prev != "" && prev != d.ID {
		s.forget(ctx, prev, h)
	}
	s.pushLoginUpdated(ctx, h, false)
	return nil
}

func (s *Service) forget(ctx context.Context, machine, h string) {
	if d := s.online.Get(machine); d != nil {
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_LoginUpdated{LoginUpdated: &pb.LoginUpdated{Id: loginID(h), Harness: h, Forget: true}}})
	}
}

// seal asks the keeper to seal what a run needs for one computer's key and waits for the sealed bytes.
func (s *Service) seal(ctx context.Context, keeper *computers.Machine, h, ref string, to *pb.BoxKey) ([]byte, error) {
	id := ids.New("ls")
	m := &pb.LoginSeal{Id: id, Harness: h, Ref: ref, To: to}
	token, err := s.signer.RelayToken(relaytoken.Claims{
		ID: id, User: "broker", Machine: keeper.ID, Sum: relaytoken.Sum(sealbox.SealCall(h, ref, to.Machine, to.Key)),
		ExpMs: time.Now().Add(relaytoken.Life).UnixMilli(),
	})
	if err != nil {
		return nil, err
	}
	m.Token = token
	w := sealWait{machine: keeper.ID, answer: make(chan *pb.LoginSealed, 1)}
	s.mu.Lock()
	if s.sealing == nil {
		s.sealing = map[string]sealWait{}
	}
	s.sealing[id] = w
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.sealing, id)
		s.mu.Unlock()
	}()
	if err := keeper.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_LoginSeal{LoginSeal: m}}); err != nil {
		return nil, err
	}
	t := time.NewTimer(s.cfg.SealWait)
	defer t.Stop()
	select {
	case r := <-w.answer:
		if r.Error != "" || len(r.Sealed) == 0 {
			return nil, errors.New("the computer that keeps the sign-in refused: " + r.Error)
		}
		return r.Sealed, nil
	case <-t.C:
		return nil, errors.New("the computer that keeps the sign-in did not answer")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Sealed takes a keeper's answer. Only the computer that was asked may answer.
func (s *Service) Sealed(d *computers.Machine, r *pb.LoginSealed) error {
	s.mu.Lock()
	w, ok := s.sealing[r.Id]
	s.mu.Unlock()
	if !ok || w.machine != d.ID {
		return wire.Errf("forbidden", "nobody asked this computer for that")
	}
	select {
	case w.answer <- r:
	default:
	}
	return nil
}

// Lease adds a shared sign-in to a lease for the computer d, sealed for it by the keeper: Codex gets only the access
// token, Grok Build and OpenCode (on ChatGPT) the login file, Claude Code its token. ref is the run or coordinator
// turn it is for. It reports whether the lease got one. With the keeper off, the lease says so (away) and carries
// none.
func (s *Service) Lease(ctx context.Context, d *computers.Machine, h, model, ref string, l *pb.Lease) bool {
	if !slices.Contains(kept, h) || l.Login == "api_key" {
		return false
	}
	if h == "opencode" && s.host.Provider(h, model) != "openai" {
		return false
	}
	s.placePending(ctx, h)
	row, err := s.Shared(ctx, h)
	if err != nil {
		return false
	}
	l.LoginId = loginID(h)
	if row.State == "expired" {
		// No sign-in: the computer runs on its own if it has one, else the run waits on this sign-in's item.
		return false
	}
	keeper := s.online.Get(row.MachineID)
	if keeper == nil || keeper.Box == nil {
		l.Away = cmpStr(s.host.MachineName(ctx, row.MachineID), "The computer that keeps it")
		return false
	}
	if d.Box == nil {
		s.logger.Warn("this computer has no box key; update its daemon", "machine", d.ID)
		return false
	}
	sealed, err := s.seal(ctx, keeper, h, ref, d.Box)
	if err != nil {
		s.logger.Warn("shared sign-in not sealed", "harness", h, "for", d.ID, "err", err)
		return false
	}
	l.Sealed, l.Keeper = sealed, keeper.Box
	return true
}

// MachineOnline: a computer that keeps sign-ins is back, so runs waiting for them go on; a computer that holds a
// copy it should not (signed out, or kept elsewhere now, while it was off) drops it; a renewed file that waited for
// it is passed on; and a token pasted before any computer was here finds its keeper.
func (s *Service) MachineOnline(ctx context.Context, d *computers.Machine) {
	for _, h := range kept {
		s.placePending(ctx, h)
		row, err := s.Shared(ctx, h)
		if err != nil || row.MachineID != d.ID {
			_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_LoginUpdated{LoginUpdated: &pb.LoginUpdated{Id: loginID(h), Harness: h, Forget: true}}})
			continue
		}
		if len(row.Pending) > 0 {
			s.pushKeep(ctx, d, h, row.Pending)
		}
		s.pushLoginUpdated(ctx, h, false)
		s.loginChanged(ctx, h)
	}
}

// MachineGone: the sign-ins a computer keeps cannot reach your other computers while it is off.
func (s *Service) MachineGone(ctx context.Context, machine string) {
	rows, _ := s.q.ListSharedLoginsKeptBy(ctx, machine)
	for _, row := range rows {
		s.loginChanged(ctx, row.Harness)
	}
}

// MachineRemoved: the sign-ins a removed computer kept are gone with it.
func (s *Service) MachineRemoved(ctx context.Context, machine string) {
	rows, _ := s.q.ListSharedLoginsKeptBy(ctx, machine)
	for _, row := range rows {
		_ = s.q.SetSharedLoginState(ctx, store.SetSharedLoginStateParams{Harness: row.Harness, State: "expired", Hint: "The computer that kept it was removed. Sign in again."})
		s.host.Audit(ctx, machine, "login.expired", map[string]string{"harness": row.Harness, "why": "keeper removed"})
		s.loginChanged(ctx, row.Harness)
		s.raiseLoginRequired(ctx, row.Harness)
	}
}

func (s *Service) pushKeep(ctx context.Context, keeper *computers.Machine, h string, sealed []byte) {
	id := ids.New("lk")
	token, err := s.signer.RelayToken(relaytoken.Claims{
		ID: id, User: "broker", Machine: keeper.ID, Sum: relaytoken.Sum(sealbox.KeepCall(h, sealed)), ExpMs: time.Now().Add(relaytoken.Life).UnixMilli(),
	})
	if err != nil {
		// Without a token the keeper would refuse it: nothing is sent.
		return
	}
	_ = keeper.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_LoginKeep{LoginKeep: &pb.LoginKeep{Id: loginID(h), Harness: h, Sealed: sealed, Token: token}}})
}

// KeepToken has a computer keep a token you pasted (Claude's setup-token). It passes through here once and is not
// stored. With no computer to keep it yet (the token is pasted before the first one is paired), it waits in memory
// until one connects.
func (s *Service) KeepToken(ctx context.Context, h, token string) error {
	s.mu.Lock()
	if s.pendingToken == nil {
		s.pendingToken = map[string]string{}
	}
	s.pendingToken[h] = token
	s.mu.Unlock()
	s.placePending(ctx, h)
	s.loginChanged(ctx, h)
	return nil
}

// placePending hands a waiting token to a computer that can keep it and waits a moment for it to say so.
func (s *Service) placePending(ctx context.Context, h string) {
	s.mu.Lock()
	token := s.pendingToken[h]
	s.mu.Unlock()
	if token == "" {
		return
	}
	d := s.keeperFor(ctx, h)
	if d == nil {
		return
	}
	s.mu.Lock()
	if s.pendingToken[h] != token {
		s.mu.Unlock()
		return
	}
	if s.signins == nil {
		s.signins = map[string]*signinRun{}
	}
	id := loginID(h)
	if cur := s.signins[id]; cur != nil && cur.method == "token" {
		done := cur.done
		s.mu.Unlock()
		waitDone(ctx, done)
		return
	}
	run := &signinRun{machine: d.ID, method: "token", done: make(chan struct{})}
	s.signins[id] = run
	s.mu.Unlock()
	if err := d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_LoginRun{LoginRun: &pb.LoginRun{Id: id, Harness: h, Method: "token", Code: token}}}); err != nil {
		s.mu.Lock()
		if s.signins[id] == run {
			delete(s.signins, id)
		}
		s.mu.Unlock()
		return
	}
	waitDone(ctx, run.done)
}

func waitDone(ctx context.Context, done <-chan struct{}) {
	t := time.NewTimer(10 * time.Second)
	defer t.Stop()
	select {
	case <-done:
	case <-t.C:
	case <-ctx.Done():
	}
}

// HasPending says a pasted token waits for a computer to keep it.
func (s *Service) hasPending(h string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pendingToken[h] != ""
}

// Credentials lists the Claude subscription among your credentials, as the apps know it: where it is kept, never
// its value.
func (s *Service) Credentials(ctx context.Context) []*pb.CredentialInfo {
	row, err := s.Shared(ctx, "claude-code")
	switch {
	case err == nil:
		return []*pb.CredentialInfo{{Kind: "claude_token", Name: "claude", Provider: "anthropic", ExpiresMs: pgval.Ms(row.ExpiresAt), UpdatedMs: pgval.Ms(row.RenewedAt), Machines: []string{}, Agents: []string{}, LeaseS: 3600}}
	case s.hasPending("claude-code"):
		return []*pb.CredentialInfo{{Kind: "claude_token", Name: "claude", Provider: "anthropic", UpdatedMs: time.Now().UnixMilli(), Machines: []string{}, Agents: []string{}, LeaseS: 3600}}
	}
	return nil
}
