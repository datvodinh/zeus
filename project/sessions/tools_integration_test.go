//go:build integration

package sessions_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestSpawnStartsASubThreadWithinTheLimits(t *testing.T) {
	w := newWorld(t)
	parent := w.thread("Parent")
	out, err := w.tool(parent, "sessions_spawn", map[string]any{"goal": "Write the migration. Then test it.", "context": "fork"})
	if err != nil {
		t.Fatal(err)
	}
	child := w.get(out["session_id"].(string))
	if child.ParentID.String != parent.ID || child.Title != "Write the migration" || child.ProjectID != "p1" ||
		!strings.HasPrefix(child.Goal, "Write the migration. Then test it.\n\nContext from the thread that started this one (Parent). Its goal: Do Parent") {
		t.Errorf("child = %+v", child)
	}
	if n := w.count(`SELECT count(*) FROM wakes WHERE kind = 'thread.spawned'`); n != 1 {
		t.Errorf("%d thread.spawned wakes, want 1", n)
	}

	_, err = w.tool(parent, "sessions_spawn", map[string]any{"goal": "Deploy", "needs": map[string]any{"env": "prod"}})
	if we := wireErr(t, err, "forbidden"); !strings.Contains(we.Message, "may not start work in prod") {
		t.Errorf("a spawn into another environment: %v", err)
	}

	grandchild, err := w.tool(child, "sessions_spawn", map[string]any{"goal": "Go deeper", "title": "Deeper", "visible": false})
	if err != nil {
		t.Fatalf("a child's own spawn: %v", err)
	}
	_, err = w.tool(w.get(grandchild["session_id"].(string)), "sessions_spawn", map[string]any{"goal": "Deeper still"})
	if we := wireErr(t, err, "forbidden"); we.Reason != "depth" || we.Counts["limit"] != 3 {
		t.Errorf("a spawn three deep: %+v", we)
	}

	for i := range 7 {
		if _, err := w.tool(parent, "sessions_spawn", map[string]any{"goal": "Part " + string(rune('a'+i))}); err != nil {
			t.Fatalf("spawn %d: %v", i+2, err)
		}
	}
	_, err = w.tool(parent, "sessions_spawn", map[string]any{"goal": "A ninth"})
	if we := wireErr(t, err, "forbidden"); we.Reason != "per_thread" || we.Counts["open"] != 8 {
		t.Errorf("a ninth open sub-thread: %+v", we)
	}
}

func TestWaitReturnsAtOnceForAFinishedSessionElseEndsTheTurn(t *testing.T) {
	w := newWorld(t)
	a, b := w.thread("A"), w.thread("B")
	_, err := w.tool(a, "sessions_wait", map[string]any{})
	wantCode(t, err, "bad_request")
	_, err = w.tool(a, "sessions_wait", map[string]any{"ids": []any{"th_nope"}})
	wantCode(t, err, "not_found")

	out, err := w.tool(a, "sessions_wait", map[string]any{"ids": []any{b.ID}, "timeout_s": float64(3600)})
	if err != nil || out["status"] != "waiting" {
		t.Fatalf("wait on a thread that has not run = %v, %v", out, err)
	}
	w.exec(`UPDATE threads SET state = 'done' WHERE id = $1`, b.ID)
	w.Side.Sessions.Finished(context.Background(), w.get(b.ID), "all green", false)
	out, err = w.tool(a, "sessions_wait", map[string]any{"ids": []any{b.ID}})
	if err != nil || out["status"] != "finished" || out["id"] != b.ID || out["state"] != "done" {
		t.Fatalf("wait on a resolved thread = %v, %v", out, err)
	}
}

func sessionIDs(out map[string]any) []string {
	var ids []string
	for _, c := range out["sessions"].([]any) {
		ids = append(ids, c.(map[string]any)["id"].(string))
	}
	return ids
}

func TestListShowsOnlyWhatTheCallerMaySee(t *testing.T) {
	w := newWorld(t)
	a, b, prod := w.thread("Alpha"), w.thread("Beta"), w.thread("Prod")
	w.exec(`UPDATE threads SET needs = '{"env":"prod"}' WHERE id = $1`, prod.ID)
	w.exec(`UPDATE threads SET parent_id = $1 WHERE id = $2`, a.ID, b.ID)

	list := func(args map[string]any) []string {
		t.Helper()
		out, err := w.tool(a, "sessions_list", args)
		if err != nil {
			t.Fatal(err)
		}
		return sessionIDs(out)
	}
	if got := list(nil); !slices.Equal(got, []string{"coordinator", b.ID}) {
		t.Errorf("by environment: %v, want the coordinator and the dev thread", got)
	}
	w.exec(`UPDATE projects SET session_visibility = 'project' WHERE id = 'p1'`)
	got := list(nil)
	slices.Sort(got[1:])
	want := []string{b.ID, prod.ID}
	slices.Sort(want)
	if got[0] != "coordinator" || !slices.Equal(got[1:], want) {
		t.Errorf("by project: %v", got)
	}
	if got := list(map[string]any{"env": "prod"}); !slices.Equal(got, []string{"coordinator", prod.ID}) {
		t.Errorf("filtered to prod: %v", got)
	}
	if got := list(map[string]any{"text": "BET"}); !slices.Equal(got, []string{"coordinator", b.ID}) {
		t.Errorf("filtered by text: %v", got)
	}
	if got := list(map[string]any{"kind": "coordinator"}); !slices.Equal(got, []string{"coordinator"}) {
		t.Errorf("only the coordinator: %v", got)
	}
	w.exec(`UPDATE projects SET session_visibility = 'tree' WHERE id = 'p1'`)
	if got := list(nil); !slices.Equal(got, []string{"coordinator", b.ID}) {
		t.Errorf("by tree: %v, want only its own sub-thread", got)
	}
	out, err := w.tool(w.get(prod.ID), "sessions_list", map[string]any{"limit": float64(1)})
	if err != nil || !slices.Equal(sessionIDs(out), []string{"coordinator"}) {
		t.Errorf("a thread outside the tree sees %v, %v", out, err)
	}

	card, err := w.tool(a, "sessions_describe", map[string]any{"id": b.ID})
	if err != nil || card["name"] != "Beta" || card["env"] != "dev" || card["goal"] != "Do Beta" {
		t.Errorf("describe = %v, %v", card, err)
	}
	_, err = w.tool(a, "sessions_describe", map[string]any{"id": prod.ID})
	wantCode(t, err, "not_found")
	_, err = w.tool(a, "sessions_nope", nil)
	wantCode(t, err, "not_found")
}

func TestHistoryIsTheConversationInOrder(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	a, b := w.thread("A"), w.thread("B")
	stream := eventlog.ThreadStream(b.ID)
	for _, ev := range []*pb.StreamEvent{
		{Body: &pb.StreamEvent_UserMessage{UserMessage: &pb.UserMessage{Text: "start"}}},
		{Id: "m1", Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "Work"}}},
		{Id: "m1", Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "ing", Append: true}}},
		{Id: "t1", Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Tool: &pb.ToolInfo{Title: "go test"}, Status: "running"}}},
		{Id: "t1", Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Tool: &pb.ToolInfo{Title: "go test"}, Status: "done"}}},
		{Id: "m2", Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: strings.Repeat("x", 5000)}}},
	} {
		if _, err := w.Log.Append(ctx, stream, ev); err != nil {
			t.Fatal(err)
		}
	}
	out, err := w.tool(a, "sessions_history", map[string]any{"id": b.ID, "include_tools": true})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range out["messages"].([]any) {
		m := m.(map[string]any)
		text := m["text"].(string)
		if len(text) > 20 {
			text = text[:3] + "…" + text[len(text)-3:]
		}
		got = append(got, m["from"].(string)+":"+text)
	}
	want := []string{"human:start", "agent:Working", "tool:go test", "agent:xxx…"}
	if len(got) != 4 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] || !strings.HasPrefix(got[3], "agent:xxx") {
		t.Errorf("history = %v, want %v", got, want)
	}
	if tool := out["messages"].([]any)[2].(map[string]any); tool["status"] != "done" {
		t.Errorf("the tool call shows %v, want its last status", tool["status"])
	}
	if long := out["messages"].([]any)[3].(map[string]any)["text"].(string); len(long) > 4010 {
		t.Errorf("a long message came back at %d bytes", len(long))
	}
	plain, err := w.tool(a, "sessions_history", map[string]any{"id": b.ID, "limit": float64(2)})
	if err != nil || len(plain["messages"].([]any)) != 2 || plain["next_seq"] == float64(0) {
		t.Errorf("a page of two = %v, %v", plain, err)
	}
}

func TestSetInboundOnlyThePersonLoosens(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	a := w.thread("A")
	s := w.Side.Sessions
	wantCode(t, s.SetInbound(ctx, a.ID, "maybe", "u1"), "bad_request")
	wantCode(t, s.SetInbound(ctx, "th_nope", "ask", "u1"), "not_found")
	if err := s.SetInbound(ctx, a.ID, "refuse", "coordinator"); err != nil {
		t.Fatalf("the coordinator tightening: %v", err)
	}
	wantCode(t, s.SetInbound(ctx, a.ID, "ask", "coordinator"), "forbidden")
	wantCode(t, s.SetInbound(ctx, a.ID, "", "coordinator"), "forbidden")
	if got := w.get(a.ID).Inbound; got != "refuse" {
		t.Fatalf("inbound = %q after refused changes", got)
	}
	if err := s.SetInbound(ctx, a.ID, "accept", "u1"); err != nil {
		t.Fatalf("the person loosening: %v", err)
	}
	if got := w.get(a.ID).Inbound; got != "accept" {
		t.Errorf("inbound = %q", got)
	}
	if n := w.count(`SELECT count(*) FROM audit WHERE action = 'thread.inbound'`); n != 2 {
		t.Errorf("%d changes were audited, want 2", n)
	}
}

func TestSpawnFromTheAppsStartsAnOrdinaryThread(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	from := w.thread("Source")
	s := w.Side.Sessions
	_, err := s.Spawn(ctx, "u1", &pb.ThreadSpawn{FromThread: "th_nope", Goal: "x"})
	wantCode(t, err, "not_found")
	_, err = s.Spawn(ctx, "u1", &pb.ThreadSpawn{FromThread: from.ID, Goal: "  "})
	wantCode(t, err, "bad_request")
	_, err = s.Spawn(ctx, "u1", &pb.ThreadSpawn{Project: "nope", Goal: "x"})
	wantCode(t, err, "not_found")
	_, err = s.Spawn(ctx, "u1", &pb.ThreadSpawn{Project: "p1"})
	wantCode(t, err, "bad_request")

	id, err := s.Spawn(ctx, "u1", &pb.ThreadSpawn{FromThread: from.ID, Goal: "Follow up on the review"})
	if err != nil {
		t.Fatal(err)
	}
	th := w.get(id)
	if th.ParentID.Valid || th.Title != "Follow up on the review" || !strings.Contains(th.Goal, "Context from the thread this one was started from (Source)") {
		t.Errorf("thread = %+v", th)
	}
	id, err = s.Spawn(ctx, "u1", &pb.ThreadSpawn{Project: "p1", Goal: "Start fresh", Title: " Fresh "})
	if err != nil {
		t.Fatal(err)
	}
	if th := w.get(id); th.Title != "Fresh" || th.Goal != "Start fresh" {
		t.Errorf("thread = %+v", th)
	}
	if n := w.count(`SELECT count(*) FROM audit WHERE action = 'thread.spawn'`); n != 2 {
		t.Errorf("%d spawns were audited, want 2", n)
	}
}
