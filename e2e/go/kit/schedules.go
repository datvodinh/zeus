package kit

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

func SetSchedule(t *testing.T, app *stack.App, sc *pb.Schedule) *pb.Schedule {
	t.Helper()
	return app.Do(&pb.Request_ScheduleSet{ScheduleSet: &pb.ScheduleSet{Schedule: sc}}).GetSchedule()
}

func ActSchedule(app *stack.App, id, action string) (*pb.Response, error) {
	return app.Try(&pb.Request_ScheduleAct{ScheduleAct: &pb.ScheduleAct{Id: id, Action: action}})
}

func ScheduleRuns(app *stack.App, id string) []*pb.ScheduleRun {
	return app.Do(&pb.Request_ScheduleRuns{ScheduleRuns: &pb.ScheduleRuns{Id: id}}).GetScheduleHistory().GetRuns()
}

// waitRuns waits until the schedule's history has runs whose states (newest first) satisfy f.
func WaitRuns(t *testing.T, app *stack.App, id, what string, f func([]*pb.ScheduleRun) bool) []*pb.ScheduleRun {
	t.Helper()
	var runs []*pb.ScheduleRun
	stack.Eventually(t, 60*time.Second, what, func() bool {
		runs = ScheduleRuns(app, id)
		return f(runs)
	})
	return runs
}

func ChatSays(t *testing.T, app *stack.App, project, text string) *pb.ChatMessage {
	t.Helper()
	return app.Wait("chat:"+project, 60*time.Second, "chat says "+text, func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && strings.Contains(m.Text, text)
	}).GetChatMessage()
}
