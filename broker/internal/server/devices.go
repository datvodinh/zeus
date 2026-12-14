package server

import (
	"context"
	"errors"
	"strings"
	"time"

	"example.com/app/broker/pkg/auth"
	"example.com/app/broker/pkg/push"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// topicOK says the topic is the bundle id of an app this broker serves.
func (s *Server) topicOK(topic string) bool {
	for _, id := range s.cfg.AppIDs {
		if i := strings.IndexByte(id, '.'); i > 0 && id[i+1:] == topic {
			return true
		}
	}
	return false
}

func (s *Server) registerDevice(ctx context.Context, who auth.Identity, d *pb.DeviceRegister) error {
	tok := strings.TrimSpace(d.Token)
	if tok == "" || len(tok) > 200 {
		return errors.New("that device token is not valid")
	}
	if d.Platform != "ios" && d.Platform != "macos" {
		return errors.New("platform is ios or macos")
	}
	if !s.topicOK(d.Topic) {
		return errors.New("this broker doesn't serve that app")
	}
	return s.q.UpsertDevice(ctx, store.UpsertDeviceParams{
		Token: tok, UserID: who.UserID, SessionHash: who.Session, Platform: d.Platform, Topic: d.Topic, Sandbox: d.Sandbox,
	})
}

var actionWord = map[string]string{ //nolint:gosec // G101: words for the screen, not credentials
	"shell": "Run a command", "file_write": "Write a file", "file_read": "Read a file", "network": "Reach the network",
	"cu_action": "Act on the screen", "capability": "Use a capability", "push": "Push", "push_branch": "Push a branch",
	"spend": "Spend", "schedule": "New schedule", "login": "Sign in", "pair": "Add a machine", "secret": "Use a credential",
	"peer_message": "Message", "cu_action:send": "Send on a screen", "cu_action:buy": "Buy on a screen",
	"cu_action:delete": "Delete on a screen",
}

// quickAction says a push may carry Allow and Deny: never credentials, schedules, machines or nodes.
func quickAction(ap *pb.Approval) bool {
	switch ap.Action {
	case "schedule", "pair", "secret", "push_branch", "login", "peer_message":
		return false
	}
	return ap.Action != "capability" || ap.NodeName == ""
}

// inQuiet says now falls in quiet hours ("22:00-07:00") in the owner's time zone.
func inQuiet(st *pb.Settings, now time.Time) bool {
	from, to, ok := strings.Cut(st.QuietHours, "-")
	if !ok {
		return false
	}
	loc, err := time.LoadLocation(st.TimeZone)
	if err != nil {
		loc = time.UTC
	}
	t := now.In(loc)
	m := t.Hour()*60 + t.Minute()
	parse := func(s string) int {
		h, mm, _ := strings.Cut(strings.TrimSpace(s), ":")
		var a, b int
		for _, c := range h {
			a = a*10 + int(c-'0')
		}
		for _, c := range mm {
			b = b*10 + int(c-'0')
		}
		return a*60 + b
	}
	f, e := parse(from), parse(to)
	if f <= e {
		return m >= f && m < e
	}
	return m >= f || m < e
}

// pushApproval tells the apps an approval is waiting. The payload carries the approval id, the project and a short
// title; never the command, arguments or a credential.
func (s *Server) pushApproval(ap *pb.Approval) {
	if s.apns == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	st := s.settings(ctx)
	if !st.ApprovalsOnPhone {
		return
	}
	devs, err := s.q.ListDevices(ctx)
	if err != nil || len(devs) == 0 {
		return
	}
	title := ap.ProjectName
	if title == "" {
		title = "Inbox"
	}
	word := actionWord[ap.Action]
	if word == "" {
		word = "Approval"
	}
	body := word
	if ap.Action == "peer_message" && ap.FromTitle != "" {
		body = "Message from " + ap.FromTitle
	} else if ap.ThreadTitle != "" {
		body = word + " · " + ap.ThreadTitle
	}
	category := "approval.open"
	if quickAction(ap) {
		category = "approval"
	}
	level := "time-sensitive"
	aps := map[string]any{
		"alert":    map[string]string{"title": title, "body": body},
		"category": category, "thread-id": ap.Project,
	}
	if inQuiet(st, time.Now()) {
		level = "passive"
	} else {
		aps["sound"] = "default"
	}
	aps["interruption-level"] = level
	if pending, err := s.cards.Pending(ctx); err == nil {
		aps["badge"] = len(pending)
	}
	payload := map[string]any{"aps": aps, "approval": ap.Id, "project": ap.Project}
	for _, d := range devs {
		err := s.apns.Send(ctx, push.Message{Token: d.Token, Topic: d.Topic, Sandbox: d.Sandbox, CollapseID: ap.Id, Payload: payload})
		if errors.Is(err, push.ErrGone) {
			_ = s.q.DropDevice(ctx, d.Token)
		} else if err != nil {
			s.logger.Warn("push", "err", err)
		}
	}
}

// pushQuestion tells the native apps a question waits: the payload names the project and thread, never the question.
func (s *Server) pushQuestion(q *pb.Question) {
	if s.apns == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	st := s.settings(ctx)
	if !st.ApprovalsOnPhone {
		return
	}
	devs, err := s.q.ListDevices(ctx)
	if err != nil || len(devs) == 0 {
		return
	}
	title := q.ProjectName
	if title == "" {
		title = "Inbox"
	}
	body := "Question"
	if q.ThreadTitle != "" {
		body = "Question · " + q.ThreadTitle
	}
	aps := map[string]any{"alert": map[string]string{"title": title, "body": body}, "category": "question", "thread-id": q.Project}
	if inQuiet(st, time.Now()) {
		aps["interruption-level"] = "passive"
	} else {
		aps["interruption-level"], aps["sound"] = "time-sensitive", "default"
	}
	payload := map[string]any{"aps": aps, "question": q.Id, "project": q.Project}
	for _, d := range devs {
		err := s.apns.Send(ctx, push.Message{Token: d.Token, Topic: d.Topic, Sandbox: d.Sandbox, CollapseID: q.Id, Payload: payload})
		if errors.Is(err, push.ErrGone) {
			_ = s.q.DropDevice(ctx, d.Token)
		} else if err != nil {
			s.logger.Warn("push", "err", err)
		}
	}
}
