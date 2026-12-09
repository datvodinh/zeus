//go:build integration

package sessions_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/project/side/sidetest"
	"example.com/app/project/threads"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
)

type world struct {
	*sidetest.World
	t *testing.T
}

// newWorld is the whole project side on a real database with project p1 and no computer connected, so threads
// wait where they are put.
func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{World: sidetest.New(t), t: t}
	w.Project(t, "p1", "One")
	return w
}

func (w *world) exec(sql string, args ...any) {
	w.t.Helper()
	if _, err := w.Pool.Exec(context.Background(), sql, args...); err != nil {
		w.t.Fatalf("%s: %v", sql, err)
	}
}

func (w *world) count(sql string) int {
	w.t.Helper()
	var n int
	if err := w.Pool.QueryRow(context.Background(), sql).Scan(&n); err != nil {
		w.t.Fatalf("%s: %v", sql, err)
	}
	return n
}

// thread starts a thread in p1 and returns its row.
func (w *world) thread(title string) store.Thread {
	w.t.Helper()
	th, err := w.Side.Hub.Start(context.Background(), threads.StartArgs{Project: "p1", Title: title, Goal: "Do " + title})
	if err != nil {
		w.t.Fatalf("start %s: %v", title, err)
	}
	return w.get(th.Id)
}

func (w *world) get(id string) store.Thread {
	w.t.Helper()
	t, err := w.Q.GetThread(context.Background(), id)
	if err != nil {
		w.t.Fatalf("no thread %s: %v", id, err)
	}
	return t
}

func (w *world) tool(from store.Thread, tool string, args map[string]any) (map[string]any, error) {
	w.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, err := w.Side.Sessions.Tool(ctx, store.Run{}, from, tool, args)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		w.t.Fatalf("%s answered %q, not JSON: %v", tool, out, err)
	}
	return m, nil
}

func (w *world) send(from store.Thread, args map[string]any) map[string]any {
	w.t.Helper()
	out, err := w.tool(from, "sessions_send", args)
	if err != nil {
		w.t.Fatalf("send %v: %v", args, err)
	}
	return out
}

func (w *world) messageState(id any) string {
	w.t.Helper()
	m, err := w.Q.GetPeerMessage(context.Background(), id.(string))
	if err != nil {
		w.t.Fatalf("no message %v: %v", id, err)
	}
	return m.State
}

// peerTexts are the texts of the peer messages shown on a thread.
func (w *world) peerTexts(thread string) []string {
	w.t.Helper()
	var out []string
	for _, ev := range w.Events(w.t, eventlog.ThreadStream(thread)) {
		if pm := ev.GetPeerMessage(); pm != nil {
			out = append(out, pm.Text)
		}
	}
	return out
}

// wantCode fails unless err is a wire error with this code.
func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	_ = wireErr(t, err, code)
}

// wireErr is err as the wire error with this code it must be.
func wireErr(t *testing.T, err error, code string) *wire.Error {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != code {
		t.Fatalf("error = %v, want a wire error %q", err, code)
	}
	return we
}

func TestSendDeliversAMessageOnceAndShowsItOnTheTarget(t *testing.T) {
	w := newWorld(t)
	a, b := w.thread("A"), w.thread("B")
	out := w.send(a, map[string]any{"to": b.ID, "text": "  the build is green  "})
	if out["status"] != "delivered" || w.messageState(out["msg_id"]) != "delivered" {
		t.Fatalf("send = %v", out)
	}
	m, _ := w.Q.GetPeerMessage(context.Background(), out["msg_id"].(string))
	if m.FromThread != a.ID || m.ToThread != b.ID || m.Text != "the build is green" || m.Mode != "notify" || m.Trust != "peer" || m.Hop != 1 {
		t.Errorf("row = %+v", m)
	}
	if got := w.peerTexts(b.ID); !slices.Equal(got, []string{"the build is green"}) {
		t.Errorf("shown on the target: %v", got)
	}
	again := w.send(a, map[string]any{"to": b.ID, "text": "the build is green"})
	if again["status"] != "dropped" || again["msg_id"] != out["msg_id"] {
		t.Errorf("the same message again = %v, want it dropped", again)
	}
	if n := w.count(`SELECT count(*) FROM peer_messages`); n != 1 {
		t.Errorf("%d messages are stored, want 1", n)
	}
	if n := w.count(`SELECT count(*) FROM audit WHERE action = 'session.send'`); n != 1 {
		t.Errorf("%d sends were audited, want 1", n)
	}
}

func TestSendRefusals(t *testing.T) {
	w := newWorld(t)
	w.Project(t, "p2", "Two")
	a, b, refuses, prod := w.thread("A"), w.thread("B"), w.thread("Refuses"), w.thread("Prod")
	elsewhere, err := w.Side.Hub.Start(context.Background(), threads.StartArgs{Project: "p2", Title: "Elsewhere", Goal: "g"})
	if err != nil {
		t.Fatal(err)
	}
	w.exec(`UPDATE threads SET inbound = 'refuse' WHERE id = $1`, refuses.ID)
	w.exec(`UPDATE projects SET session_visibility = 'project' WHERE id = 'p1'`)
	w.exec(`UPDATE threads SET needs = '{"env":"prod"}' WHERE id = $1`, prod.ID)
	prod = w.get(prod.ID)
	cases := []struct {
		name string
		from store.Thread
		args map[string]any
		code string
		want string
	}{
		{"an unknown mode", a, map[string]any{"to": b.ID, "text": "x", "mode": "shout"}, "bad_request", "mode is"},
		{"no text", a, map[string]any{"to": b.ID, "text": "  "}, "bad_request", "text is empty"},
		{"text that is no string", a, map[string]any{"to": b.ID, "text": 7}, "bad_request", "text is empty"},
		{"steering the coordinator", a, map[string]any{"to": "coordinator", "text": "x", "mode": "steer"}, "forbidden", "steer"},
		{"a session that is not there", a, map[string]any{"to": "th_nope", "text": "x"}, "not_found", "no session th_nope"},
		{"itself", a, map[string]any{"to": a.ID, "text": "x"}, "not_found", ""},
		{"another project's thread", a, map[string]any{"to": elsewhere.Id, "text": "x"}, "not_found", ""},
		{"steering a thread it did not start", a, map[string]any{"to": b.ID, "text": "x", "mode": "steer"}, "forbidden", "steer"},
		{"asking across environments", a, map[string]any{"to": prod.ID, "text": "x", "mode": "ask"}, "forbidden", "a dev thread may not ask a prod thread"},
		{"notifying prod from dev", a, map[string]any{"to": prod.ID, "text": "x"}, "forbidden", "a dev thread may not notify a prod thread"},
		{"asking dev from prod", prod, map[string]any{"to": a.ID, "text": "x", "mode": "ask"}, "forbidden", "a prod thread may not ask a dev thread"},
		{"a thread that takes no messages", a, map[string]any{"to": refuses.ID, "text": "x"}, "forbidden", `"Refuses" does not take messages`},
		{"a reply to a message that is not there", a, map[string]any{"to": b.ID, "text": "x", "reply_to": "pm_nope"}, "bad_request", "reply_to is not a message"},
	}
	for _, c := range cases {
		_, err := w.tool(c.from, "sessions_send", c.args)
		if we := wireErr(t, err, c.code); !strings.Contains(we.Message, c.want) {
			t.Errorf("%s: %v, want a message containing %q", c.name, err, c.want)
		}
	}
	if n := w.count(`SELECT count(*) FROM peer_messages`); n != 0 {
		t.Fatalf("%d messages were stored by refused sends", n)
	}
	if out := w.send(prod, map[string]any{"to": a.ID, "text": "deployed"}); out["status"] != "delivered" {
		t.Errorf("prod notifying dev = %v, want it delivered", out)
	}
}

func TestSendToTheCoordinatorWakesIt(t *testing.T) {
	w := newWorld(t)
	a := w.thread("A")
	before := w.count(`SELECT count(*) FROM wakes WHERE kind = 'thread.message'`)
	out := w.send(a, map[string]any{"to": "coordinator", "text": "I am blocked on the schema"})
	if out["status"] != "delivered" {
		t.Fatalf("send = %v", out)
	}
	var envelope string
	if err := w.Pool.QueryRow(context.Background(), `SELECT envelope FROM wakes WHERE project_id = 'p1' AND kind = 'thread.message'`).Scan(&envelope); err != nil {
		t.Fatalf("no wake was queued (%d before): %v", before, err)
	}
	var env map[string]string
	if err := json.Unmarshal([]byte(envelope), &env); err != nil || env["id"] != a.ID || env["trust"] != "peer" || env["name"] != "A" || env["text"] != "I am blocked on the schema" {
		t.Errorf("envelope = %s (%v)", envelope, err)
	}
}

func TestAMessageToAFinishedThreadIsKeptButDoesNotWakeIt(t *testing.T) {
	w := newWorld(t)
	a, b := w.thread("A"), w.thread("B")
	w.exec(`UPDATE threads SET state = 'done' WHERE id = $1`, b.ID)
	out := w.send(a, map[string]any{"to": b.ID, "text": "thanks"})
	if out["status"] != "stored" || !strings.Contains(out["reason"].(string), `"B" is resolved`) || w.messageState(out["msg_id"]) != "stored" {
		t.Fatalf("send = %v", out)
	}
	if got := w.peerTexts(b.ID); !slices.Equal(got, []string{"thanks"}) {
		t.Errorf("shown on the target: %v", got)
	}
}

func TestAThreadThatAsksFirstHoldsTheMessageForTheInbox(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	a, b := w.thread("A"), w.thread("B")
	if err := w.Side.Sessions.SetInbound(ctx, b.ID, "ask", "u1"); err != nil {
		t.Fatal(err)
	}
	first := w.send(a, map[string]any{"to": b.ID, "text": "may I rebase your branch?\ndetails follow"})
	second := w.send(a, map[string]any{"to": b.ID, "text": "a second question"})
	if first["status"] != "held" || second["status"] != "held" || len(w.peerTexts(b.ID)) != 0 {
		t.Fatalf("sends = %v, %v; shown %v", first, second, w.peerTexts(b.ID))
	}
	pending, err := w.Side.Inbox.Pending(ctx)
	if err != nil || len(pending) != 2 {
		t.Fatalf("inbox = %v, %v; want two cards", pending, err)
	}
	card := pending[0]
	if card.Facts[0] != "msg "+first["msg_id"].(string) {
		card = pending[1]
	}
	if card.Action != "peer_message" || card.Thread != b.ID || card.FromThread != a.ID || card.Why != "may I rebase your branch?" || card.ProjectName != "One" {
		t.Errorf("card = %v", card)
	}

	w.Side.Sessions.Decided(ctx, card, true, "once")
	if w.messageState(first["msg_id"]) != "delivered" || !slices.Equal(w.peerTexts(b.ID), []string{"may I rebase your branch?\ndetails follow"}) {
		t.Errorf("after allowing: %s, shown %v", w.messageState(first["msg_id"]), w.peerTexts(b.ID))
	}
	w.Side.Sessions.Decided(ctx, card, false, "once")
	if w.messageState(first["msg_id"]) != "delivered" {
		t.Error("deciding a message a second time changed it")
	}
	other := pending[0]
	if other == card {
		other = pending[1]
	}
	w.Side.Sessions.Decided(ctx, other, false, "once")
	if w.messageState(second["msg_id"]) != "refused" || len(w.peerTexts(b.ID)) != 1 {
		t.Errorf("after denying: %s, shown %v", w.messageState(second["msg_id"]), w.peerTexts(b.ID))
	}
}

func TestAllowingAConversationLetsItsLaterMessagesThrough(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	a, b := w.thread("A"), w.thread("B")
	if err := w.Side.Sessions.SetInbound(ctx, a.ID, "ask", "u1"); err != nil {
		t.Fatal(err)
	}
	// B's answer to A's own question is held until the person allows the conversation.
	asked := w.send(a, map[string]any{"to": b.ID, "text": "which port?", "mode": "ask"})
	held := w.send(b, map[string]any{"to": a.ID, "text": "8080", "reply_to": asked["msg_id"]})
	if held["status"] != "held" {
		t.Fatalf("the answer = %v, want it held", held)
	}
	pending, _ := w.Side.Inbox.Pending(ctx)
	if len(pending) != 1 {
		t.Fatalf("inbox has %d cards", len(pending))
	}
	w.Side.Sessions.Decided(ctx, pending[0], true, "conversation")
	again := w.send(a, map[string]any{"to": b.ID, "text": "and the host?", "mode": "ask", "reply_to": held["msg_id"]})
	next := w.send(b, map[string]any{"to": a.ID, "text": "localhost", "reply_to": again["msg_id"]})
	if next["status"] != "delivered" {
		t.Errorf("a later message of the allowed conversation = %v", next)
	}
}

func TestAConversationEndsOnSkipAndAtFourHops(t *testing.T) {
	w := newWorld(t)
	a, b := w.thread("A"), w.thread("B")
	first := w.send(a, map[string]any{"to": b.ID, "text": "one", "mode": "ask"})
	skipped := w.send(b, map[string]any{"to": a.ID, "text": "skip", "reply_to": first["msg_id"]})
	if skipped["status"] != "closed" {
		t.Fatalf("SKIP = %v", skipped)
	}
	late := w.send(b, map[string]any{"to": a.ID, "text": "actually", "reply_to": first["msg_id"]})
	if late["status"] != "closed" || late["reason"] != "this conversation has ended" {
		t.Errorf("a message into an ended conversation = %v", late)
	}

	last := w.send(a, map[string]any{"to": b.ID, "text": "hop 1"})
	from, to := b, a
	for hop := 2; hop <= 4; hop++ {
		last = w.send(from, map[string]any{"to": to.ID, "text": "hop " + string(rune('0'+hop)), "reply_to": last["msg_id"]})
		if last["status"] != "delivered" {
			t.Fatalf("hop %d = %v", hop, last)
		}
		from, to = to, from
	}
	_, err := w.tool(from, "sessions_send", map[string]any{"to": to.ID, "text": "hop 5", "reply_to": last["msg_id"]})
	if we := wireErr(t, err, "rate_limited"); !strings.Contains(we.Message, "4 hops deep") {
		t.Errorf("the fifth hop: %v", err)
	}
	_, err = w.tool(to, "sessions_send", map[string]any{"to": from.ID, "text": "answering my own message", "reply_to": last["msg_id"]})
	wantCode(t, err, "bad_request")
}

func TestSendIsLimitedPerMinuteAndByTheTargetsBacklog(t *testing.T) {
	w := newWorld(t)
	a, b, c := w.thread("A"), w.thread("B"), w.thread("C")
	for i := range 10 {
		w.send(a, map[string]any{"to": b.ID, "text": "note " + string(rune('a'+i))})
	}
	_, err := w.tool(a, "sessions_send", map[string]any{"to": b.ID, "text": "one too many"})
	wantCode(t, err, "rate_limited")
	w.exec(`UPDATE peer_messages SET created_at = now() - interval '2 minutes'`)
	if out := w.send(a, map[string]any{"to": b.ID, "text": "a minute later"}); out["status"] != "delivered" {
		t.Errorf("a send after the minute = %v", out)
	}
	w.exec(`INSERT INTO peer_messages (id, conv_id, project_id, from_thread, to_thread, trust, mode, text, hop, state)
		SELECT 'pm_fill' || g, conv_id, project_id, from_thread, $1, trust, mode, 'fill', 1, 'held' FROM peer_messages, generate_series(1, 50) g WHERE text = 'a minute later'`, c.ID)
	w.exec(`UPDATE peer_messages SET created_at = now() - interval '2 minutes'`)
	_, err = w.tool(a, "sessions_send", map[string]any{"to": c.ID, "text": "onto a full pile"})
	if we := wireErr(t, err, "rate_limited"); !strings.Contains(we.Message, "50 messages waiting") {
		t.Errorf("a send to a thread with 50 waiting: %v", err)
	}
}

func TestAskWaitsForTheReplyInline(t *testing.T) {
	w := newWorld(t)
	a, b := w.thread("A"), w.thread("B")
	done := make(chan map[string]any, 1)
	go func() {
		out, err := w.tool(a, "sessions_send", map[string]any{"to": b.ID, "text": "which port?", "mode": "ask", "wait_s": float64(15)})
		if err != nil {
			out = map[string]any{"error": err.Error()}
		}
		done <- out
	}()
	var asked string
	deadline := time.Now().Add(10 * time.Second)
	for asked == "" {
		if time.Now().After(deadline) {
			t.Fatal("the question was never shown on the target")
		}
		for _, ev := range w.Events(t, eventlog.ThreadStream(b.ID)) {
			if pm := ev.GetPeerMessage(); pm != nil {
				asked = pm.Id
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	// Shown is before delivered: give the sender the moment it needs to start waiting.
	var reply map[string]any
	for reply == nil {
		if time.Now().After(deadline) {
			t.Fatal("the reply was never accepted")
		}
		out, err := w.tool(b, "sessions_send", map[string]any{"to": a.ID, "text": "8080", "reply_to": asked})
		if err == nil {
			reply = out
		}
	}
	select {
	case out := <-done:
		rep, _ := out["reply"].(map[string]any)
		if out["status"] != "replied" || rep["text"] != "8080" || rep["from"] != b.ID {
			t.Fatalf("the ask returned %v", out)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the ask did not return after its reply")
	}
}

func TestAskThatGetsNoReplyInTimeIsPending(t *testing.T) {
	w := newWorld(t)
	a, b := w.thread("A"), w.thread("B")
	out := w.send(a, map[string]any{"to": b.ID, "text": "anyone?", "mode": "ask", "wait_s": float64(1)})
	if out["status"] != "pending" || !strings.Contains(out["reason"].(string), out["msg_id"].(string)) {
		t.Fatalf("send = %v", out)
	}
}
