package perf

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

func gate(t *testing.T) {
	if os.Getenv("PERF") == "" {
		t.Skip("speed tests run with PERF=1 (mise run perf)")
	}
}

func envInt(k string, d int) int {
	if n, err := strconv.Atoi(os.Getenv(k)); err == nil && n > 0 {
		return n
	}
	return d
}

// report prints one number the way docs/engineering/performance.md lists it.
func report(t *testing.T, name string, v float64, unit string) {
	t.Helper()
	fmt.Printf("PERF %-28s %12.2f %s\n", name, v, unit)
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func median(ds []time.Duration) time.Duration {
	slices.Sort(ds)
	return ds[len(ds)/2]
}

func p95(ds []time.Duration) time.Duration {
	slices.Sort(ds)
	return ds[len(ds)*95/100]
}

// seedThread writes a long thread straight into the log, shaped like a real one: per turn a streamed thought, a
// streamed answer (a first piece, appends, then the whole text again as the adapters send it) and tool calls that
// go pending, in progress, completed with output.
func seedThread(t *testing.T, b *stack.Broker, stream string, events int) int {
	t.Helper()
	ctx := context.Background()
	c, err := pgx.Connect(ctx, b.DB)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close(ctx) }()
	var rows [][]any
	seq := int64(0)
	// The events carry a fixed time, so the same seed folds to the same print on every run; their rows are an
	// hour old, well inside the retention window.
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).UnixMilli()
	now := time.Now().Add(-time.Hour)
	add := func(id string, body *pb.StreamEvent) {
		seq++
		body.Stream, body.Seq, body.Id, body.Visibility, body.TsMs = stream, uint64(seq), id, "chat", fixed+seq
		j, err := protojson.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, []any{stream, seq, id, body.Kind, now.Add(time.Duration(seq) * time.Millisecond), j})
	}
	piece := "the next few words of the answer arrive "
	out := strings.Repeat("ok  \tpackage/path\t0.42s\n", 20)
	for turn := 0; seq < int64(events); turn++ {
		tid := fmt.Sprintf("run_1:th%d", turn)
		for i := range 12 {
			add(tid, &pb.StreamEvent{Kind: "thought", Body: &pb.StreamEvent_Thought{Thought: &pb.Thought{Text: piece, Append: i > 0}}})
		}
		for k := range 4 {
			id := fmt.Sprintf("run_1:tool%d_%d", turn, k)
			tool := &pb.ToolInfo{Category: "execute", Title: "Run the tests", Native: "Bash", InputJson: `{"command":"go test ./..."}`}
			add(id, &pb.StreamEvent{Kind: "tool_call", Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Status: "pending", Tool: tool}}})
			add(id, &pb.StreamEvent{Kind: "tool_call", Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Status: "in_progress"}}})
			add(id, &pb.StreamEvent{Kind: "tool_call", Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Status: "completed", Output: out}}})
		}
		mid := fmt.Sprintf("run_1:msg%d", turn)
		var whole strings.Builder
		for i := range 40 {
			whole.WriteString(piece)
			add(mid, &pb.StreamEvent{Kind: "agent_message", Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: piece, Append: i > 0}}})
		}
		add(mid, &pb.StreamEvent{Kind: "agent_message", Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: whole.String()}}})
		add(fmt.Sprintf("run_1:end%d", turn), &pb.StreamEvent{Kind: "turn_end", Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{Reason: "completed", DurationMs: 4200}}})
	}
	if _, err := c.CopyFrom(ctx, pgx.Identifier{"events"}, []string{"stream", "seq", "id", "kind", "ts", "body"}, pgx.CopyFromRows(rows)); err != nil {
		t.Fatalf("seed events: %v", err)
	}
	if _, err := c.Exec(ctx, `INSERT INTO stream_heads (stream, seq) VALUES ($1, $2)`, stream, seq); err != nil {
		t.Fatalf("seed head: %v", err)
	}
	return int(seq)
}

// Opening a long thread on a new device: everything since seq 0, until the subscribe answers.
func TestSpeedOpenLongThread(t *testing.T) {
	gate(t)
	b := stack.StartBroker(t, stack.Options{NoAPICheck: true})
	br, _ := b.Owner()
	stream := "thread:th_speed"
	n := seedThread(t, b, stream, envInt("PERF_EVENTS", 20000))
	var took []time.Duration
	var got []*pb.StreamEvent
	for range 5 {
		app := br.Open()
		start := time.Now()
		app.Subscribe(stream)
		took = append(took, time.Since(start))
		got = app.Events(stream)
		app.Close()
	}
	f := kit.Fold(got)
	if f.Seq != uint64(n) {
		t.Fatalf("replay ended at seq %d, the stream's head is %d", f.Seq, n)
	}
	report(t, "open_thread.stored_events", float64(n), "events")
	report(t, "open_thread.sent_events", float64(len(got)), "events")
	payload := 0
	for _, ev := range got {
		j, _ := protojson.Marshal(ev)
		payload += len(j)
	}
	report(t, "open_thread.sent_bytes", float64(payload), "bytes")
	report(t, "open_thread.items", float64(len(f.Order)), "items")
	report(t, "open_thread.time", ms(median(took)), "ms")
	fmt.Printf("PERF %-28s %12s\n", "open_thread.fold_print", f.Print())
}

// The project taking in live output: batches of an agent's journal, the way its computer sends them. One line per call is
// a streaming reply; 200 per call is a burst (what was written while the connection was gone, a fast tool loop).
func TestSpeedIngest(t *testing.T) {
	gate(t)
	b := stack.StartBroker(t, stack.Options{NoAPICheck: true})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Speed")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code"})
	m.Proc.Stop()
	raw := m.Raw(b)
	thread := "thread:" + kit.StartThread(t, app, pr.Id, "start: output").Id
	app.Subscribe(thread)
	var run string
	select {
	case ra := <-raw.Runs:
		run = ra.Run.Id
	case <-time.After(20 * time.Second):
		t.Fatal("the computer was not given the thread")
	}
	var upto uint64
	write := func(evs []*pb.StreamEvent) time.Duration {
		start := time.Now()
		ack, err := raw.Write(run, upto, evs...)
		if err != nil {
			t.Fatal(err)
		}
		upto = ack.Upto
		return time.Since(start)
	}
	batch := func(n, round int) []*pb.StreamEvent {
		evs := make([]*pb.StreamEvent, n)
		for i := range evs {
			evs[i] = &pb.StreamEvent{Id: fmt.Sprintf("t%d_%d_%d", n, round, i), Body: &pb.StreamEvent_Thought{Thought: &pb.Thought{Text: "the next few words of the thought arrive "}}}
		}
		return evs
	}
	var one []time.Duration
	for r := range 200 {
		one = append(one, write(batch(1, r)))
	}
	var many []time.Duration
	for r := range 25 {
		many = append(many, write(batch(200, r)))
	}
	app.Wait(thread, 30*time.Second, "the last event", func(ev *pb.StreamEvent) bool {
		return strings.HasSuffix(ev.Id, ":t200_24_199")
	})
	report(t, "ingest.one_event.median", ms(median(one)), "ms")
	report(t, "ingest.one_event.p95", ms(p95(one)), "ms")
	report(t, "ingest.batch_200.median", ms(median(many)), "ms")
	report(t, "ingest.batch_200.rate", 200/median(many).Seconds(), "events/s")
}

// Your own message: from chat.send until the broker has answered and the message is back on the stream.
func TestSpeedChatSend(t *testing.T) {
	gate(t)
	b := stack.StartBroker(t, stack.Options{NoAPICheck: true})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Speed")
	var took []time.Duration
	for i := range 100 {
		text := fmt.Sprintf("message %d", i)
		start := time.Now()
		app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: text}})
		for !seen(app, "chat:"+pr.Id, func(ev *pb.StreamEvent) bool { return ev.GetChatMessage().GetText() == text }) {
			time.Sleep(200 * time.Microsecond)
		}
		took = append(took, time.Since(start))
	}
	report(t, "chat_send.median", ms(median(took)), "ms")
	report(t, "chat_send.p95", ms(p95(took)), "ms")
}

func seen(app *stack.App, stream string, f func(*pb.StreamEvent) bool) bool {
	evs := app.Events(stream)
	for _, ev := range slices.Backward(evs) {
		if f(ev) {
			return true
		}
	}
	return false
}

func waitSeen(t *testing.T, app *stack.App, stream string, f func(*pb.StreamEvent) bool) {
	t.Helper()
	end := time.Now().Add(60 * time.Second)
	for !seen(app, stream, f) {
		if time.Now().After(end) {
			t.Fatal("timed out waiting on " + stream)
		}
		time.Sleep(time.Millisecond)
	}
}

// Everything the system adds before a reply's first words, with a harness that answers at once: the message in the
// coordinator's mail, the order to its program, which only the first of them starts, and the text on its way back into
// the chat. A real model's own wait is on top.
func TestSpeedFirstWords(t *testing.T) {
	gate(t)
	b := stack.StartBroker(t, stack.Options{NoAPICheck: true})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Speed")
	b.StartCoordinator(`{"rules":[{"match":["chat.message"],"steps":[{"text":"Here you go."}]}]}`)
	time.Sleep(time.Second)
	chat := "chat:" + pr.Id
	var first, done []time.Duration
	for range 10 {
		before := len(app.Events(chat))
		start := time.Now()
		app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "say something"}})
		waitFrom(t, app, chat, before, func(ev *pb.StreamEvent) bool { return ev.GetChatMessage().GetAuthor() == "coordinator" })
		first = append(first, time.Since(start))
		waitFrom(t, app, chat, before, func(ev *pb.StreamEvent) bool {
			return strings.HasPrefix(ev.Id, "coordinator:") && ev.GetSessionState().GetState() == "idle"
		})
		done = append(done, time.Since(start))
	}
	report(t, "first_words.median", ms(median(first)), "ms")
	report(t, "first_words.turn_done", ms(median(done)), "ms")
}

func waitFrom(t *testing.T, app *stack.App, stream string, from int, f func(*pb.StreamEvent) bool) {
	t.Helper()
	end := time.Now().Add(60 * time.Second)
	for {
		evs := app.Events(stream)
		if slices.ContainsFunc(evs[min(from, len(evs)):], f) {
			return
		}
		if time.Now().After(end) {
			t.Fatal("timed out waiting on " + stream)
		}
		time.Sleep(time.Millisecond)
	}
}

// Starting work: from your message until the thread exists, and until its agent's first words, with a fake agent
// that answers at once.
func TestSpeedStartThread(t *testing.T) {
	gate(t)
	b := stack.StartBroker(t, stack.Options{NoAPICheck: true})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Speed")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: `{"rules":[{"match":["start:"],"steps":[{"text":"On it."}]}]}`})
	chat := "chat:" + pr.Id
	var started, words []time.Duration
	for i := range 5 {
		title := fmt.Sprintf("start: job %d", i)
		start := time.Now()
		app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: title}})
		var th *pb.Thread
		waitSeen(t, app, chat, func(ev *pb.StreamEvent) bool {
			if s := ev.GetThreadStarted(); s != nil && s.Thread.Title == title {
				th = s.Thread
				return true
			}
			return false
		})
		started = append(started, time.Since(start))
		app.Subscribe("thread:" + th.Id)
		waitSeen(t, app, "thread:"+th.Id, func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage() != nil })
		words = append(words, time.Since(start))
		kit.WaitIdle(t, app, pr.Id, th.Id)
	}
	report(t, "start_thread.created", ms(median(started)), "ms")
	report(t, "start_thread.first_words", ms(median(words)), "ms")
}

// Starting up: the broker until it answers /v1/health on a migrated database (the check polls every 50 ms).
func TestSpeedStartup(t *testing.T) {
	gate(t)
	b := stack.StartBroker(t, stack.Options{NoAPICheck: true})
	var broker []time.Duration
	for range 3 {
		b.Stop()
		start := time.Now()
		b.Start()
		broker = append(broker, time.Since(start))
	}
	report(t, "startup.broker", ms(median(broker)), "ms")
}
