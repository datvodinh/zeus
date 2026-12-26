//go:build integration

package threads_test

import (
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/shared/common/who"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug (2026-12-25): an agent whose question waited while the project's side was started again asked it a second time, and an
// answer given in that moment reached nobody. Property: wherever the side is stopped there is one question, and its answer is
// heard, as what came of the call or as a message when that waits no longer. Only after a stop it may come both ways.
func TestAQuestionIsAskedOnceAndItsAnswerIsHeardOnce(t *testing.T) {
	w := projectWorld(t)
	w.inBetween()
	c := w.pc("m1")
	rapid.Check(t, func(rt *rapid.T) {
		for _, sql := range []string{`DELETE FROM questions`, `DELETE FROM wakes`, `DELETE FROM threads`} {
			if _, err := w.pool.Exec(w.ctx, sql); err != nil {
				rt.Fatal(err)
			}
		}
		c.away()
		*c = pc{w: w, id: c.id, fail: rt.Fatalf}
		c.back()
		th := w.start("Make a page")
		for c.hear() {
		}
		call := c.write(&pb.AgentLine{Body: []byte("call")})
		c.post(100, true)
		ask := &pb.AgentToolCall{
			Run: c.run, Call: "c1", Line: call.N, Tool: "ask_user",
			ArgsJson: `{"questions": [{"question": "Which colour?", "options": ["Red", "Blue"]}]}`,
		}
		state := func() (id, state string) {
			qs, err := w.q.QuestionsOfProject(w.ctx, "p1")
			if err != nil || len(qs) > 1 {
				rt.Fatalf("%d questions: %v", len(qs), err)
			}
			if len(qs) == 0 {
				return "", ""
			}
			return qs[0].ID, qs[0].State
		}
		came, stops := "", 0 // of the call
		for n := 0; came == "" || n < 3; n++ {
			if n == 60 {
				rt.Fatal("nothing ever comes of the call")
			}
			patience := time.Duration(rapid.SampledFrom([]int{1, 10, 60}).Draw(rt, "the call waits")) * time.Millisecond
			answers := time.Duration(rapid.SampledFrom([]int{0, 5, 12, 100}).Draw(rt, "the answer comes after")) * time.Millisecond
			at := 1000 // a query that never comes
			if rapid.Bool().Draw(rt, "stopped") {
				at = rapid.IntRange(1, 40).Draw(rt, "at query")
			}
			w.side.Inbox.SetWaits(0, patience)
			w.stopped(at, func() {
				over := make(chan *pb.AgentToolResult, 1)
				go func() {
					res, _ := w.side.Hub.AgentTool(w.ctx, c.d, ask)
					over <- res
				}()
				time.Sleep(answers)
				if id, state := state(); state == "open" {
					_ = w.side.Inbox.AnswerQuestion(w.ctx, who.Identity{UserID: "u1", Name: "Ada"}, &pb.QuestionAnswer{Id: id, Answers: []*pb.QuestionAnswerItem{{Chosen: []int32{1}}}})
				}
				for !w.hook.Stopped() {
					select {
					case res := <-over:
						if res != nil {
							came = res.ResultJson + res.Refused
						}
						return
					case <-time.After(time.Millisecond):
					}
				}
				stops++
			})
		}
		_, open := state()
		heard := strings.Count(came, "Blue")
		ms, err := w.q.ListMail(w.ctx, th)
		if err != nil {
			rt.Fatal(err)
		}
		for _, m := range ms {
			heard += strings.Count(string(m.Item), "Blue")
		}
		least := map[string]int{"open": 0, "answered": 1}[open]
		if most := least + min(stops, least); heard < least || heard > most {
			rt.Fatalf("the question is %s after %d stops, and its answer was heard %d times: %s", open, stops, heard, came)
		}
	})
}
