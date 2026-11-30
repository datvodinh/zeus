package chat

import (
	"context"
	"regexp"
	"slices"
	"sort"
	"strings"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/eventlog"
)

// Inline thread tags (contract 16): the coordinator names a thread in its prose as [title](thread:<id>), and the apps
// draw the link as a live tag with the thread's state. The broker keeps only links to this project's threads, puts the
// thread's current title in them, and lists the ids in thread_refs.

var threadLink = regexp.MustCompile(`\[([^\]\n]*)\]\(thread:([A-Za-z0-9_\-]+)\)`)

// ThreadTags checks a message's thread links: known ones get the thread's title, unknown ones become plain text.
func (s *Messages) ThreadTags(ctx context.Context, project, text string) (string, []string) {
	if !strings.Contains(text, "](thread:") {
		return text, nil
	}
	var refs []string
	out := threadLink.ReplaceAllStringFunc(text, func(m string) string {
		sub := threadLink.FindStringSubmatch(m)
		title, id := sub[1], sub[2]
		t, err := s.q.GetThread(ctx, id)
		if err != nil || t.ProjectID != project {
			return title
		}
		if !slices.Contains(refs, id) {
			refs = append(refs, id)
		}
		return "[" + strings.ReplaceAll(t.Title, "]", ")") + "](thread:" + id + ")"
	})
	return out, refs
}

// SettleTags: when a wake ends, each message it streamed is put back whole with its thread links checked, since a
// link can arrive split across streamed pieces.
func (s *Messages) SettleTags(ctx context.Context, project, wake string) {
	evs, err := s.log.Last(ctx, eventlog.ChatStream(project), []string{"chat.message"}, 400)
	if err != nil {
		return
	}
	sort.Slice(evs, func(i, j int) bool { return evs[i].Seq < evs[j].Seq })
	prefix := "co:" + wake + ":"
	texts := map[string]*strings.Builder{}
	var order []string
	for _, ev := range evs {
		cm := ev.GetChatMessage()
		if cm == nil || !strings.HasPrefix(ev.Id, prefix) {
			continue
		}
		b := texts[ev.Id]
		if b == nil {
			b = &strings.Builder{}
			texts[ev.Id] = b
			order = append(order, ev.Id)
		}
		if !cm.Append {
			b.Reset()
		}
		b.WriteString(cm.Text)
	}
	for _, id := range order {
		full := texts[id].String()
		text, refs := s.ThreadTags(ctx, project, full)
		text = s.forge.Links(ctx, project, text)
		go s.forge.Notice(context.WithoutCancel(ctx), project, eventlog.ChatStream(project), text)
		if len(refs) == 0 && text == full {
			continue
		}
		s.host.Emit(ctx, eventlog.ChatStream(project), &pb.StreamEvent{Id: id, Turn: wake, Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{
			Author: "coordinator", AuthorName: "Coordinator", Text: text, ThreadRefs: refs,
		}}})
	}
}
