package artifacts

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

const (
	commentMax = 2000
	labelMax   = 120
	anchorMax  = 200
	// agentHourMax is the comments one artifact sends to its thread in an hour, so comments cannot run an agent
	// without end; past it a comment is still kept for people.
	agentHourMax = 30
)

var anchorKinds = []string{"slide:", "row:", "node:", "section:", "item:"}

// validAnchor: the whole artifact (""), or a slide, row, box, section or item, on one line.
func validAnchor(a string) bool {
	if a == "" {
		return true
	}
	if len(a) > anchorMax || strings.ContainsAny(a, "\n\r") {
		return false
	}
	for _, k := range anchorKinds {
		if rest, ok := strings.CutPrefix(a, k); ok && rest != "" {
			return true
		}
	}
	return false
}

func oneLine(s string, most int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > most {
		s = string([]rune(s)[:most])
	}
	return s
}

func checkText(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", bad("a comment has words")
	}
	if utf8.RuneCountInString(text) > commentMax {
		return "", bad("a comment is at most %d characters", commentMax)
	}
	return text, nil
}

// CommentPB is a comment as the apps see it.
func CommentPB(c store.ArtifactComment) *pb.ArtifactComment {
	return &pb.ArtifactComment{
		Id: c.ID, Project: c.ProjectID, Artifact: c.Name, Version: c.Version, Anchor: c.Anchor, Label: c.Label,
		Text: c.Body, Author: c.Author, AuthorName: c.AuthorName, ReplyTo: c.ReplyTo, Thread: c.ThreadID,
		ToAgent: c.ToAgent, Answered: c.Answered, AnsweredIn: c.AnsweredIn, CreatedMs: pgval.Ms(c.CreatedAt),
	}
}

// tell puts a comment in the project's chat stream, one id a comment, so its answer replaces it.
func (s *Service) tell(ctx context.Context, c store.ArtifactComment) {
	s.host.Emit(ctx, eventlog.ChatStream(c.ProjectID), &pb.StreamEvent{
		Id: "cm:" + c.ID, Body: &pb.StreamEvent_ArtifactComment{ArtifactComment: &pb.ArtifactCommented{Comment: CommentPB(c)}},
	})
}

// Comment keeps your comment on an artifact and tells the apps; sent to the agent, it is also a message to the
// thread that made the artifact, at most agentHourMax an hour an artifact.
func (s *Service) Comment(ctx context.Context, person string, req *pb.ArtifactCommentPost) (*pb.ArtifactComment, error) {
	text, err := checkText(req.GetText())
	if err != nil {
		return nil, err
	}
	anchor := strings.TrimSpace(req.GetAnchor())
	if !validAnchor(anchor) {
		return nil, bad("a comment pins to a slide, row, node, section or item, or to the whole artifact")
	}
	a, err := s.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: req.GetProject(), Name: req.GetName()})
	if err != nil {
		return nil, notFound(err, "the project has no artifact "+req.GetName())
	}
	version := req.GetVersion()
	if version < 1 || version > a.Version {
		version = a.Version
	}
	if req.GetToAgent() {
		if a.ThreadID == "" {
			return nil, bad("no thread made %s: keep this as a comment", a.Title)
		}
		since := pgval.Tsz(s.now().Add(-time.Hour))
		if n, err := s.q.CommentsToAgentSince(ctx, store.CommentsToAgentSinceParams{ProjectID: a.ProjectID, Name: a.Name, CreatedAt: since}); err == nil && n >= agentHourMax {
			return nil, wire.Errf("too_many", "%s took %d comments for the agent in the last hour: keep this one as a comment, or send it later", a.Title, n)
		}
	}
	c, err := s.q.InsertArtifactComment(ctx, store.InsertArtifactCommentParams{
		ID: ids.New("cm"), ProjectID: a.ProjectID, Name: a.Name, Version: version, Anchor: anchor,
		Label: oneLine(req.GetLabel(), labelMax), Body: text, Author: "human", AuthorName: person, ToAgent: req.GetToAgent(),
	})
	if err != nil {
		return nil, err
	}
	s.tell(ctx, c)
	if c.ToAgent {
		s.wakeOwner(ctx, a, c)
	}
	s.host.Audit(ctx, person, "artifact.comment", map[string]any{"project": a.ProjectID, "name": a.Name, "comment": c.ID, "to_agent": c.ToAgent})
	return CommentPB(c), nil
}

// wakeOwner shows the comment on the thread's page as the person's message and hands it to the agent with what it
// needs to answer: the comment's id, the version and the tools.
func (s *Service) wakeOwner(ctx context.Context, a store.Artifact, c store.ArtifactComment) {
	where := a.Title
	if c.Label != "" && c.Label != a.Title {
		where += " · " + c.Label
	}
	s.host.Emit(ctx, eventlog.ThreadStream(a.ThreadID), &pb.StreamEvent{
		Id: "cm:" + c.ID, Body: &pb.StreamEvent_UserMessage{UserMessage: &pb.UserMessage{Text: "On " + where + ": " + c.Body, AuthorName: c.AuthorName}},
	})
	on := ""
	if c.Label != "" {
		on = ", on " + c.Label
	}
	msg := fmt.Sprintf("%s commented on your artifact %q (%s), v%d%s (comment %s):\n%s\n\n"+
		"Make the change on the live version (artifact_get %s), publish it with artifact_publish (artifact %s, base the live version), "+
		"then answer with artifact_reply comment=%s. If nothing should change, answer and say why. artifact_comments lists every comment on it.",
		c.AuthorName, a.Title, a.Name, c.Version, on, c.ID, c.Body, a.Name, a.Name, c.ID)
	s.host.Deliver(ctx, a.ThreadID, msg, "human", false)
}

// Reply is the thread's answer to a comment on its artifact: kept as a comment that names it, the comment
// answered, and the version that addressed it when the thread published one since the comment.
func (s *Service) Reply(ctx context.Context, t store.Thread, comment, text string) (*pb.ArtifactComment, error) {
	text, err := checkText(text)
	if err != nil {
		return nil, err
	}
	c, err := s.q.GetArtifactComment(ctx, comment)
	if err != nil || c.ProjectID != t.ProjectID {
		return nil, wire.Errf("not_found", "no comment %s on this project's artifacts: artifact_comments lists them", comment)
	}
	if c.Author != "human" {
		return nil, bad("%s is an answer: answer the person's comment it names, %s", comment, c.ReplyTo)
	}
	a, err := s.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: c.ProjectID, Name: c.Name})
	if err != nil {
		return nil, notFound(err, "the project has no artifact "+c.Name)
	}
	if a.ThreadID != t.ID {
		return nil, wire.Errf("forbidden", "only the thread that made %s answers its comments", a.Name)
	}
	in := int32(0)
	if a.Version > c.Version {
		in = a.Version
	}
	r, err := s.q.InsertArtifactComment(ctx, store.InsertArtifactCommentParams{
		ID: ids.New("cm"), ProjectID: c.ProjectID, Name: c.Name, Version: a.Version, Anchor: c.Anchor, Label: c.Label,
		Body: text, Author: "agent", AuthorName: t.Title, ReplyTo: c.ID, ThreadID: t.ID,
	})
	if err != nil {
		return nil, err
	}
	if answered, err := s.q.AnswerArtifactComment(ctx, store.AnswerArtifactCommentParams{ID: c.ID, AnsweredIn: in}); err == nil {
		s.tell(ctx, answered)
	}
	s.tell(ctx, r)
	return CommentPB(r), nil
}

// RunComment is one comment as artifact_comments shows it to a run, with its answers.
type RunComment struct {
	ID       string      `json:"comment"`
	Version  int32       `json:"version"`
	On       string      `json:"on,omitempty"`
	By       string      `json:"by"`
	Text     string      `json:"text"`
	ToAgent  bool        `json:"sent_to_agent"`
	Answered bool        `json:"answered"`
	Answers  []RunAnswer `json:"answers,omitempty"`
}

// RunAnswer is a thread's answer to a comment.
type RunAnswer struct {
	By      string `json:"by"`
	Text    string `json:"text"`
	Version int32  `json:"version"`
}

// Comments are an artifact's comments for a run, oldest first, each with its answers.
func (s *Service) Comments(ctx context.Context, project, name string) ([]RunComment, error) {
	if _, err := s.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: project, Name: name}); err != nil {
		return nil, notFound(err, "the project has no artifact "+name)
	}
	rows, err := s.q.ListArtifactComments(ctx, store.ListArtifactCommentsParams{ProjectID: project, Name: name})
	if err != nil {
		return nil, err
	}
	out := []RunComment{}
	at := map[string]int{}
	for _, c := range rows {
		if c.ReplyTo != "" {
			if i, ok := at[c.ReplyTo]; ok {
				out[i].Answers = append(out[i].Answers, RunAnswer{By: c.AuthorName, Text: c.Body, Version: c.Version})
			}
			continue
		}
		at[c.ID] = len(out)
		out = append(out, RunComment{ID: c.ID, Version: c.Version, On: c.Label, By: c.AuthorName, Text: c.Body, ToAgent: c.ToAgent, Answered: c.Answered})
	}
	return out, nil
}
