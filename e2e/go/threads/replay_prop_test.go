package threads

import (
	"fmt"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"pgregory.net/rapid"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// storedEvent draws one event the way the log stores it (id, kind, visibility and time always set), on one of a
// few ids so that items are appended to, updated, replaced whole and replaced by another kind of body. An item
// mostly keeps the kind of body it had (kinds holds each id's last), as real items do, so long runs on one item
// are common and a change of kind still happens.
func storedEvent(t *rapid.T, kinds map[string]int) *pb.StreamEvent {
	ev := &pb.StreamEvent{
		Id:   rapid.SampledFrom([]string{"a", "b", "c"}).Draw(t, "id"),
		Turn: rapid.SampledFrom([]string{"", "", "t1", "t2"}).Draw(t, "turn"),
		// Recent, as stored events are: retention rewrites old ones on its own schedule.
		TsMs:       time.Now().UnixMilli() - rapid.Int64Range(0, 60_000).Draw(t, "age ms"),
		Visibility: "chat",
	}
	text := rapid.SampledFrom([]string{"", "a", "bc", " d\n", "é"}).Draw(t, "text")
	app := rapid.Bool().Draw(t, "append")
	kind, had := kinds[ev.Id]
	if !had || rapid.IntRange(0, 5).Draw(t, "change kind") == 0 {
		kind = rapid.IntRange(0, 5).Draw(t, "body")
	}
	kinds[ev.Id] = kind
	switch kind {
	case 0:
		ev.Kind, ev.Body = "agent_message", &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: text, Append: app}}
	case 1:
		ev.Kind, ev.Body = "chat.message", &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{Author: "coordinator", Text: text, Append: app}}
	case 2:
		ev.Kind, ev.Body = "thought", &pb.StreamEvent_Thought{Thought: &pb.Thought{Text: text, Append: app}}
	case 3, 4:
		tc := &pb.ToolCall{
			Status:   rapid.SampledFrom([]string{"", "pending", "in_progress", "completed"}).Draw(t, "status"),
			Output:   rapid.SampledFrom([]string{"", "out", "line 1\nline 2"}).Draw(t, "output"),
			ExitCode: rapid.SampledFrom([]int32{0, 0, 1}).Draw(t, "exit"),
		}
		if rapid.Bool().Draw(t, "tool") {
			tc.Tool = &pb.ToolInfo{
				Category:  rapid.SampledFrom([]string{"", "execute", "read"}).Draw(t, "category"),
				Title:     rapid.SampledFrom([]string{"", "Read logs"}).Draw(t, "title"),
				Native:    rapid.SampledFrom([]string{"", "Bash"}).Draw(t, "native"),
				InputJson: rapid.SampledFrom([]string{"", `{"command":"ls"}`}).Draw(t, "input"),
			}
		}
		ev.Kind, ev.Body = "tool_call", &pb.StreamEvent_ToolCall{ToolCall: tc}
	default:
		ev.Kind, ev.Body = "session_state", &pb.StreamEvent_SessionState{SessionState: &pb.SessionState{
			State: rapid.SampledFrom([]string{"running", "idle"}).Draw(t, "state")}}
	}
	return ev
}

// A subscribe replays the stream folded (eventlog.Replay): events a later whole replace of the same item made
// dead are left out, and runs of appends and tool call updates arrive joined.
// Property: for any stored stream (appends, tool call updates, whole replaces, mixed turns, items whose body
// changes kind) and any place a returning app holds it up to, what the app held plus the replay folds to exactly
// what every stored event folds to; the replay's seqs only rise, all lie after the app's cursor, and the cursor
// ends at the head.
func TestReplayFoldsLikeTheLog(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	// No daily brief: in the hour after its time the broker would post one into every new chat under test.
	kit.SaveSettings(app, func(s *pb.Settings) { s.BriefTime = "" })
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		pr := kit.NewProject(t, app, fmt.Sprintf("Replay %d", n))
		stream := "chat:" + pr.Id
		kinds := map[string]int{}
		for range rapid.IntRange(1, 24).Draw(rt, "events") {
			ev := storedEvent(rt, kinds)
			ev.Stream = stream
			body, err := protojson.Marshal(ev)
			if err != nil {
				rt.Fatal(err)
			}
			b.SQL(`WITH head AS (
				  INSERT INTO stream_heads (stream, seq) VALUES ($1, 1)
				  ON CONFLICT (stream) DO UPDATE SET seq = stream_heads.seq + 1 RETURNING seq)
				INSERT INTO events (stream, seq, id, kind, ts, body)
				SELECT $1, head.seq, $2, $3, $4, jsonb_set($5::jsonb, '{seq}', to_jsonb(head.seq::text)) FROM head`,
				stream, ev.Id, ev.Kind, time.UnixMilli(ev.TsMs), string(body))
		}
		all := storedEvents(t, b, stream)
		want := kit.Fold(all)
		for since := 0; since <= len(all); since++ {
			held := kit.Fold(all[:since])
			fresh := br.Open()
			fresh.SubscribeFrom(stream, uint64(since))
			got := fresh.Events(stream)
			fresh.Close()
			var last uint64 = uint64(since)
			for _, ev := range got {
				if ev.Seq <= last {
					rt.Fatalf("from %d: seq %d after %d\nlog: %v\nreplay: %v", since, ev.Seq, last, all, got)
				}
				last = ev.Seq
			}
			held.Apply(got...)
			if held.Seq != want.Seq {
				rt.Fatalf("from %d: the cursor ends at %d, the head is %d\nlog: %v\nreplay: %v", since, held.Seq, want.Seq, all, got)
			}
			if held.Print() != want.Print() {
				rt.Fatalf("from %d: the replay folds to something else than the log\nlog: %v\nreplay: %v", since, all, got)
			}
			if len(got) > len(all)-since {
				rt.Fatalf("from %d: the replay sent %d events for %d stored\nlog: %v\nreplay: %v", since, len(got), len(all)-since, all, got)
			}
		}
	})
}
