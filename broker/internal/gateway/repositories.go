package gateway

import (
	"context"

	"example.com/app/broker/pkg/auth"
	"example.com/app/project/desktops"
	"example.com/app/project/projects"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// taken is every project's repository, by repository: those each computer holds, archived ones too. A repository
// belongs to one project, and only the broker sees them all.
func (r *Routed) taken(ctx context.Context, who auth.Identity, viewer desktops.Viewer) (map[string]string, error) {
	out := map[string]string{}
	for _, archived := range []bool{false, true} {
		req := &pb.Request{Params: &pb.Request_ProjectList{ProjectList: &pb.ProjectList{Archived: archived}}}
		res, _, err := r.projects(ctx, who, viewer, req, archived)
		if err != nil {
			return nil, err
		}
		for _, p := range res.GetProjects().GetProjects() {
			if p.Repository != "" {
				out[p.Repository] = p.Id
			}
		}
	}
	return out, nil
}

// repositoryFree refuses a repository another project has. project is the one taking it ("" for a new one).
func (r *Routed) repositoryFree(ctx context.Context, who auth.Identity, viewer desktops.Viewer, named, project string) error {
	repo := projects.RepositoryName(named)
	if repo == "" {
		return nil
	}
	taken, err := r.taken(ctx, who, viewer)
	if err != nil {
		return err
	}
	if other := taken[repo]; other != "" && other != project {
		return wire.Errf("repository_taken", "%s belongs to another project (%s): a repository belongs to one project", repo, other)
	}
	if r.Homes == nil || r.Homes.OtherWorkspaces == nil {
		return nil
	}
	other, err := r.Homes.OtherWorkspaces(ctx, repo)
	if err == nil && other != "" {
		err = wire.Errf("repository_taken", "%s belongs to a project in another workspace: a repository belongs to one project", repo)
	}
	return err
}

// repositories is New Project's list: what the broker's GitHub App reaches, each marked with the project that has
// it, if one does.
func (r *Routed) repositories(ctx context.Context, who auth.Identity, viewer desktops.Viewer, req *pb.Request) (*pb.Response, bool, error) {
	res, ok, err := r.Local.Request(ctx, who, viewer, req)
	if err != nil || !ok {
		return res, ok, err
	}
	taken, err := r.taken(ctx, who, viewer)
	if err != nil {
		return nil, true, err
	}
	for _, repo := range res.GetRepositories().GetRepositories() {
		repo.TakenBy = taken[repo.Name]
	}
	return res, true, nil
}
