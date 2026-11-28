package kit

import (
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

func QuestionIn(app *stack.App, stream string, f func(*pb.Question) bool) *pb.Question {
	var got *pb.Question
	for _, ev := range app.Events(stream) {
		if q := ev.GetQuestion(); q != nil && f(q) {
			got = q
		}
	}
	return got
}

func WaitQuestion(t *testing.T, app *stack.App, stream, what string, f func(*pb.Question) bool) *pb.Question {
	t.Helper()
	var q *pb.Question
	stack.Eventually(t, 30*time.Second, what, func() bool {
		q = QuestionIn(app, stream, f)
		return q != nil
	})
	return q
}

func Answer(app *stack.App, id, from string, answers ...*pb.QuestionAnswerItem) error {
	_, err := app.Try(&pb.Request_QuestionAnswer{QuestionAnswer: &pb.QuestionAnswer{Id: id, Answers: answers, From: from}})
	return err
}
