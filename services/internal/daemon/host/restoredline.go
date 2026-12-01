package host

import (
	"context"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/eventlog"
	"example.com/app/services/internal/project/side"
)

// restoredLine says in a project's chat which backup it was restored from, so that what was said after that backup
// is not looked for. The time is the broker's word for when it took the backup.
func (s *Service) restoredLine(ctx context.Context, sd *side.Side, project string, made time.Time) {
	loc, err := time.LoadLocation(sd.Settings(ctx).TimeZone)
	if err != nil {
		loc = time.UTC
	}
	text := "Restored from the backup of " + backupTime(made.In(loc), time.Now().In(loc))
	sd.Emit(ctx, eventlog.ChatStream(project), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: text}}})
}

// backupTime writes when a backup was made as the Backup page does: the time alone today, "Yesterday 15:00" the day
// before, the day and the time earlier.
func backupTime(at, now time.Time) string {
	day := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()) }
	switch days := int(day(now).Sub(day(at)).Hours()+12) / 24; {
	case days <= 0:
		return at.Format("15:04")
	case days == 1:
		return "Yesterday " + at.Format("15:04")
	case at.Year() == now.Year():
		return at.Format("2 Jan 15:04")
	}
	return at.Format("2 Jan 2006 15:04")
}
