package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
)

// BriefTick posts each project's daily brief (Settings › Approvals › Daily brief) at most once a day, in the hour
// after its time in your time zone. It says what is working, what needs you, what finished, and the topics you picked.
// A brief that would say what the project's last one said is not posted: no news, no brief.
func (s *Coordinator) BriefTick(ctx context.Context) {
	st := s.host.Settings(ctx)
	if st.BriefTime == "" {
		return
	}
	loc, err := time.LoadLocation(st.TimeZone)
	if err != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)
	at, err := time.ParseInLocation("2006-01-02 15:04", now.Format("2006-01-02")+" "+st.BriefTime, loc)
	if err != nil || now.Before(at) || now.Sub(at) >= time.Hour {
		return
	}
	day := now.Format("2006-01-02")
	projects, err := s.q.ListProjects(ctx)
	if err != nil {
		return
	}
	for _, p := range projects {
		key := "brief.last." + p.ID
		if b, err := s.q.GetSetting(ctx, key); err == nil && string(b) == `"`+day+`"` {
			continue
		}
		_ = s.q.PutSetting(ctx, store.PutSettingParams{Key: key, Value: []byte(`"` + day + `"`)})
		b := s.composeBrief(ctx, p.ID, st.BriefTopics, at.Add(-24*time.Hour))
		words, saidKey := briefWords(b), "brief.said."+p.ID
		var prev string
		if v, err := s.q.GetSetting(ctx, saidKey); err == nil && json.Unmarshal(v, &prev) == nil && prev == words {
			continue
		}
		said, _ := json.Marshal(words)
		_ = s.q.PutSetting(ctx, store.PutSettingParams{Key: saidKey, Value: said})
		s.host.Emit(ctx, eventlog.ChatStream(p.ID), &pb.StreamEvent{Id: "brief:" + day, Kind: "brief.posted", Body: &pb.StreamEvent_BriefPosted{BriefPosted: b}})
	}
}

// briefWords is what a brief says, to tell a new one from a repeat.
func briefWords(b *pb.BriefPosted) string {
	lines := make([]string, 0, len(b.Items))
	for _, it := range b.Items {
		lines = append(lines, it.State+": "+it.Text)
	}
	return strings.Join(lines, "\n")
}

func (s *Coordinator) composeBrief(ctx context.Context, project string, topics []string, since time.Time) *pb.BriefPosted {
	var items []*pb.ChecklistStep
	add := func(state, format string, a ...any) {
		items = append(items, &pb.ChecklistStep{Text: fmt.Sprintf(format, a...), State: state})
	}
	if slices.Contains(topics, "threads") {
		threads, _ := s.q.ListThreads(ctx, store.ListThreadsParams{ProjectID: project})
		working := 0
		for _, t := range threads {
			switch t.State {
			case "needs_you", "paused", "failed":
				add("now", "%s · %s", t.Title, map[string]string{"needs_you": "needs you", "paused": "paused", "failed": "failed"}[t.State])
			case "working":
				working++
			case "done", "review_ready":
				if t.UpdatedAt.Valid && t.UpdatedAt.Time.After(since) {
					add("done", "%s · %s", t.Title, map[string]string{"done": "done", "review_ready": "ready for review"}[t.State])
				}
			}
		}
		if working > 0 {
			add("todo", "%s working", plural(working, "thread"))
		}
	}
	if slices.Contains(topics, "approvals") {
		n := 0
		if aps, err := s.Inbox.Pending(ctx); err == nil {
			for _, a := range aps {
				if a.Project == project {
					n++
				}
			}
		}
		if n > 0 {
			add("now", "%s waiting in the Inbox", plural(n, "approval"))
		}
	}
	if slices.Contains(topics, "usage") {
		if us, err := s.host.Usages(ctx); err == nil {
			for _, u := range us {
				if !strings.HasSuffix(u.Login, ":subscription") {
					continue
				}
				add("todo", "%s · %d%% of the %s limit", loginWord(u.Login), int(u.Utilization*100+0.5), windowWord(u.Window))
			}
		}
	}
	if slices.Contains(topics, "schedules") {
		rows, _ := s.q.ListSchedules(ctx, project)
		for _, r := range rows {
			var sc pb.Schedule
			if jsonIn.Unmarshal(r.Body, &sc) != nil {
				continue
			}
			runs, _ := s.q.ListScheduleRuns(ctx, r.ID)
			var ok, failed int
			for _, x := range runs {
				if !x.ForAt.Valid || x.ForAt.Time.Before(since) {
					continue
				}
				switch x.State {
				case "succeeded":
					ok++
				case "failed", "timed_out":
					failed++
				}
			}
			switch {
			case failed > 0:
				add("now", "%s failed %s", sc.Name, plural(failed, "time"))
			case ok > 0:
				add("done", "%s ran %s", sc.Name, plural(ok, "time"))
			}
		}
	}
	if len(items) == 0 {
		add("done", "Nothing needs you")
	}
	return &pb.BriefPosted{Text: "Daily brief", Items: items}
}

func loginWord(login string) string {
	switch harnessOfLogin(login) {
	case "claude-code", "computer-use":
		return "Claude subscription"
	case "codex":
		return "ChatGPT"
	}
	return harnessOfLogin(login)
}

func windowWord(w string) string {
	if w == "7d" || w == "week" {
		return "weekly"
	}
	return "5-hour"
}
