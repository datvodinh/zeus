package inbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"example.com/app/shared/common/who"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Questions (contract 16): what an agent, the coordinator or policy needs you to answer. One item with one id shows in
// the project chat, its thread and the Inbox; the first answer from any of them wins and folds every copy.

// askQuestion stores a question and shows it everywhere.
func (s *Service) AskQuestion(ctx context.Context, q *pb.Question, runID, approvalID string) (*pb.Question, error) {
	if q.Id == "" {
		q.Id = ids.New("q")
	}
	q.State, q.CreatedMs = "open", time.Now().UnixMilli()
	if q.Project != "" && q.ProjectName == "" {
		if pr, err := s.q.GetProject(ctx, q.Project); err == nil {
			q.ProjectName = pr.Name
		}
	}
	if q.Thread != "" && q.ThreadTitle == "" {
		if t, err := s.q.GetThread(ctx, q.Thread); err == nil {
			q.ThreadTitle = t.Title
		}
	}
	if q.Text == "" && len(q.Items) > 0 {
		q.Text = q.Items[0].Prompt
	}
	b, _ := jsonOut.Marshal(q)
	if _, err := s.q.CreateQuestion(ctx, store.CreateQuestionParams{
		ID: q.Id, ProjectID: q.Project, ThreadID: pgval.PText(q.Thread), RunID: pgval.PText(runID), Source: q.From, ApprovalID: pgval.PText(approvalID), Body: b,
	}); err != nil {
		return nil, err
	}
	s.showQuestion(ctx, q, "question.asked")
	if q.From != "policy" {
		// A confirmation is pushed as its approval.
		go s.host.PushQuestion(q)
	}
	return q, nil
}

// showQuestion puts the question's current state on the Inbox, the project chat and its thread.
func (s *Service) showQuestion(ctx context.Context, q *pb.Question, kind string) {
	ev := func() *pb.StreamEvent {
		return &pb.StreamEvent{Id: "q:" + q.Id, Kind: kind, Body: &pb.StreamEvent_Question{Question: q}}
	}
	s.host.Emit(ctx, eventlog.InboxStream, ev())
	if q.Project != "" {
		s.host.Emit(ctx, eventlog.ChatStream(q.Project), ev())
	}
	if q.Thread != "" {
		s.host.Emit(ctx, eventlog.ThreadStream(q.Thread), ev())
	}
}

func questionOf(row store.Question) *pb.Question {
	q := &pb.Question{}
	_ = jsonIn.Unmarshal(row.Body, q)
	q.State = row.State
	return q
}

func (s *Service) OpenQuestions(ctx context.Context) ([]*pb.Question, error) {
	rows, err := s.q.OpenQuestions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*pb.Question, 0, len(rows))
	for _, r := range rows {
		out = append(out, questionOf(r))
	}
	return out, nil
}

// answerQuestion takes your answer from the chat, a thread or the Inbox.
func (s *Service) AnswerQuestion(ctx context.Context, who who.Identity, ans *pb.QuestionAnswer) error {
	row, err := s.q.GetQuestion(ctx, ans.Id)
	if errors.Is(err, pgx.ErrNoRows) {
		return wire.Errf("not_found", "no such question")
	} else if err != nil {
		return err
	}
	q := questionOf(row)
	if row.State != "open" {
		return wire.Errf("conflict", "already answered")
	}
	if ans.Dismiss {
		return s.dismissQuestion(ctx, who, q, row, ans.From)
	}
	if err := checkAnswers(q, ans.Answers); err != nil {
		return err
	}
	allow := q.From == "policy" && len(ans.Answers) > 0 && len(ans.Answers[0].Chosen) == 1 && ans.Answers[0].Chosen[0] == 0
	if allow && q.Env == "prod" && !s.auth.SteppedUp(ctx, who) {
		return wire.Errf("forbidden", "confirm with your passkey to allow this on production")
	}
	from := ans.From
	switch from {
	case "chat", "inbox", "thread":
	default:
		from = "inbox"
	}
	q.State, q.Answers, q.AnsweredFrom, q.AnsweredBy = "answered", ans.Answers, from, who.Name
	b, _ := jsonOut.Marshal(q)
	if _, err := s.q.SetQuestion(ctx, store.SetQuestionParams{ID: q.Id, State: "answered", Body: b}); err != nil {
		return wire.Errf("conflict", "already answered")
	}
	if q.From == "policy" && row.ApprovalID.Valid {
		decision := "deny"
		if allow {
			decision = "allow"
		}
		if err := s.Resolve(ctx, who, &pb.ApprovalResolve{Id: row.ApprovalID.String, Decision: decision, Scope: "once"}); err != nil {
			s.logger.Warn("confirmation", "question", q.Id, "err", err)
		}
	}
	s.host.Audit(ctx, who.UserID, "question.answer", map[string]string{"id": q.Id, "from": from, "source": q.From})
	s.showQuestion(ctx, q, "question.answered")
	s.deliverAnswer(ctx, q, who, row)
	return nil
}

func checkAnswers(q *pb.Question, answers []*pb.QuestionAnswerItem) error {
	if len(answers) == 0 {
		return bad("no answer")
	}
	if len(answers) > len(q.Items) && (len(q.Items) != 0 || len(answers) != 1) {
		return bad("more answers than questions")
	}
	for i, a := range answers {
		text := strings.TrimSpace(a.Text)
		if len(a.Chosen) == 0 && text == "" {
			return bad("answer %d is empty", i+1)
		}
		if text != "" && !q.AllowText && len(q.Items) > 0 {
			return bad("this question takes one of its options")
		}
		if i >= len(q.Items) {
			continue
		}
		it := q.Items[i]
		if len(a.Chosen) > 1 && !it.Multi {
			return bad("question %d takes one option", i+1)
		}
		for _, c := range a.Chosen {
			if c < 0 || int(c) >= len(it.Options) {
				return bad("no such option")
			}
		}
	}
	return nil
}

// answerWords puts your answers in plain words for the agent or the coordinator.
func answerWords(q *pb.Question) string {
	var b strings.Builder
	for i, a := range q.Answers {
		prompt := q.Text
		var it *pb.QuestionItem
		if i < len(q.Items) {
			it = q.Items[i]
			prompt = it.Prompt
		}
		var picks []string
		for _, c := range a.Chosen {
			if it != nil && int(c) < len(it.Options) {
				picks = append(picks, it.Options[c].Label)
			}
		}
		fmt.Fprintf(&b, "%q: ", prompt)
		switch {
		case len(picks) > 0 && strings.TrimSpace(a.Text) != "":
			fmt.Fprintf(&b, "%s (%s)", strings.Join(picks, ", "), strings.TrimSpace(a.Text))
		case len(picks) > 0:
			b.WriteString(strings.Join(picks, ", "))
		default:
			b.WriteString(strings.TrimSpace(a.Text))
		}
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

// answersJSON is what ask_user returns: each question with the labels chosen and your words.
func answersJSON(q *pb.Question) []map[string]any {
	var out []map[string]any
	for i, a := range q.Answers {
		m := map[string]any{"text": strings.TrimSpace(a.Text)}
		if i < len(q.Items) {
			it := q.Items[i]
			m["question"] = it.Prompt
			var picks []string
			for _, c := range a.Chosen {
				if int(c) < len(it.Options) {
					picks = append(picks, it.Options[c].Label)
				}
			}
			m["chosen"] = picks
		}
		out = append(out, m)
	}
	return out
}

// deliverAnswer hands the answer to whoever asked: a waiting ask_user call, the thread as your message, or the
// coordinator.
func (s *Service) deliverAnswer(ctx context.Context, q *pb.Question, who who.Identity, _ store.Question) {
	switch q.From {
	case "coordinator":
		s.host.Wake(ctx, q.Project, "decision.answered", envelope("decision.answered", q.Id, "human", "principal", who.Name, "Answered: "+answerWords(q)))
		return
	case "policy":
		// The approval carried the decision; your own words also reach the thread.
		var words []string
		for _, a := range q.Answers {
			if t := strings.TrimSpace(a.Text); t != "" {
				words = append(words, t)
			}
		}
		if q.Thread != "" && len(words) > 0 {
			s.host.Deliver(ctx, q.Thread, "About "+q.Detail+": "+strings.Join(words, " "), "human", false)
		}
		return
	}
	if s.handWaiting(q) {
		return
	}
	if q.Thread != "" {
		s.host.Deliver(ctx, q.Thread, "The person answered your question:\n"+answerWords(q), "human", false)
	}
}

// handWaiting gives the question to the ask_user call still waiting on it, if there is one.
func (s *Service) handWaiting(q *pb.Question) bool {
	s.mu.Lock()
	ch := s.questionWaits[q.Id]
	delete(s.questionWaits, q.Id)
	s.mu.Unlock()
	if ch == nil {
		return false
	}
	select {
	case ch <- q:
		return true
	default:
		return false
	}
}

// closeQuestions closes a thread's open questions (it was resolved); every copy folds.
func (s *Service) CloseQuestions(ctx context.Context, thread string) {
	rows, err := s.q.OpenQuestionsForThread(ctx, pgval.PText(thread))
	if err != nil {
		return
	}
	for _, r := range rows {
		q := questionOf(r)
		q.State = "closed"
		b, _ := jsonOut.Marshal(q)
		if _, err := s.q.SetQuestion(ctx, store.SetQuestionParams{ID: q.Id, State: "closed", Body: b}); err == nil {
			s.showQuestion(ctx, q, "question.answered")
		}
	}
}

// foldPolicyQuestion: a confirmation's approval was decided (or expired) elsewhere; its question folds too.
func (s *Service) foldPolicyQuestion(ctx context.Context, approvalID, status, by string) bool {
	row, err := s.q.QuestionByApproval(ctx, pgval.PText(approvalID))
	if err != nil {
		return false
	}
	if row.State != "open" {
		return true
	}
	q := questionOf(row)
	chosen := int32(1)
	if status == "allowed" {
		chosen = 0
	}
	q.State, q.AnsweredBy = "answered", by
	if status == "expired" {
		q.State = "closed"
	} else if len(q.Answers) == 0 {
		q.Answers = []*pb.QuestionAnswerItem{{Chosen: []int32{chosen}}}
	}
	b, _ := jsonOut.Marshal(q)
	if _, err := s.q.SetQuestion(ctx, store.SetQuestionParams{ID: q.Id, State: q.State, Body: b}); err == nil {
		s.showQuestion(ctx, q, "question.answered")
	}
	return true
}

// confirmQuestion turns a step on the short list into a question from policy, linked to its approval.
func (s *Service) confirmQuestion(ctx context.Context, ap *pb.Approval, runID string) {
	prompt := ap.Why
	if prompt == "" {
		prompt = "Allow this step?"
	}
	q := &pb.Question{
		Id: ap.Question, Project: ap.Project, ProjectName: ap.ProjectName, Thread: ap.Thread, ThreadTitle: ap.ThreadTitle, From: "policy",
		Action: ap.Action, Detail: ap.Detail, Env: ap.Env, AllowText: true,
		Items: []*pb.QuestionItem{{Prompt: prompt, Recommended: -1, Options: []*pb.QuestionOption{
			{Label: "Allow", Detail: "Run it once"}, {Label: "Don't allow", Detail: "The agent stops this step and says what it needs"},
		}}},
	}
	if _, err := s.AskQuestion(ctx, q, runID, ap.Id); err != nil {
		s.logger.Warn("confirmation question", "err", err)
	}
}

// ---------- ask_user, request_decision, message_coordinator ----------

// questionItems reads 1 to 4 questions from a tool's arguments.
func QuestionItems(raw any) ([]*pb.QuestionItem, error) {
	b, _ := json.Marshal(raw)
	var in []struct {
		Question    string `json:"question"`
		Prompt      string `json:"prompt"`
		Header      string `json:"header"`
		Multi       bool   `json:"multi"`
		MultiSelect bool   `json:"multiSelect"`
		Recommended *int   `json:"recommended"`
		Options     []json.RawMessage
	}
	if err := json.Unmarshal(b, &in); err != nil || len(in) == 0 {
		return nil, bad("questions is a list of 1 to 4 questions")
	}
	if len(in) > 4 {
		return nil, bad("at most 4 questions at a time")
	}
	var out []*pb.QuestionItem
	for i, q := range in {
		prompt := strings.TrimSpace(q.Prompt + q.Question)
		if prompt == "" {
			return nil, bad("question %d has no text", i+1)
		}
		it := &pb.QuestionItem{Prompt: prompt, Header: q.Header, Multi: q.Multi || q.MultiSelect, Recommended: -1}
		for _, o := range q.Options {
			var opt struct {
				Label       string `json:"label"`
				Detail      string `json:"detail"`
				Description string `json:"description"`
			}
			if json.Unmarshal(o, &opt) != nil {
				var label string
				_ = json.Unmarshal(o, &label)
				opt.Label = label
			}
			if strings.TrimSpace(opt.Label) == "" {
				continue
			}
			it.Options = append(it.Options, &pb.QuestionOption{Label: strings.TrimSpace(opt.Label), Detail: strings.TrimSpace(opt.Detail + opt.Description)})
		}
		if len(it.Options) < 2 || len(it.Options) > 4 {
			return nil, bad("question %d needs 2 to 4 options", i+1)
		}
		if q.Recommended != nil && *q.Recommended >= 0 && *q.Recommended < len(it.Options) {
			it.Recommended = int32(*q.Recommended)
		} else {
			for j, o := range it.Options {
				if before, ok := strings.CutSuffix(o.Label, "(Recommended)"); ok {
					o.Label = strings.TrimSpace(before)
					it.Recommended = int32(j)
				}
			}
		}
		out = append(out, it)
	}
	return out, nil
}

// askUser is the agent tool: the question goes to you, and the call waits a little for a quick answer.
func (s *Service) AskUser(ctx context.Context, r store.Run, t store.Thread, args map[string]any) (string, error) {
	items, err := QuestionItems(args["questions"])
	if err != nil {
		return "", err
	}
	allowText := true
	if v, ok := args["allow_text"].(bool); ok {
		allowText = v
	}
	ch := make(chan *pb.Question, 1)
	q := &pb.Question{Project: t.ProjectID, Thread: t.ID, ThreadTitle: t.Title, From: "agent", Items: items, AllowText: allowText, Id: ids.New("q")}
	s.mu.Lock()
	if s.questionWaits == nil {
		s.questionWaits = map[string]chan *pb.Question{}
	}
	s.questionWaits[q.Id] = ch
	s.mu.Unlock()
	if _, err := s.AskQuestion(ctx, q, r.ID, ""); err != nil {
		return "", err
	}
	s.host.Wake(ctx, t.ProjectID, "question", envelope("question", q.Id, "thread", "relay", t.Title, answerless(q)))
	timer := time.NewTimer(s.cfg.QuestionWait)
	defer timer.Stop()
	out := func(v any) (string, error) { b, err := json.Marshal(v); return string(b), err }
	select {
	case got := <-ch:
		if got.State == "closed" {
			return out(map[string]any{"dismissed": true, "note": dismissedNote})
		}
		return out(map[string]any{"answers": answersJSON(got)})
	case <-timer.C:
	case <-ctx.Done():
	}
	s.mu.Lock()
	delete(s.questionWaits, q.Id)
	s.mu.Unlock()
	return out(map[string]any{
		"pending": true, "question": q.Id,
		"note": "No answer yet. Go on with what does not depend on it; the answer arrives later as a message from the person.",
	})
}

// answerless is a question in one line for the coordinator's wake.
func answerless(q *pb.Question) string {
	var parts []string
	for _, it := range q.Items {
		var labels []string
		for _, o := range it.Options {
			labels = append(labels, o.Label)
		}
		parts = append(parts, it.Prompt+" ("+strings.Join(labels, " / ")+")")
	}
	if len(parts) == 0 {
		return q.Text
	}
	return strings.Join(parts, "; ")
}
