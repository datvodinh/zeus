package fleet

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/shared/common"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Cards are the Inbox cards that ask you to approve a computer that wants to join. They are the broker's own, kept
// in machine_approvals apart from every project's approvals, which are on the project's computer.
type Cards struct {
	pool   *pgxpool.Pool
	host   CardsHost
	logger *slog.Logger
}

// CardsHost is what the cards need from the rest of the broker.
type CardsHost interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	MachineView(ctx context.Context, m store.Machine) *pb.Machine
	PushApproval(ap *pb.Approval)
	// SteppedUp says the person confirmed with their passkey a moment ago; approving a computer needs it.
	SteppedUp(ctx context.Context, id who.Identity) bool
	DecideMachine(ctx context.Context, id who.Identity, machine, decision string) error
}

func NewCards(pool *pgxpool.Pool, host CardsHost, logger *slog.Logger) *Cards {
	return &Cards{pool: pool, host: host, logger: logger}
}

var (
	cardIn  = protojson.UnmarshalOptions{DiscardUnknown: true}
	cardOut = protojson.MarshalOptions{}
)

// Request puts "approve this new computer" in the Inbox.
func (c *Cards) Request(ctx context.Context, m store.Machine) {
	now := time.Now()
	ap := &pb.Approval{
		Id: ids.New("ap"), Machine: m.ID, Action: "pair", Detail: m.Name + " (" + m.Os + ", " + m.Role + ")",
		Risk: "medium", Why: "A new computer asked to join with a setup code", Status: "pending", Count: 1,
		CreatedMs: now.UnixMilli(), ExpiresMs: now.Add(15 * time.Minute).UnixMilli(),
		Fingerprint: common.MachineFingerprint(m.PublicKey),
	}
	b, _ := cardOut.Marshal(ap)
	if _, err := c.pool.Exec(ctx, `INSERT INTO machine_approvals (id, machine_id, body, expires_at) VALUES ($1, $2, $3, $4)`,
		ap.Id, m.ID, b, time.UnixMilli(ap.ExpiresMs)); err != nil {
		c.logger.Error("pair card", "machine", m.ID, "err", err)
		return
	}
	c.host.Emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: "ap:" + ap.Id, Kind: "approval.requested", Body: &pb.StreamEvent_ApprovalRequested{ApprovalRequested: &pb.ApprovalRequested{Approval: ap}}})
	go c.host.PushApproval(ap)
	c.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + m.ID, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: c.host.MachineView(ctx, m)}}})
}

// Pending are the cards that wait for you.
func (c *Cards) Pending(ctx context.Context) ([]*pb.Approval, error) {
	rows, err := c.pool.Query(ctx, `SELECT body FROM machine_approvals WHERE status = 'pending' AND expires_at > now() ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	bodies, err := pgx.CollectRows(rows, pgx.RowTo[[]byte])
	if err != nil {
		return nil, err
	}
	out := make([]*pb.Approval, 0, len(bodies))
	for _, b := range bodies {
		ap := &pb.Approval{}
		_ = cardIn.Unmarshal(b, ap)
		out = append(out, ap)
	}
	return out, nil
}

// Resolve decides a card from the Inbox, and the computer with it. mine is false when id is not a pair card.
func (c *Cards) Resolve(ctx context.Context, id who.Identity, res *pb.ApprovalResolve) (mine bool, err error) {
	status := map[string]string{"allow": "allowed", "deny": "denied"}[res.Decision]
	var body []byte
	var current string
	if err := c.pool.QueryRow(ctx, `SELECT body, status FROM machine_approvals WHERE id = $1`, res.Id).Scan(&body, &current); errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	} else if err != nil {
		return true, err
	}
	if status == "" {
		return true, wire.Errf("bad_request", "decision is allow or deny")
	}
	// Checked before the card is decided, so a refused approval stays pending and the apps can step up and send again.
	if status == "allowed" && !c.host.SteppedUp(ctx, id) {
		return true, &wire.Error{Code: "forbidden", Message: "Confirm with your passkey to approve a new computer", Reason: "passkey"}
	}
	ap := &pb.Approval{}
	_ = cardIn.Unmarshal(body, ap)
	if !c.decide(ctx, res.Id, status, id.UserID) {
		return true, wire.Errf("conflict", "already decided")
	}
	// The decision is stored: the computer must follow even when the person's socket closes now.
	ctx = context.WithoutCancel(ctx)
	ap.Status, ap.DecidedBy = status, id.Name
	c.host.Audit(ctx, id.UserID, "approval."+res.Decision, map[string]string{"id": res.Id, "scope": res.Scope, "detail": ap.Detail})
	c.resolved(ctx, ap)
	if err := c.host.DecideMachine(ctx, id, ap.Machine, map[string]string{"allowed": "approve", "denied": "revoke"}[status]); err != nil {
		c.logger.Warn("pair card decided, computer not", "machine", ap.Machine, "err", err)
	}
	return true, nil
}

// Clear resolves the card of a computer decided on Machines, or that stopped waiting.
func (c *Cards) Clear(ctx context.Context, machine, status string) {
	st := map[string]string{"approved": "allowed", "revoked": "denied", "expired": "expired"}[status]
	rows, err := c.pool.Query(ctx, `UPDATE machine_approvals SET status = $2, decided_at = now()
		WHERE machine_id = $1 AND status = 'pending' RETURNING body`, machine, st)
	if err != nil {
		return
	}
	c.finish(ctx, rows, st)
}

// Expire resolves the cards nobody answered in time.
func (c *Cards) Expire(ctx context.Context) {
	rows, err := c.pool.Query(ctx, `UPDATE machine_approvals SET status = 'expired', decided_at = now()
		WHERE status = 'pending' AND expires_at <= now() RETURNING body`)
	if err != nil {
		return
	}
	c.finish(ctx, rows, "expired")
}

func (c *Cards) finish(ctx context.Context, rows pgx.Rows, status string) {
	bodies, err := pgx.CollectRows(rows, pgx.RowTo[[]byte])
	if err != nil {
		return
	}
	for _, b := range bodies {
		ap := &pb.Approval{}
		_ = cardIn.Unmarshal(b, ap)
		ap.Status = status
		c.resolved(ctx, ap)
	}
}

func (c *Cards) decide(ctx context.Context, id, status, by string) bool {
	tag, err := c.pool.Exec(ctx, `UPDATE machine_approvals SET status = $2, decided_by = $3, decided_at = now() WHERE id = $1 AND status = 'pending'`, id, status, by)
	return err == nil && tag.RowsAffected() == 1
}

func (c *Cards) resolved(ctx context.Context, ap *pb.Approval) {
	c.logger.Info("approval decided", "id", ap.Id, "status", ap.Status, "action", ap.Action)
	c.host.Emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: "ap:" + ap.Id, Kind: "approval.resolved", Body: &pb.StreamEvent_ApprovalResolved{ApprovalResolved: &pb.ApprovalResolved{Approval: ap}}})
}
