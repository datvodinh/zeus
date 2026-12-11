package fleet

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// codeView is a setup code as the fleet stream carries it: its id, how far its pairing got and the computer that
// joined with it, never the code or the commands that hold it.
func codeView(sc store.SetupCode, m *store.Machine) *pb.SetupCode {
	v := &pb.SetupCode{Id: pgval.Text(sc.ID), State: sc.State, Failure: sc.Failure, ExpiresMs: pgval.Ms(sc.ExpiresAt), Machine: pgval.Text(sc.MachineID)}
	if m != nil {
		v.MachineName, v.Os, v.Arch = m.Name, m.Os, m.Arch
	}
	return v
}

func emitCode(ctx context.Context, emit func(context.Context, string, *pb.StreamEvent) *pb.StreamEvent, v *pb.SetupCode) {
	emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "setup:" + v.Id, Kind: "setup_code.updated", Body: &pb.StreamEvent_SetupCode{SetupCode: &pb.SetupCodeChanged{Code: v}}})
}

// move records a step of the pairing on its setup code and tells the apps. A step that does not apply (the pairing
// is past it, or ended) changes nothing; one that raced another is tried again on what the other left.
func (s *Pairing) move(ctx context.Context, id string, to pairState, machine string) {
	if id == "" {
		return
	}
	for range 3 {
		sc, err := s.q.GetSetupCode(ctx, pgval.PText(id))
		if err != nil {
			return
		}
		next, ok := advance(pairState{State: sc.State, Failure: sc.Failure}, to)
		if !ok {
			return
		}
		mid := sc.MachineID
		if machine != "" {
			mid = pgval.PText(machine)
		}
		row, err := s.q.MoveSetupCode(ctx, store.MoveSetupCodeParams{State: next.State, Failure: next.Failure, MachineID: mid, ID: sc.ID, Was: sc.State})
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return
		}
		var m *store.Machine
		if row.MachineID.Valid {
			if got, err := s.q.GetMachine(ctx, row.MachineID.String); err == nil {
				m = &got
			}
		}
		emitCode(ctx, s.host.Emit, codeView(row, m))
		return
	}
}

// tried is a code that could not be redeemed: tried again after its pairing failed, it says it was used.
func (s *Pairing) tried(ctx context.Context, hash []byte) {
	sc, err := s.q.GetSetupCodeByHash(ctx, hash)
	if err != nil || !sc.UsedAt.Valid || !sc.ID.Valid {
		return
	}
	s.move(ctx, sc.ID.String, pairState{State: stateFailed, Failure: failCodeUsed}, "")
}

// The steps of ending a pairing, in order.
const (
	endComputer = "end the computer's pairing"
	failCode    = "fail the code"
)

// endingOrder ends the computer's pairing before the code tells the apps it failed, so an app that saw the pairing
// end can never approve the computer.
var endingOrder = [...]string{endComputer, failCode}

// fail ends a pairing with a failure while its socket is still open. One that ends the computer's pairing goes
// through ended, unless a newer pairing of the computer holds it (self is this socket's hold).
func (s *Pairing) fail(ctx context.Context, code string, m store.Machine, self any, failure string) {
	if !endsTheComputer(failure) {
		s.move(ctx, code, pairState{State: stateFailed, Failure: failure}, "")
		return
	}
	if h, ok := s.holders.Load(m.ID); !ok || h != self {
		m = store.Machine{}
	}
	s.ended(ctx, code, m, failure)
}

// ended closes a pairing that stopped before you approved the computer: the code says why, the computer is never
// offered for approval again (it pairs again with a new code) and its Inbox card is resolved.
func (s *Pairing) ended(ctx context.Context, code string, m store.Machine, failure string) {
	for _, step := range endingOrder {
		switch step {
		case endComputer:
			s.endComputer(ctx, m)
		case failCode:
			if code != "" {
				s.move(ctx, code, pairState{State: stateFailed, Failure: failure}, m.ID)
			}
		}
	}
}

// endComputer marks a computer still waiting for you as expired, resolves its Inbox card and tells the apps.
func (s *Pairing) endComputer(ctx context.Context, m store.Machine) {
	if m.ID == "" {
		return
	}
	if cur, err := s.q.GetMachine(ctx, m.ID); err != nil || afterPairingEnded(cur.Status) == cur.Status {
		return
	}
	row, err := s.q.EndMachinePairing(ctx, m.ID)
	if err != nil {
		return
	}
	s.host.ClearPairing(ctx, m.ID, machineExpired)
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + m.ID, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.host.MachineView(ctx, row)}}})
}

// Online marks the pairing of a computer that just connected for the first time after its approval as done.
func (s *Pairing) Online(ctx context.Context, machine string) {
	sc, err := s.q.SetupCodeOfMachine(ctx, pgval.PText(machine))
	if err != nil || sc.State != stateApproved {
		return
	}
	s.move(ctx, sc.ID.String, pairState{State: stateOnline}, "")
}

// ExpireCodes ends the pairing of every code that ran out before a computer used it.
func (s *Pairing) ExpireCodes(ctx context.Context) {
	rows, err := s.q.ExpiredSetupCodes(ctx)
	if err != nil {
		return
	}
	for _, sc := range rows {
		s.move(ctx, sc.ID.String, pairState{State: stateFailed, Failure: failCodeExpired}, "")
	}
}
