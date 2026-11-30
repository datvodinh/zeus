package forge

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/db/gen/store"
)

// A message names a pull request as [#142](pr:owner/name#142) or by its address on the code host; the apps draw both
// as the same chip (contract 21). Only the project's own pull requests are followed: one elsewhere stays a plain link.

var (
	prLink = regexp.MustCompile(`\[([^\]\n]*)\]\(pr:([A-Za-z0-9_.\-]+/[A-Za-z0-9_.\-]+)#([0-9]{1,9})\)`)
	prURL  = regexp.MustCompile(`https?://([A-Za-z0-9.\-]+(?::[0-9]+)?)/([A-Za-z0-9_.\-]+/[A-Za-z0-9_.\-]+)/pull/([0-9]{1,9})`)
)

// webHost is where pull request addresses point.
func (s *Service) webHost() string {
	if _, host, ok := s.gh.App(); ok {
		return host
	}
	return "github.com"
}

func named(project, repo, number string) key {
	n, _ := strconv.Atoi(number)
	return key{project, repoName(repo), n}
}

// found lists the pull requests a text names.
func (s *Service) found(project, text string) []key {
	if !strings.Contains(text, "](pr:") && !strings.Contains(text, "/pull/") {
		return nil
	}
	var out []key
	add := func(k key) {
		if k.number > 0 && k.repo != "" && !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	for _, m := range prLink.FindAllStringSubmatch(text, -1) {
		add(named(project, m[2], m[3]))
	}
	host := s.webHost()
	for _, m := range prURL.FindAllStringSubmatch(text, -1) {
		if strings.EqualFold(m[1], host) || strings.EqualFold(m[1], "www."+host) {
			add(named(project, m[2], m[3]))
		}
	}
	return out
}

// ours says the pull request is in one of the project's repositories, or one of its threads opened it.
func (s *Service) ours(ctx context.Context, k key) bool {
	if slices.Contains(s.projectRepos(ctx, k.project), k.repo) {
		return true
	}
	_, err := s.q.GetPullRequest(ctx, store.GetPullRequestParams{ProjectID: k.project, Repo: k.repo, Number: int32(k.number)})
	return err == nil
}

// Links checks a message's pull request links: one of the project's reads [#142](pr:…), any other becomes a plain
// link to the code host.
func (s *Service) Links(ctx context.Context, project, text string) string {
	if !strings.Contains(text, "](pr:") {
		return text
	}
	return prLink.ReplaceAllStringFunc(text, func(m string) string {
		sub := prLink.FindStringSubmatch(m)
		k := named(project, sub[2], sub[3])
		if s.ours(ctx, k) {
			return link(k.repo, k.number)
		}
		web := "https://github.com"
		if w, _, ok := s.gh.App(); ok {
			web = w
		}
		u, err := url.JoinPath(web, sub[2], "pull", sub[3])
		if err != nil {
			return sub[1]
		}
		return fmt.Sprintf("[%s](%s)", sub[1], u)
	})
}

// Notice follows the pull requests a text on a chat or thread stream names. It may ask GitHub, so callers that
// cannot wait run it on its own goroutine.
func (s *Service) Notice(ctx context.Context, project, stream, text string) {
	for _, k := range s.found(project, text) {
		if s.ours(ctx, k) {
			s.track(ctx, k, "", stream)
		}
	}
}

// Seen follows the pull requests an event on a stream names: a message's text, or a pull request output (which the
// thread that reported it opened).
func (s *Service) Seen(ctx context.Context, stream string, ev *pb.StreamEvent) {
	var text, opened string
	switch b := ev.Body.(type) {
	case *pb.StreamEvent_ChatMessage:
		text = b.ChatMessage.GetText()
	case *pb.StreamEvent_UserMessage:
		text = b.UserMessage.GetText()
	case *pb.StreamEvent_PeerMessage:
		text = b.PeerMessage.GetText()
	case *pb.StreamEvent_OutputAdded:
		if o := b.OutputAdded.GetOutput(); o.GetKind() == "pr" {
			text, opened = o.GetUrl(), o.GetUrl()
		}
	}
	if !strings.Contains(text, "](pr:") && !strings.Contains(text, "/pull/") {
		return
	}
	go s.seen(context.WithoutCancel(ctx), stream, text, opened != "")
}

func (s *Service) seen(ctx context.Context, stream, text string, opened bool) {
	if p, ok := strings.CutPrefix(stream, "chat:"); ok {
		s.Notice(ctx, p, stream, text)
		return
	}
	id, ok := strings.CutPrefix(stream, "thread:")
	if !ok {
		return
	}
	t, err := s.q.GetThread(ctx, id)
	if err != nil {
		return
	}
	s.NoticeThread(ctx, t, text, opened)
}

// NoticeThread follows the pull requests a thread's text names; opened says the thread made them.
func (s *Service) NoticeThread(ctx context.Context, t store.Thread, text string, opened bool) {
	repos := s.taskRepos(ctx, t)
	by := ""
	if opened {
		by = t.ID
	}
	for _, k := range s.found(t.ProjectID, text) {
		if slices.Contains(repos, k.repo) || s.ours(ctx, k) {
			s.track(ctx, k, by, "thread:"+t.ID)
		}
	}
}
