package projects

import (
	"slices"
	"strings"
	"testing"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// refused is the wire code of a refused request, or "" when it went through.
func refused(app *stack.App, p any) string {
	_, err := app.Try(p)
	if err == nil {
		return ""
	}
	code, _, _ := strings.Cut(err.Error(), ":")
	return code
}

func create(c *pb.ProjectCreate) *pb.Request_ProjectCreate {
	return &pb.Request_ProjectCreate{ProjectCreate: c}
}

// A project keeps its work and its state in one GitHub repository (ADR 0009): making one names it, and without one,
// or with one that is not owner/name, nothing is made.
func TestProjectNeedsARepository(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	for _, c := range []struct {
		code string
		c    *pb.ProjectCreate
	}{
		{"repository_required", &pb.ProjectCreate{Name: "Web"}},
		{"repository_required", &pb.ProjectCreate{Name: "Web", Repos: []string{"acme/web"}}},
		{"bad_request", &pb.ProjectCreate{Name: "Web", Repository: "web"}},
		{"bad_request", &pb.ProjectCreate{Name: "Web", Repository: "acme/web/extra"}},
		{"bad_request", &pb.ProjectCreate{Name: "Web", Repository: "https://x@acme/web"}},
	} {
		if got := refused(app, create(c.c)); got != c.code {
			t.Fatalf("%q, repos %v: %q, want %q", c.c.Repository, c.c.Repos, got, c.code)
		}
	}
	if n := len(app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects()); n != 0 {
		t.Fatalf("%d projects were made", n)
	}
}

// A project made with a repository says it in Project.repository, in its one spelling, and apps not yet updated see
// it as the project's only entry in repos, whatever else was sent there.
func TestProjectHasOneRepository(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := app.Do(create(&pb.ProjectCreate{Name: "Web", Repository: " Acme/Web.git ", Repos: []string{"acme/api", "acme/infra"}})).GetProject().GetProject()
	if pr.Repository != "acme/web" || !slices.Equal(pr.Repos, []string{"acme/web"}) {
		t.Fatalf("made %q with repos %v", pr.Repository, pr.Repos)
	}
	listed := app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects()
	if len(listed) != 1 || listed[0].Repository != "acme/web" || !slices.Equal(listed[0].Repos, []string{"acme/web"}) {
		t.Fatalf("listed %+v", listed)
	}
	// Naming it again changes nothing; naming another is refused.
	same := app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: "Web", Repository: "acme/web"}}).GetProject().GetProject()
	if same.Repository != "acme/web" {
		t.Fatalf("after naming it again: %q", same.Repository)
	}
	if got := refused(app, &pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: "Web", Repository: "acme/api"}}); got != "repository_fixed" {
		t.Fatalf("another repository: %q", got)
	}
}

// The broker's GitHub App must reach the repository and may push to it: a broker with none makes no project, and a
// repository the App does not reach or only reads is refused.
func TestProjectNeedsTheApp(t *testing.T) {
	none := stack.StartBroker(t, stack.Options{NoGitHubApp: true})
	_, app := none.Owner()
	if got := refused(app, create(&pb.ProjectCreate{Name: "Web", Repository: "acme/web"})); got != "no_github_app" {
		t.Fatalf("with no GitHub App: %q", got)
	}

	b := stack.StartBroker(t, stack.Options{})
	_, app = b.Owner()
	if got := refused(app, create(&pb.ProjectCreate{Name: "Nope", Repository: "acme/nope"})); got != "repository_unreachable" {
		t.Fatalf("a repository the App does not reach: %q", got)
	}
	reads := b.GitHub.NewRepo("reads")
	b.GitHub.Mu.Lock()
	b.GitHub.NoPush[reads] = true
	b.GitHub.Mu.Unlock()
	if got := refused(app, create(&pb.ProjectCreate{Name: "Reads", Repository: reads})); got != "repository_unreachable" {
		t.Fatalf("a repository the App only reads: %q", got)
	}
	if n := len(app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects()); n != 0 {
		t.Fatalf("%d projects were made", n)
	}
}

// A repository belongs to one project, an archived one too. The App makes a new private repository when asked,
// and refuses to make one that exists. New Project's list marks the repositories a project has.
func TestRepositoryBelongsToOneProject(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	repo := stack.NewRepository("shop")
	pr := app.Do(create(&pb.ProjectCreate{Name: "Shop", Repository: repo, MakeRepository: true})).GetProject().GetProject()
	if !slices.Contains(b.GitHub.Repos(), repo) || b.GitHub.Log(repo, "main") == "" {
		t.Fatalf("the App did not make %s: %v", repo, b.GitHub.Repos())
	}
	if got := refused(app, create(&pb.ProjectCreate{Name: "Again", Repository: repo})); got != "repository_taken" {
		t.Fatalf("a second project on %s: %q", repo, got)
	}
	if got := refused(app, create(&pb.ProjectCreate{Name: "Web", Repository: "acme/web", MakeRepository: true})); got != "repository_exists" {
		t.Fatalf("making a repository that exists: %q", got)
	}

	list := app.Do(&pb.Request_RepositoryList{RepositoryList: &pb.RepositoryList{}}).GetRepositories()
	taken := map[string]string{}
	for _, r := range list.GetRepositories() {
		taken[r.Name] = r.TakenBy
	}
	if !list.GetApp() || !slices.Equal(list.GetOwners(), []string{stack.RepoOwner}) || taken[repo] != pr.Id || taken["acme/web"] != "" {
		t.Fatalf("repositories %+v", list)
	}

	archived := true
	app.Do(&pb.Request_ProjectFlags{ProjectFlags: &pb.ProjectFlags{Id: pr.Id, Archived: &archived}})
	if got := refused(app, create(&pb.ProjectCreate{Name: "Again", Repository: repo})); got != "repository_taken" {
		t.Fatalf("a project on the repository of an archived one: %q", got)
	}
}

// A project from before this rule, with several repositories or none, still runs threads. It takes one repository
// once, and keeps it.
func TestOldProjectChoosesARepository(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host=false"}})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Storefront")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: kit.WorkerChat})
	b.SQL(`UPDATE projects SET repository = '', repos = ARRAY['acme/web', 'acme/api'] WHERE id = $1`, pr.Id)

	th := kit.StartThread(t, app, pr.Id, "start: chat")
	kit.WaitFinished(t, app, th.Id, 1)

	up := app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: pr.Name, Repository: "acme/web"}}).GetProject().GetProject()
	if up.Repository != "acme/web" || !slices.Equal(up.Repos, []string{"acme/web"}) {
		t.Fatalf("after choosing: %q, repos %v", up.Repository, up.Repos)
	}
	if got := refused(app, &pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: pr.Name, Repository: "acme/api"}}); got != "repository_fixed" {
		t.Fatalf("choosing again: %q", got)
	}
}
