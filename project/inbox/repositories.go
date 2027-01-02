package inbox

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// A project asks before its agents read a repository beside its own: one question with the action RepositoryAction
// for all it needs, whose detail is the repositories, one a line. An Allow adds just those to the project's list.

// RepositoryAction is the action of a question that asks to read repositories.
const RepositoryAction = "repository"

// The options of a repository question, in this order.
const (
	RepositoryYes = 0
	RepositoryNo  = 1
)

// maxRepositories is how many repositories one question may name: a monorepo's submodules fit in one.
const maxRepositories = 50

// repositoriesDeleted is what the coordinator hears when you delete its ask to read repositories.
const repositoriesDeleted = "Deleted without an answer: the repositories are not added. Do not ask for them again unless the person brings it up."

func repositoriesOf(q *pb.Question) []string { return strings.Split(q.Detail, "\n") }

// RequestRepositories is the coordinator's request_repository tool: it asks you once to let the project read all the
// repositories named. One you refused is not asked for again until you have written in the chat since.
func (s *Service) RequestRepositories(ctx context.Context, project string, names []string, why string) (map[string]any, error) {
	if len(names) == 0 || len(names) > maxRepositories {
		return nil, bad("repositories is a list of 1 to %d repositories, each owner/name", maxRepositories)
	}
	s.repositories.Lock()
	defer s.repositories.Unlock()
	asks, err := s.asksAbout(ctx, project, RepositoryAction)
	if err != nil {
		return nil, err
	}
	pr, err := s.q.GetProject(ctx, project) // after the asks: what an answer allows is stored with it
	if err != nil {
		return nil, wire.Missing(err, "no such project")
	}
	var ask []string
	skipped := map[string]string{}
	for _, name := range names {
		repo := s.host.RepositoryName(name)
		if repo == "" {
			return nil, bad("a repository is owner/name, not %q", name)
		}
		open, no := s.askedToRead(ctx, project, asks, repo)
		switch {
		case repo == pr.Repository || slices.Contains(pr.Readable, repo):
			skipped[repo] = "already allowed"
		case open:
			skipped[repo] = "already asked: the person has not answered yet"
		case no:
			skipped[repo] = "the person said no: ask again only when they bring it up"
		case !slices.Contains(ask, repo):
			ask = append(ask, repo)
		}
	}
	ask, err = s.reached(ctx, ask, skipped)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"asked": ask, "skipped": skipped}
	if len(ask) == 0 {
		return out, nil
	}
	q, err := s.AskQuestion(ctx, repositoryQuestion(pr, ask, why), "", "")
	if err != nil {
		return nil, err
	}
	out["question"] = q.Id
	out["note"] = "The person answers in the app; the answer arrives as a wake. Until then the project cannot read them."
	return out, nil
}

func repositoryQuestion(pr store.Project, repos []string, why string) *pb.Question {
	prompt := "Let this project read " + repos[0] + "?"
	if len(repos) > 1 {
		prompt = fmt.Sprintf("Let this project read %d repositories?", len(repos))
	}
	if why = strings.Join(strings.Fields(why), " "); why != "" {
		prompt += " " + why
	}
	return &pb.Question{
		Project: pr.ID, ProjectName: pr.Name, From: "coordinator", Action: RepositoryAction, AllowText: true, Detail: strings.Join(repos, "\n"),
		Items: []*pb.QuestionItem{{
			Prompt: prompt, Header: "Repositories", Recommended: -1,
			Options: []*pb.QuestionOption{
				{Label: "Allow", Detail: "Every thread in " + pr.Name + " may read, never push"},
				{Label: "Don't Allow"},
			},
		}},
	}
}

// askedToRead says whether an ask for repo is open, and whether your last word on it was no with nothing written since.
func (s *Service) askedToRead(ctx context.Context, project string, asks []machineAsk, repo string) (open, no bool) {
	for _, q := range asks {
		switch {
		case !slices.Contains(repositoriesOf(q.Question), repo):
		case q.State == "open":
			open = true
		case q.AnsweredFrom != "":
			no = (q.State == "closed" || picked(q.Question, 0) == RepositoryNo) && !s.spokeSince(ctx, project, q.answered)
		}
	}
	return open, no
}

// reached keeps the repositories the GitHub App reads for this workspace, and says in skipped why one is left out.
func (s *Service) reached(ctx context.Context, repos []string, skipped map[string]string) ([]string, error) {
	errs := make([]error, len(repos))
	slots := make(chan struct{}, 8)
	var wg sync.WaitGroup
	for i, repo := range repos {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			errs[i] = s.host.Readable(ctx, repo)
		})
	}
	wg.Wait()
	out := []string{}
	for i, repo := range repos {
		if errs[i] == nil {
			out = append(out, repo)
			continue
		}
		e, ok := errors.AsType[*wire.Error](errs[i])
		if !ok || e.Code != "repository_unreachable" {
			return nil, errs[i]
		}
		skipped[repo] = e.Message
	}
	return out, nil
}

// answerRepositories takes your answer to a repository question. Only a plain Allow adds them: with words beside it
// you may mean some of them, so the coordinator reads the words and asks again.
func (s *Service) answerRepositories(ctx context.Context, who who.Identity, q *pb.Question, ans *pb.QuestionAnswer) error {
	if err := checkAnswers(q, ans.Answers); err != nil {
		return err
	}
	q.State, q.Answers, q.AnsweredFrom, q.AnsweredBy = "answered", ans.Answers, answeredFrom(ans.From), who.Name
	repos, words := repositoriesOf(q), strings.TrimSpace(ans.Answers[0].Text)
	allowed := picked(q, 0) == RepositoryYes && words == ""
	hears := "About reading " + strings.Join(repos, ", ") + ": "
	switch {
	case allowed:
		hears += "allowed. Every thread can read them now; tell the threads that waited for them."
	case words != "":
		hears += "nothing is added yet. The person wrote: " + words + "\nIf they want only some of them, ask again for just those."
	default:
		hears += "not allowed. Do not ask for them again unless the person brings it up."
	}
	over, err := s.settle(ctx, who, q, hears, nil, func(tx *store.Queries) error {
		if !allowed {
			return nil
		}
		_, err := tx.SetProjectReadable(ctx, store.SetProjectReadableParams{ID: q.Project, Added: repos, Removed: []string{}})
		return err
	})
	if err != nil {
		return err
	}
	// The answer is stored: what follows it must happen even when the person's socket closes now.
	ctx = context.WithoutCancel(ctx)
	s.host.Audit(ctx, who.UserID, "question.answer", map[string]string{"id": q.Id, "from": q.AnsweredFrom, "source": q.From})
	if allowed {
		for _, repo := range repos {
			s.host.Audit(ctx, who.UserID, "project.readable.add", map[string]string{"project": q.Project, "repo": repo, "question": q.Id})
		}
		s.host.ProjectChanged(ctx, q.Project)
	}
	s.showQuestion(ctx, q, "question.answered")
	over()
	return nil
}

// RepositoriesAllowed folds the open asks the project no longer needs: you added all of an ask's repositories in the
// project's settings, and readable is the list now.
func (s *Service) RepositoriesAllowed(ctx context.Context, who who.Identity, project string, readable []string) {
	asks, err := s.asksAbout(ctx, project, RepositoryAction)
	if err != nil {
		s.logger.Error("fold the asks for repositories", "project", project, "err", err)
	}
	for _, q := range asks {
		repos := repositoriesOf(q.Question)
		if q.State != "open" || slices.ContainsFunc(repos, func(r string) bool { return !slices.Contains(readable, r) }) {
			continue
		}
		q.State, q.AnsweredFrom, q.AnsweredBy = "answered", "settings", who.Name
		q.Answers = []*pb.QuestionAnswerItem{{Chosen: []int32{RepositoryYes}}}
		over, err := s.settle(ctx, who, q.Question, "About reading "+strings.Join(repos, ", ")+": allowed, in the project's settings.", nil, nil)
		if err != nil {
			s.logger.Warn("fold an ask for repositories", "question", q.Id, "err", err)
			continue
		}
		s.showQuestion(ctx, q.Question, "question.answered")
		over()
	}
}
