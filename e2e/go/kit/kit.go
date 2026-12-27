// Package kit holds the helpers the end-to-end test packages share.
package kit

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// coordinator script used by most tests: "start: <x>" starts a thread titled "start: <x>"; some titles add needs.
const CoordStart = `{"rules":[
 {"match":["chat.message","start: figma"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"computer","apps":["Figma"]}}}]},
 {"match":["chat.message","start: screen"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"computer"}}}]},
 {"match":["chat.message","start: claude"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"},"harness":"claude-code"}}]},
 {"match":["chat.message","start: openai"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"},"harness":"codex"}}]},
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

func NewProject(t *testing.T, app *stack.App, name string) *pb.Project {
	t.Helper()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: name}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	return pr
}

func StartThread(t *testing.T, app *stack.App, project, text string) *pb.Thread {
	t.Helper()
	seen := map[string]bool{}
	for _, ev := range app.Events("chat:" + project) {
		if s := ev.GetThreadStarted(); s != nil {
			seen[s.Thread.Id] = true
		}
	}
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: project, Text: text}})
	ev := app.Wait("chat:"+project, 30*time.Second, "thread for "+text, func(ev *pb.StreamEvent) bool {
		s := ev.GetThreadStarted()
		return s != nil && s.Thread.Title == text && !seen[s.Thread.Id]
	})
	th := ev.GetThreadStarted().Thread
	app.Subscribe("thread:" + th.Id)
	return th
}

func ToolBy(app *stack.App, thread, native string) *pb.ToolCall {
	var last *pb.ToolCall
	for _, ev := range app.Events("thread:" + thread) {
		if tc := ev.GetToolCall(); tc != nil && tc.Tool.GetNative() == native {
			last = tc
		}
	}
	return last
}

func WaitFinished(t *testing.T, app *stack.App, thread string, n int) {
	t.Helper()
	stack.Eventually(t, 60*time.Second, "thread finished", func() bool {
		c := 0
		for _, ev := range app.Events("thread:" + thread) {
			if ev.GetThreadFinished() != nil {
				c++
			}
		}
		return c >= n
	})
}

func WaitState(t *testing.T, app *stack.App, project, thread, state string) *pb.Thread {
	t.Helper()
	var th *pb.Thread
	app.Wait("chat:"+project, 60*time.Second, "thread "+state, func(ev *pb.StreamEvent) bool {
		s := ev.GetThreadState()
		if s != nil && s.Thread.Id == thread && s.Thread.State == state {
			th = s.Thread
			return true
		}
		return false
	})
	return th
}

// waitIdle waits for the thread to be between turns: working or review_ready with no live dot.
func WaitIdle(t *testing.T, app *stack.App, project, thread string) *pb.Thread {
	t.Helper()
	var th *pb.Thread
	app.Wait("chat:"+project, 60*time.Second, "thread idle", func(ev *pb.StreamEvent) bool {
		s := ev.GetThreadState()
		if s != nil && s.Thread.Id == thread && !s.Thread.Active && (s.Thread.State == "working" || s.Thread.State == "review_ready") {
			th = s.Thread
			return true
		}
		return false
	})
	return th
}

// calls parses the fake harness's records of one kind.
func Calls(raw, kind string) []map[string]any {
	var out []map[string]any
	for l := range strings.SplitSeq(raw, "\n") {
		var m map[string]any
		if json.Unmarshal([]byte(l), &m) == nil && m["kind"] == kind {
			out = append(out, m)
		}
	}
	return out
}

func RunsOf(t *testing.T, app *stack.App, thread string) []*pb.Run {
	t.Helper()
	return app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: thread}}).GetThreadDetail().GetRuns()
}

// SeqsHold checks what a client may rely on in a stream it received: seqs only rise (a replay leaves out events
// that a later event of the same item replaced, so they need not be consecutive), and the stored log itself has
// every seq from 1 to its head.
func SeqsHold(t *testing.T, b *stack.Broker, stream string, evs []*pb.StreamEvent) {
	t.Helper()
	var last uint64
	for i, ev := range evs {
		if ev.Seq <= last {
			t.Fatalf("%s: seq %d at %d does not rise above %d", stream, ev.Seq, i, last)
		}
		last = ev.Seq
	}
	sc := b.StreamSchema(stream)
	got := b.Strings(`SELECT count(*)::text || ' ' || coalesce(max(seq), 0)::text || ' ' ||
		coalesce((SELECT seq FROM `+sc+`.stream_heads WHERE stream = $1), 0)::text FROM `+sc+`.events WHERE stream = $1`, stream)
	var rows, top, head uint64
	if _, err := fmt.Sscan(got[0], &rows, &top, &head); err != nil {
		t.Fatal(err)
	}
	if rows != top || top != head {
		t.Fatalf("%s: the log has %d rows, its last seq is %d and its head is %d", stream, rows, top, head)
	}
	if last > head {
		t.Fatalf("%s: a client holds seq %d past the head %d", stream, last, head)
	}
}
