package sessions

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/db/pgval"
	"example.com/app/services/internal/project/threads"
)

// spawn starts a sub-thread of the caller; it reports back once when it finishes.
func (s *Service) spawn(ctx context.Context, parent store.Thread, args map[string]any) (string, error) {
	str := func(k string) string { v, _ := args[k].(string); return strings.TrimSpace(v) }
	goal := str("goal")
	if goal == "" {
		return "", bad("goal is empty")
	}
	if depth := len(s.ancestors(ctx, parent)) + 1; depth >= maxSpawnDepth {
		return "", &wire.Error{
			Code: "forbidden", Reason: "depth", Counts: map[string]int32{"depth": int32(depth), "limit": maxSpawnDepth},
			Message: fmt.Sprintf("threads you start can start threads at most %d deep; do this part yourself", maxSpawnDepth),
		}
	}
	if n, _ := s.q.CountOpenStarted(ctx, pgval.PText(parent.ID)); n >= maxStarted {
		return "", &wire.Error{
			Code: "forbidden", Reason: "per_thread", Counts: map[string]int32{"open": n, "limit": maxStarted},
			Message: fmt.Sprintf("you already have %d open threads you started; wait for one or do this part yourself", n),
		}
	}
	needs := &pb.Needs{}
	if n, ok := args["needs"]; ok {
		b, _ := json.Marshal(n)
		_ = jsonIn.Unmarshal(b, needs)
	}
	pn := threads.NeedsFromJSON(parent.Needs)
	if needs.Env == "" {
		needs.Env = pn.Env
	}
	if needs.Env != pn.Env {
		return "", wire.Errf("forbidden", "a %s thread may not start work in %s", pn.Env, needs.Env)
	}
	if needs.Repo == "" {
		needs.Repo = pn.Repo
	}
	title := str("title")
	if title == "" {
		title = titleOf(goal)
	}
	full := goal
	if str("context") == "fork" {
		full += s.contextFrom(ctx, parent, "the thread that started this one")
	}
	visible := true
	if v, ok := args["visible"].(bool); ok {
		visible = v
	}
	th, err := s.hub.Start(ctx, threads.StartArgs{
		Project: parent.ProjectID, Parent: parent.ID, Title: title, Goal: full, Needs: needs,
		Harness: str("harness"), Model: str("model"), Hidden: !visible,
	})
	if err != nil {
		return "", err
	}
	s.host.Wake(ctx, parent.ProjectID, "thread.spawned", s.host.Envelope("thread.spawned", th.Id, "thread", "relay", parent.Title, "started thread "+th.Title))
	b, _ := json.Marshal(map[string]string{"session_id": th.Id, "status": "queued"})
	return string(b), nil
}

// Spawn is New Thread in a thread's menu: an ordinary thread whose brief carries the source thread's goal and
// latest summary. It has no parent, so nothing reports back and no limit applies.
func (s *Service) Spawn(ctx context.Context, who string, ts *pb.ThreadSpawn) (string, error) {
	goal := strings.TrimSpace(ts.Goal)
	if ts.FromThread == "" {
		return s.startIn(ctx, who, ts, goal)
	}
	from, err := s.q.GetThread(ctx, ts.FromThread)
	if err != nil {
		return "", wire.Errf("not_found", "no such thread")
	}
	if goal == "" {
		return "", bad("say what the new thread should do")
	}
	title := strings.TrimSpace(ts.Title)
	if title == "" {
		title = titleOf(goal)
	}
	th, err := s.hub.Start(ctx, threads.StartArgs{Project: from.ProjectID, Title: title, Goal: goal + s.contextFrom(ctx, from, "the thread this one was started from"), Needs: ts.Needs})
	if err != nil {
		return "", err
	}
	s.host.Audit(ctx, who, "thread.spawn", map[string]string{"thread": th.Id, "from": from.ID})
	s.host.Wake(ctx, from.ProjectID, "thread.spawned", s.host.Envelope("thread.spawned", th.Id, "thread", "relay", th.Title, "the person started this thread from "+from.Title))
	return th.Id, nil
}

// startIn starts a thread in a project from its first message (the Overview's New thread): placed like any other,
// named after the goal, and the coordinator hears that you started it.
func (s *Service) startIn(ctx context.Context, who string, ts *pb.ThreadSpawn, goal string) (string, error) {
	if _, err := s.q.GetProject(ctx, ts.Project); err != nil {
		return "", wire.Errf("not_found", "no such project")
	}
	if goal == "" {
		return "", bad("say what the new thread should do")
	}
	title := strings.TrimSpace(ts.Title)
	if title == "" {
		title = titleOf(goal)
	}
	if err := s.hub.CheckPick(ctx, ts.Harness, strings.TrimSpace(ts.Model)); err != nil {
		return "", err
	}
	th, err := s.hub.Start(ctx, threads.StartArgs{Project: ts.Project, Title: title, Goal: goal, Needs: ts.Needs, Harness: ts.Harness, Model: strings.TrimSpace(ts.Model)})
	if err != nil {
		return "", err
	}
	s.host.Audit(ctx, who, "thread.spawn", map[string]string{"thread": th.Id, "project": ts.Project})
	s.host.Wake(ctx, ts.Project, "thread.spawned", s.host.Envelope("thread.spawned", th.Id, "thread", "relay", th.Title, "the person started this thread from the Overview"))
	return th.Id, nil
}

// contextFrom is the paragraph a new thread's brief gets about the thread it came from.
func (s *Service) contextFrom(ctx context.Context, t store.Thread, what string) string {
	out := "\n\nContext from " + what + " (" + t.Title + "). Its goal: " + cut(t.Goal)
	if lr, err := s.q.LastRunForThread(ctx, t.ID); err == nil {
		if sum := s.hub.LastAgentText(ctx, t.ID, lr.ID); sum != "" {
			out += "\nWhere it is: " + cut(sum)
		}
	}
	return out
}

// titleOf is a goal's first sentence, cut to 60 characters.
func titleOf(goal string) string {
	t := goal
	if i := strings.IndexAny(t, ".\n"); i > 0 {
		t = t[:i]
	}
	if len(t) > 60 {
		t = t[:60]
	}
	return t
}
