package inbox

import (
	"context"
	"strings"
	"testing"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func twoOptions(multi bool) *pb.QuestionItem {
	return &pb.QuestionItem{Prompt: "Which one?", Multi: multi, Options: []*pb.QuestionOption{{Label: "Red"}, {Label: "Blue"}}}
}

func answer(text string, chosen ...int32) *pb.QuestionAnswerItem {
	return &pb.QuestionAnswerItem{Chosen: chosen, Text: text}
}

func TestCheckAnswersAcceptsWhatTheQuestionAllows(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		q    *pb.Question
		ans  []*pb.QuestionAnswerItem
	}{
		{"one option", &pb.Question{Items: []*pb.QuestionItem{twoOptions(false)}}, []*pb.QuestionAnswerItem{answer("", 1)}},
		{"several options of a multi question", &pb.Question{Items: []*pb.QuestionItem{twoOptions(true)}}, []*pb.QuestionAnswerItem{answer("", 0, 1)}},
		{"own words where text is allowed", &pb.Question{AllowText: true, Items: []*pb.QuestionItem{twoOptions(false)}}, []*pb.QuestionAnswerItem{answer("neither")}},
		{"fewer answers than questions", &pb.Question{Items: []*pb.QuestionItem{twoOptions(false), twoOptions(false)}}, []*pb.QuestionAnswerItem{answer("", 0)}},
		{"free text to a question with no items", &pb.Question{Text: "Why?"}, []*pb.QuestionAnswerItem{answer("because")}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if err := checkAnswers(c.q, c.ans); err != nil {
				t.Errorf("refused: %v", err)
			}
		})
	}
}

func TestCheckAnswersRefusals(t *testing.T) {
	t.Parallel()
	one := &pb.Question{Items: []*pb.QuestionItem{twoOptions(false)}}
	cases := []struct {
		name string
		q    *pb.Question
		ans  []*pb.QuestionAnswerItem
		want string
	}{
		{"no answer", one, nil, "no answer"},
		{"more answers than questions", one, []*pb.QuestionAnswerItem{answer("", 0), answer("", 1)}, "more answers than questions"},
		{"two answers to a question with no items", &pb.Question{}, []*pb.QuestionAnswerItem{answer("a"), answer("b")}, "more answers than questions"},
		{"nothing chosen and no words", one, []*pb.QuestionAnswerItem{answer("  ")}, "answer 1 is empty"},
		{"words where only options count", one, []*pb.QuestionAnswerItem{answer("other", 0)}, "takes one of its options"},
		{"two options of a single question", one, []*pb.QuestionAnswerItem{answer("", 0, 1)}, "question 1 takes one option"},
		{"an option past the end", one, []*pb.QuestionAnswerItem{answer("", 2)}, "no such option"},
		{"a negative option", one, []*pb.QuestionAnswerItem{answer("", -1)}, "no such option"},
		{"second answer empty", &pb.Question{Items: []*pb.QuestionItem{twoOptions(false), twoOptions(false)}}, []*pb.QuestionAnswerItem{answer("", 0), answer("")}, "answer 2 is empty"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			err := checkAnswers(c.q, c.ans)
			wantCode(t, err, "bad_request")
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v, want it to say %q", err, c.want)
			}
		})
	}
}

func TestQuestionItemsReadsBothSpellingsOfATool(t *testing.T) {
	t.Parallel()
	rec := 1
	raw := []any{
		map[string]any{"question": " Colour? ", "header": "Paint", "multiSelect": true, "recommended": rec, "options": []any{
			map[string]any{"label": " Red ", "description": "warm"},
			map[string]any{"label": "Blue", "detail": "cold"},
			map[string]any{"label": "  "},
		}},
		map[string]any{"prompt": "Size?", "multi": false, "options": []any{"S", "M (Recommended)", "L"}},
	}
	items, err := QuestionItems(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("items = %d, want 2", len(items))
	}
	a, b := items[0], items[1]
	if a.Prompt != "Colour?" || a.Header != "Paint" || !a.Multi || a.Recommended != 1 || len(a.Options) != 2 {
		t.Errorf("first = %v", a)
	}
	if a.Options[0].Label != "Red" || a.Options[0].Detail != "warm" || a.Options[1].Detail != "cold" {
		t.Errorf("first options = %v", a.Options)
	}
	if b.Prompt != "Size?" || b.Multi || b.Recommended != 1 || len(b.Options) != 3 || b.Options[1].Label != "M" {
		t.Errorf("second = %v", b)
	}
}

func TestQuestionItemsRefusals(t *testing.T) {
	t.Parallel()
	q := func(prompt string, options ...any) map[string]any {
		return map[string]any{"question": prompt, "options": options}
	}
	five := []any{q("1", "a", "b"), q("2", "a", "b"), q("3", "a", "b"), q("4", "a", "b"), q("5", "a", "b")}
	cases := []struct {
		name string
		raw  any
		want string
	}{
		{"nothing", nil, "list of 1 to 4"},
		{"empty list", []any{}, "list of 1 to 4"},
		{"a string, not a list", "what?", "list of 1 to 4"},
		{"an object, not a list", map[string]any{"question": "x"}, "list of 1 to 4"},
		{"a list of numbers", []any{1, 2}, "list of 1 to 4"},
		{"five questions", five, "at most 4"},
		{"no text", []any{q("  ", "a", "b")}, "question 1 has no text"},
		{"one option", []any{q("ok?", "a")}, "needs 2 to 4 options"},
		{"blank options do not count", []any{q("ok?", "a", " ", "")}, "needs 2 to 4 options"},
		{"five options", []any{q("ok?", "a", "b", "c", "d", "e")}, "needs 2 to 4 options"},
		{"the second question is the bad one", []any{q("ok?", "a", "b"), q("and?")}, "question 2 needs 2 to 4 options"},
		{"a value JSON cannot hold", []any{make(chan int)}, "list of 1 to 4"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			items, err := QuestionItems(c.raw)
			wantCode(t, err, "bad_request")
			if items != nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("items = %v, error = %v, want it to say %q", items, err, c.want)
			}
		})
	}
}

func TestQuestionItemsHugeInputIsRefusedWithoutPanic(t *testing.T) {
	t.Parallel()
	var many []any
	for range 5000 {
		many = append(many, map[string]any{"question": strings.Repeat("x", 200), "options": []any{"a", "b"}})
	}
	if _, err := QuestionItems(many); err == nil {
		t.Error("5000 questions were accepted")
	}
	long := strings.Repeat("y", 1<<20)
	items, err := QuestionItems([]any{map[string]any{"question": long, "options": []any{long, "b"}}})
	if err != nil || items[0].Prompt != long {
		t.Errorf("a long question was not kept whole: %v", err)
	}
}

func TestAnswerlessIsTheQuestionInOneLine(t *testing.T) {
	t.Parallel()
	q := &pb.Question{Text: "fallback", Items: []*pb.QuestionItem{
		twoOptions(false), {Prompt: "Go?", Options: []*pb.QuestionOption{{Label: "Yes"}, {Label: "No"}}},
	}}
	if got, want := answerless(q), "Which one? (Red / Blue); Go? (Yes / No)"; got != want {
		t.Errorf("answerless = %q, want %q", got, want)
	}
	if got := answerless(&pb.Question{Text: "fallback"}); got != "fallback" {
		t.Errorf("a question with no items = %q, want its text", got)
	}
}

func TestAskUserRefusesBadQuestionsBeforeAnythingIsStored(t *testing.T) {
	t.Parallel()
	h := newHost()
	s := newService(h)
	out, err := s.AskUser(context.Background(), store.Run{ID: "run_1"}, store.Thread{ID: "thr_1"}, "", map[string]any{"questions": "nope"})
	wantCode(t, err, "bad_request")
	if out != "" || len(h.events) != 0 || len(h.calls) != 0 || len(s.questionWaits) != 0 {
		t.Errorf("out = %q, events = %d, calls = %d, waits = %d: a refused ask left something behind", out, len(h.events), len(h.calls), len(s.questionWaits))
	}
}

func TestShowQuestionGoesToTheInboxItsChatAndItsThread(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		q       *pb.Question
		streams []string
	}{
		{"with a project and a thread", &pb.Question{Id: "q_1", Project: "p1", Thread: "thr_1"}, []string{"inbox", "chat:p1", "thread:thr_1"}},
		{"with a project only", &pb.Question{Id: "q_1", Project: "p1"}, []string{"inbox", "chat:p1"}},
		{"with neither", &pb.Question{Id: "q_1"}, []string{"inbox"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			h := newHost()
			newService(h).showQuestion(context.Background(), c.q, "question.asked")
			if len(h.events) != len(c.streams) {
				t.Fatalf("events = %d, want %d", len(h.events), len(c.streams))
			}
			for i, e := range h.events {
				if e.stream != c.streams[i] || e.ev.Id != "q:q_1" || e.ev.Kind != "question.asked" || e.ev.GetQuestion().GetId() != "q_1" {
					t.Errorf("event %d = %s %v", i, e.stream, e.ev)
				}
			}
		})
	}
}
