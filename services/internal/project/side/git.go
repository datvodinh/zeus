package side

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/who"
)

// git answers the app's requests about pull requests and a thread's changes (contract 21).
func (s *Side) git(ctx context.Context, id who.Identity, req *pb.Request) (*pb.Response, error) {
	f := s.Forge
	switch p := req.Params.(type) {
	case *pb.Request_PrGet:
		return pullRes(f.Get(ctx, p.PrGet))
	case *pb.Request_PrMerge:
		return pullRes(f.Merge(ctx, id, p.PrMerge))
	case *pb.Request_PrFiles:
		return filesRes(f.Files(ctx, p.PrFiles))
	case *pb.Request_ThreadDiff:
		return filesRes(f.ThreadDiff(ctx, p.ThreadDiff.Thread))
	case *pb.Request_IntegrationGet:
		return integrationRes(f.Integration(ctx, p.IntegrationGet.Project))
	case *pb.Request_IntegrationPropose:
		return integrationRes(f.ProposeIntegration(ctx, id, p.IntegrationPropose.Project))
	case *pb.Request_PrChecks:
		cs, err := f.Checks(ctx, p.PrChecks)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_CheckRuns{CheckRuns: cs}}, nil
	}
	return nil, errNotMine
}

func pullRes(p *pb.PullRequest, err error) (*pb.Response, error) {
	if err != nil {
		return nil, err
	}
	return &pb.Response{Result: &pb.Response_PullRequest{PullRequest: p}}, nil
}

func integrationRes(in *pb.Integration, err error) (*pb.Response, error) {
	if err != nil {
		return nil, err
	}
	return &pb.Response{Result: &pb.Response_Integration{Integration: in}}, nil
}

func filesRes(f *pb.ChangedFiles, err error) (*pb.Response, error) {
	if err != nil {
		return nil, err
	}
	return &pb.Response{Result: &pb.Response_ChangedFiles{ChangedFiles: f}}, nil
}
