//go:build integration

package chat_test

import (
	"context"
	"strings"
	"testing"

	"example.com/app/project/side/sidetest"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestUserChatWritesTheMessageAndQueuesAWake(t *testing.T) {
	t.Parallel()
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	id := say(t, w, "  ship it  ")
	m := message(t, w, id).GetChatMessage()
	if m.GetAuthor() != "human" || m.GetAuthorName() != "Ada" || m.GetText() != "ship it" {
		t.Fatalf("message: %v", m)
	}
	wakes := wakesOf(t, w, "p1")
	if len(wakes) != 1 || wakes[0].Kind != "chat.message" || wakes[0].State != "queued" {
		t.Fatalf("wakes: %+v", wakes)
	}
	for _, want := range []string{`"text":"ship it"`, `"id":"` + id + `"`, `"trust":"principal"`, `"name":"Ada"`} {
		if !strings.Contains(wakes[0].Envelope, want) {
			t.Errorf("envelope %s lacks %s", wakes[0].Envelope, want)
		}
	}
}

func TestUserChatInAProjectThatDoesNotExistWritesNothing(t *testing.T) {
	t.Parallel()
	w := sidetest.New(t)
	_, err := w.Side.Coordinator.UserChat(context.Background(), ada, "nowhere", "hi", "")
	if codeOf(err) != "not_found" {
		t.Fatalf("got %v, want not_found", err)
	}
	if n := len(w.Events(t, "chat:nowhere")) + len(wakesOf(t, w, "nowhere")); n != 0 {
		t.Fatalf("%d rows written for a project that does not exist", n)
	}
}

func TestReplyQuotesTheFirstLineCutTo120Characters(t *testing.T) {
	t.Parallel()
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	long := strings.Repeat("é", 130)
	first := coordinatorSays(t, w, "p1", "\n  "+long+"\nsecond line")
	id, err := w.Side.Coordinator.UserChat(context.Background(), ada, "p1", "agreed", first)
	if err != nil {
		t.Fatal(err)
	}
	reply := message(t, w, id).GetChatMessage().GetMarks().GetReply()
	want := strings.Repeat("é", 119) + "…"
	if reply.GetMessage() != first || reply.GetAuthor() != "coordinator" || reply.GetAuthorName() != "Coordinator" || reply.GetExcerpt() != want {
		t.Fatalf("reply ref: %v", reply)
	}
	env := wakesOf(t, w, "p1")[0].Envelope
	if !strings.Contains(env, "(Replying to Coordinator: ") || !strings.Contains(env, "agreed") {
		t.Fatalf("the coordinator is not told what the message replies to: %s", env)
	}
}

func TestReplyToAMessageThatIsGoneIsRefused(t *testing.T) {
	t.Parallel()
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	ctx := context.Background()
	first := say(t, w, "first")
	if err := w.Side.Messages.Delete(ctx, "Ada", &pb.MessageDelete{Stream: "chat:p1", Message: first}); err != nil {
		t.Fatal(err)
	}
	before := len(w.Events(t, "chat:p1"))
	for _, to := range []string{first, "no-such-message"} {
		if _, err := w.Side.Coordinator.UserChat(ctx, ada, "p1", "reply", to); codeOf(err) != "not_found" {
			t.Errorf("reply to %s: got %v, want not_found", to, err)
		}
	}
	if after := len(w.Events(t, "chat:p1")); after != before {
		t.Fatalf("a refused reply wrote %d events", after-before)
	}
}

func TestReactAddsOnceAndTakesBack(t *testing.T) {
	t.Parallel()
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	ctx := context.Background()
	id := say(t, w, "hello")
	react := func(emoji string, on bool, by string) {
		t.Helper()
		if err := w.Side.Messages.React(ctx, "chat:p1", id, emoji, on, by, "", ""); err != nil {
			t.Fatalf("react %s %v by %s: %v", emoji, on, by, err)
		}
	}
	react("👍", true, "human")
	react("👍", true, "human")
	react("👍", true, "coordinator")
	react("🎉", true, "human")
	if n := versions(t, w, id); n != 4 {
		t.Fatalf("the message was written %d times, want 4 (a repeated reaction changes nothing)", n)
	}
	got := message(t, w, id).GetChatMessage().GetMarks().GetReactions()
	if len(got) != 3 || got[0].Emoji != "👍" || got[0].By != "human" || got[1].By != "coordinator" || got[2].Emoji != "🎉" {
		t.Fatalf("reactions: %v", got)
	}
	react("👍", false, "human")
	react("👍", false, "human")
	react("⚠️", false, "human")
	got = message(t, w, id).GetChatMessage().GetMarks().GetReactions()
	if len(got) != 2 || got[0].By != "coordinator" || got[1].Emoji != "🎉" {
		t.Fatalf("after taking one back: %v", got)
	}
	if n := versions(t, w, id); n != 5 {
		t.Fatalf("the message was written %d times, want 5 (taking back what is not there changes nothing)", n)
	}
	if m := message(t, w, id).GetChatMessage(); m.GetText() != "hello" || m.GetAuthorName() != "Ada" {
		t.Fatalf("a reaction changed the message itself: %v", m)
	}
}

func TestReactRefusesAMessageThatIsNotThere(t *testing.T) {
	t.Parallel()
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	w.Project(t, "p2", "Two")
	ctx := context.Background()
	id := say(t, w, "hello")
	gone := say(t, w, "oops")
	if err := w.Side.Messages.Delete(ctx, "Ada", &pb.MessageDelete{Stream: "chat:p1", Message: gone}); err != nil {
		t.Fatal(err)
	}
	cases := []struct{ name, stream, msg string }{
		{"unknown id", "chat:p1", "nope"},
		{"another project's chat", "chat:p2", id},
		{"deleted", "chat:p1", gone},
		{"empty id", "chat:p1", ""},
	}
	for _, c := range cases {
		if err := w.Side.Messages.React(ctx, c.stream, c.msg, "👍", true, "human", "", ""); codeOf(err) != "not_found" {
			t.Errorf("%s: got %v, want not_found", c.name, err)
		}
	}
}

func TestEditRewritesYourMessageAndTellsTheCoordinator(t *testing.T) {
	t.Parallel()
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	ctx := context.Background()
	id := say(t, w, "deploy to prod")
	if err := w.Side.Messages.Edit(ctx, "Ada", &pb.MessageEdit{Stream: "chat:p1", Message: id, Text: " deploy to staging "}); err != nil {
		t.Fatal(err)
	}
	m := message(t, w, id).GetChatMessage()
	if m.GetText() != "deploy to staging" || m.GetMarks().GetEditedMs() == 0 || m.GetAuthorName() != "Ada" {
		t.Fatalf("after the edit: %v", m)
	}
	wakes := wakesOf(t, w, "p1")
	if len(wakes) != 2 || wakes[1].Kind != "message.edited" || !strings.Contains(wakes[1].Envelope, "deploy to staging") || !strings.Contains(wakes[1].Envelope, id) {
		t.Fatalf("wakes: %+v", wakes)
	}
	if err := w.Side.Messages.Edit(ctx, "Ada", &pb.MessageEdit{Stream: "chat:p1", Message: id, Text: "deploy to staging"}); err != nil {
		t.Fatal(err)
	}
	if n, k := versions(t, w, id), len(wakesOf(t, w, "p1")); n != 2 || k != 2 {
		t.Fatalf("an edit to the same text wrote again: %d versions, %d wakes", n, k)
	}
}

func TestEditRefusals(t *testing.T) {
	t.Parallel()
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	ctx := context.Background()
	theirs := coordinatorSays(t, w, "p1", "I started a thread")
	gone := say(t, w, "oops")
	if err := w.Side.Messages.Delete(ctx, "Ada", &pb.MessageDelete{Stream: "chat:p1", Message: gone}); err != nil {
		t.Fatal(err)
	}
	wakesBefore := len(wakesOf(t, w, "p1"))
	cases := []struct{ name, msg, code string }{
		{"the coordinator's message", theirs, "forbidden"},
		{"a deleted message", gone, "not_found"},
		{"no such message", "nope", "not_found"},
	}
	for _, c := range cases {
		if err := w.Side.Messages.Edit(ctx, "Ada", &pb.MessageEdit{Stream: "chat:p1", Message: c.msg, Text: "new"}); codeOf(err) != c.code {
			t.Errorf("%s: got %v, want %s", c.name, err, c.code)
		}
	}
	if got := message(t, w, theirs).GetChatMessage().GetText(); got != "I started a thread" {
		t.Errorf("the coordinator's message now reads %q", got)
	}
	if n := len(wakesOf(t, w, "p1")); n != wakesBefore {
		t.Errorf("refused edits queued %d wakes", n-wakesBefore)
	}
}

func TestDeleteHidesTheMessageOnce(t *testing.T) {
	t.Parallel()
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	ctx := context.Background()
	id := say(t, w, "the password is hunter2")
	if err := w.Side.Messages.React(ctx, "chat:p1", id, "👀", true, "coordinator", "", ""); err != nil {
		t.Fatal(err)
	}
	del := &pb.MessageDelete{Stream: "chat:p1", Message: id}
	if err := w.Side.Messages.Delete(ctx, "Ada", del); err != nil {
		t.Fatal(err)
	}
	m := message(t, w, id).GetChatMessage()
	if m.GetText() != "" || !m.GetMarks().GetDeleted() || len(m.GetMarks().GetReactions()) != 0 {
		t.Fatalf("after the delete: %v", m)
	}
	wakes := wakesOf(t, w, "p1")
	last := wakes[len(wakes)-1]
	if last.Kind != "message.deleted" || !strings.Contains(last.Envelope, id) || strings.Contains(last.Envelope, "hunter2") {
		t.Fatalf("last wake: %+v", last)
	}
	n, k := versions(t, w, id), len(wakes)
	if err := w.Side.Messages.Delete(ctx, "Ada", del); err != nil {
		t.Fatal(err)
	}
	if versions(t, w, id) != n || len(wakesOf(t, w, "p1")) != k {
		t.Fatal("deleting a deleted message wrote again")
	}
	if err := w.Side.Messages.Delete(ctx, "Ada", &pb.MessageDelete{Stream: "chat:p1", Message: "nope"}); codeOf(err) != "not_found" {
		t.Fatalf("delete of no message: got %v, want not_found", err)
	}
}

func TestLatestFromSkipsDeletedMessagesAndOtherAuthors(t *testing.T) {
	t.Parallel()
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	ctx := context.Background()
	if got := w.Side.Messages.LatestFrom(ctx, "chat:p1", "human"); got != "" {
		t.Fatalf("an empty chat has a latest message %q", got)
	}
	first := say(t, w, "one")
	second := say(t, w, "two")
	theirs := coordinatorSays(t, w, "p1", "three")
	if got := w.Side.Messages.LatestFrom(ctx, "chat:p1", "human"); got != second {
		t.Errorf("latest by a person: %q, want %q", got, second)
	}
	if got := w.Side.Messages.LatestFrom(ctx, "chat:p1", "human", "coordinator"); got != theirs {
		t.Errorf("latest by either: %q, want %q", got, theirs)
	}
	if err := w.Side.Messages.Delete(ctx, "Ada", &pb.MessageDelete{Stream: "chat:p1", Message: second}); err != nil {
		t.Fatal(err)
	}
	if got := w.Side.Messages.LatestFrom(ctx, "chat:p1", "human"); got != first {
		t.Errorf("latest by a person after the delete: %q, want %q", got, first)
	}
	if got := w.Side.Messages.LatestFrom(ctx, "chat:p1", "thread"); got != "" {
		t.Errorf("latest by a thread: %q, want none", got)
	}
}

func TestThreadTagsKeepOnlyThisProjectsThreadsUnderTheirTitle(t *testing.T) {
	t.Parallel()
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	w.Project(t, "p2", "Two")
	mine := thread(t, w, "p1", "Fix [login]")
	theirs := thread(t, w, "p2", "Secret work")
	text := "See [old name](thread:" + mine.Id + "), again [x](thread:" + mine.Id + "), [theirs](thread:" + theirs.Id + ") and [gone](thread:th_none)."
	out, refs := w.Side.Messages.ThreadTags(context.Background(), "p1", text)
	want := "See [Fix [login)](thread:" + mine.Id + "), again [Fix [login)](thread:" + mine.Id + "), theirs and gone."
	if out != want {
		t.Errorf("got  %q\nwant %q", out, want)
	}
	if len(refs) != 1 || refs[0] != mine.Id {
		t.Errorf("refs %v, want only %s once", refs, mine.Id)
	}
}
