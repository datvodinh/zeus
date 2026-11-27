package broker

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/store"
	"example.com/app/services/internal/common/wire"
)

// Projects as a chat list (contract 18): each project is a row with its Mochi, its last message, unread and
// open-question counts and its flags. The rows live on the `projects` stream: project.changed carries the whole row,
// at most once a second per project.

const projectsStream = "projects"

// pickAvatar gives a new project the first look from its id's hash that no other project wears, on a fill from the
// same hash; once all twelve looks are taken, the first look and fill no project has, else the hashed one.
func (s *Server) pickAvatar(ctx context.Context, id string) string {
	used, usedLook := map[string]bool{}, map[string]bool{}
	if rows, err := s.q.ProjectAvatars(ctx); err == nil {
		for _, r := range rows {
			used[r.Avatar] = true
			usedLook[avatarLook(r.Avatar)] = true
		}
	}
	var looks []string
	for _, a := range projectAvatars {
		if !slices.Contains(looks, avatarLook(a)) {
			looks = append(looks, avatarLook(a))
		}
	}
	h := fnv32(id)
	start, fill := int(h%uint32(len(looks))), int(h/uint32(len(looks))%uint32(len(projectAvatars)/len(looks)))+1
	for i := range looks {
		if l := looks[(start+i)%len(looks)]; !usedLook[l] {
			return fmt.Sprintf("%s-%d", l, fill)
		}
	}
	for i := range projectAvatars {
		if k := projectAvatars[(start+i)%len(projectAvatars)]; !used[k] {
			return k
		}
	}
	return projectAvatars[start]
}

// avatarLook is the mascot's look without its fill: "glasses-2" is "glasses".
func avatarLook(a string) string {
	if i := strings.LastIndex(a, "-"); i > 0 {
		return a[:i]
	}
	return a
}

func fnv32(s string) uint32 {
	h := uint32(0x811c9dc5)
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 0x01000193
	}
	return h
}

func checkAvatar(a string) error {
	if a != "" && !slices.Contains(projectAvatars, a) {
		return bad("unknown project avatar %s", a)
	}
	return nil
}

// assignAvatars gives every project made before avatars existed its own, in creation order.
func (s *Server) assignAvatars(ctx context.Context) {
	rows, err := s.q.ListProjects(ctx)
	if err != nil {
		return
	}
	for _, r := range rows {
		if r.Avatar == "" {
			_ = s.q.SetProjectAvatar(ctx, store.SetProjectAvatarParams{ID: r.ID, Avatar: s.pickAvatar(ctx, r.ID)})
		}
	}
}

// projectRow is the whole row of one project, as project.list and project.changed send it.
func (s *Server) projectRow(ctx context.Context, p store.Project) *pb.Project {
	out := projectPB(p, 0)
	out.NeedsYou, _ = s.q.CountNeedsYouIn(ctx, p.ID)
	out.OpenThreads, _ = s.q.CountOpenThreadsIn(ctx, p.ID)
	out.ActiveThreads, _ = s.q.CountActiveThreadsIn(ctx, p.ID)
	out.OpenQuestions, _ = s.q.CountOpenQuestionsIn(ctx, p.ID)
	out.Unread, _ = s.q.CountUnread(ctx, store.CountUnreadParams{Stream: eventlog.ChatStream(p.ID), After: p.ReadSeq})
	out.LastMessage = s.lastMessage(ctx, p.ID)
	return out
}

func projectPB(p store.Project, needsYou int32) *pb.Project {
	return &pb.Project{Id: p.ID, Name: p.Name, Instructions: p.Instructions, CreatedMs: ms(p.CreatedAt), NeedsYou: needsYou, Repos: p.Repos,
		Machines: p.Machines, Env: p.Env, SessionVisibility: p.SessionVisibility, Icon: p.Icon, Color: p.Color,
		Avatar: p.Avatar, Pinned: p.Pinned, Muted: p.Muted, Archived: p.Archived}
}

// lastMessage is the latest post in the project chat as a plain preview: a message (streamed pieces put back
// together) or a question that was asked there.
func (s *Server) lastMessage(ctx context.Context, project string) *pb.LastMessage {
	evs, err := s.log.Last(ctx, eventlog.ChatStream(project), []string{"chat.message", "question.asked"}, 200)
	if err != nil || len(evs) == 0 {
		return nil
	}
	sort.Slice(evs, func(i, j int) bool { return evs[i].Seq < evs[j].Seq })
	last := evs[len(evs)-1]
	if q := last.GetQuestion(); q != nil {
		from := "thread"
		if q.From == "coordinator" {
			from = "coordinator"
		}
		text := q.Text
		if len(q.Items) > 0 {
			text = q.Items[0].Prompt
		}
		return &pb.LastMessage{Text: preview(text, 0), From: from, Thread: q.Thread, ThreadTitle: q.ThreadTitle, AtMs: last.TsMs}
	}
	var text strings.Builder
	var first *pb.ChatMessage
	for _, ev := range evs {
		cm := ev.GetChatMessage()
		if ev.Id != last.Id || cm == nil {
			continue
		}
		if first == nil {
			first = cm
		}
		if !cm.Append {
			text.Reset()
		}
		text.WriteString(cm.Text)
	}
	if first == nil {
		return nil
	}
	from := "coordinator"
	switch first.Author {
	case "human":
		from = "user"
	case "thread":
		from = "thread"
	}
	return &pb.LastMessage{Text: preview(text.String(), len(first.Files)), From: from, Thread: first.Thread, ThreadTitle: first.ThreadTitle, AtMs: last.TsMs}
}

var (
	mdLink    = regexp.MustCompile(`\[([^\]\n]*)\]\([^)\s]*\)`)
	mdMarks   = regexp.MustCompile("(\\*\\*|__|`+|^#+\\s*|^>\\s*|^[-*+]\\s+)")
	spaceRuns = regexp.MustCompile(`\s+`)
)

// preview turns a post into the row's plain text: links become their titles, Markdown marks go, at most 140
// characters. A post with only files says how many.
func preview(text string, files int) string {
	lines := strings.Split(mdLink.ReplaceAllString(text, "$1"), "\n")
	for i, l := range lines {
		lines[i] = mdMarks.ReplaceAllString(strings.TrimSpace(l), "")
	}
	t := strings.TrimSpace(spaceRuns.ReplaceAllString(strings.Join(lines, " "), " "))
	if t == "" && files > 0 {
		if files == 1 {
			return "1 file"
		}
		return itoa(files) + " files"
	}
	if r := []rune(t); len(r) > 140 {
		t = strings.TrimSpace(string(r[:139])) + "…"
	}
	return t
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}

// projectList answers project.list: the rows, pinned first, then by the latest message; archived ones on request.
func (s *Server) projectList(ctx context.Context, archived bool) (*pb.Projects, error) {
	rows, err := s.q.ListProjects(ctx)
	if err != nil {
		return nil, err
	}
	out := &pb.Projects{}
	for _, r := range rows {
		if r.Archived != archived {
			continue
		}
		out.Projects = append(out.Projects, s.projectRow(ctx, store.Project{ID: r.ID, Name: r.Name, Instructions: r.Instructions,
			CreatedAt: r.CreatedAt, Repos: r.Repos, Machines: r.Machines, Env: r.Env, SessionVisibility: r.SessionVisibility,
			Icon: r.Icon, Color: r.Color, Avatar: r.Avatar, Pinned: r.Pinned, Muted: r.Muted, Archived: r.Archived, ReadSeq: r.ReadSeq}))
	}
	sort.SliceStable(out.Projects, func(i, j int) bool {
		a, b := out.Projects[i], out.Projects[j]
		if a.Pinned != b.Pinned {
			return a.Pinned
		}
		return latest(a) > latest(b)
	})
	return out, nil
}

func latest(p *pb.Project) int64 {
	if p.LastMessage != nil && p.LastMessage.AtMs > 0 {
		return p.LastMessage.AtMs
	}
	return p.CreatedMs
}

func (s *Server) setProjectFlags(ctx context.Context, who auth.Identity, f *pb.ProjectFlags) (*pb.Project, error) {
	p, err := s.q.GetProject(ctx, f.Id)
	if err != nil {
		return nil, wire.Errf("not_found", "no such project")
	}
	pinned, muted, archived := p.Pinned, p.Muted, p.Archived
	if f.Pinned != nil {
		pinned = *f.Pinned
	}
	if f.Muted != nil {
		muted = *f.Muted
	}
	if f.Archived != nil {
		archived = *f.Archived
	}
	p, err = s.q.SetProjectFlags(ctx, store.SetProjectFlagsParams{ID: f.Id, Pinned: pinned, Muted: muted, Archived: archived})
	if err != nil {
		return nil, err
	}
	s.audit(ctx, who.UserID, "project.flags", map[string]string{"id": p.ID})
	s.projectChanged(ctx, p.ID, true)
	return s.projectRow(ctx, p), nil
}

func (s *Server) readProject(ctx context.Context, r *pb.ProjectRead) error {
	if _, err := s.q.GetProject(ctx, r.Project); err != nil {
		return wire.Errf("not_found", "no such project")
	}
	if err := s.q.SetProjectRead(ctx, store.SetProjectReadParams{ID: r.Project, ReadSeq: int64(r.Seq)}); err != nil {
		return err
	}
	s.projectChanged(ctx, r.Project, true)
	return nil
}

// rowPacer sends a project's row at most once a second, the latest state winning.
type rowPacer struct {
	mu      sync.Mutex
	last    map[string]time.Time
	pending map[string]bool
}

// projectChanged puts the project's row on the projects stream: now when the last one went out over a second ago
// (or at once when asked), else once that second is up.
func (s *Server) projectChanged(ctx context.Context, project string, now bool) {
	p := &s.rows
	p.mu.Lock()
	if p.last == nil {
		p.last, p.pending = map[string]time.Time{}, map[string]bool{}
	}
	wait := time.Second - time.Since(p.last[project])
	if !now && wait > 0 {
		if !p.pending[project] {
			p.pending[project] = true
			time.AfterFunc(wait, func() {
				p.mu.Lock()
				delete(p.pending, project)
				p.mu.Unlock()
				s.projectChanged(context.WithoutCancel(ctx), project, true)
			})
		}
		p.mu.Unlock()
		return
	}
	p.last[project] = time.Now()
	p.mu.Unlock()
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return
	}
	s.emit(ctx, projectsStream, &pb.StreamEvent{Id: "p:" + project, Kind: "project.changed",
		Body: &pb.StreamEvent_ProjectChanged{ProjectChanged: &pb.ProjectChanged{Project: s.projectRow(ctx, pr)}}})
}
