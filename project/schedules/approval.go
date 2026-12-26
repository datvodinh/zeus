package schedules

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"example.com/app/project/policy"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// needsYou says what of a schedule the coordinator made or changed needs a person's allow: a script and what it runs,
// or the connections it names. Empty when nothing does, or a person allowed it as it is now.
func needsYou(old, sc *pb.Schedule) string {
	if sc.Kind != "script" && len(sc.Secrets) == 0 {
		return ""
	}
	if old != nil && old.State != "pending_approval" && policy.SavedByPerson(old.ApprovedBy) && old.Kind == sc.Kind && old.Run == sc.Run &&
		old.Goal == sc.Goal && old.Runtime == sc.Runtime && old.Machine == sc.Machine && slices.Equal(old.Commands, sc.Commands) &&
		slices.Equal(old.Secrets, sc.Secrets) && slices.Equal(old.Egress, sc.Egress) {
		return ""
	}
	var parts []string
	if sc.Kind == "script" {
		where := sc.Runtime
		if where == "" {
			where = "sandbox"
		}
		parts = append(parts, fmt.Sprintf("runs %q (%s)", sc.Run, where))
	}
	if len(sc.Secrets) > 0 {
		parts = append(parts, "uses the connections "+strings.Join(sc.Secrets, ", "))
	}
	return strings.Join(parts, " and ")
}

// Asking is what a person is asked to allow of a schedule that waits for them. A decision counts only while the
// schedule still says the same, so one made on the card of an older version leaves it to the newer card.
func Asking(sc *pb.Schedule) string {
	what := needsYou(nil, sc)
	if what == "" {
		what = fmt.Sprintf("runs an agent for %q", sc.Goal)
	}
	return fmt.Sprintf("Schedule %q, %s: %s", sc.Name, sc.Label, what)
}

// allowed says that a schedule may run what it runs now: it is active, that needs no person's allow or has it, or it is
// what a person allowed as they had it run now (Asking).
func allowed(sc *pb.Schedule, now string) bool {
	return sc.State == "active" || sc.State != "pending_approval" && (needsYou(sc, sc) == "" || now == Asking(sc))
}

// ConnectorsApproved says a schedule's connections reach its runs: a person saved it naming them (D17). One the
// coordinator or a file named waits until you save the schedule in the app.
func ConnectorsApproved(sc *pb.Schedule) bool { return policy.SavedByPerson(sc.ApprovedBy) }

// Decided activates or keeps a pending schedule after its Inbox item, which asked to allow what asked says, is decided.
func (s *Service) Decided(ctx context.Context, pattern, status, by, asked string) {
	id := strings.TrimPrefix(pattern, "schedule:")
	row, err := s.q.GetSchedule(ctx, id)
	if err != nil {
		return
	}
	sc := Of(row)
	if sc.State != "pending_approval" || asked != Asking(sc) {
		return
	}
	trig, err := triggerOf(sc)
	if err != nil {
		return
	}
	if status == "allowed" {
		sc.State, sc.ApprovedBy = "active", by
	} else {
		sc.State = "paused"
	}
	_ = s.putSchedule(ctx, sc, trig, time.Now())
	s.mirrorNow(ctx, sc.Project)
	s.scheduleChanged(ctx, map[bool]string{true: "schedule.updated", false: "schedule.paused"}[status == "allowed"], sc)
	if status == "allowed" {
		s.host.Emit(ctx, eventlog.ChatStream(sc.Project), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: fmt.Sprintf("Schedule %q is on, %s", sc.Name, sc.Label)}}})
	}
}
