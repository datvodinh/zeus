package gateway

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
)

// git answers the app's requests about pull requests and a thread's changes (contract 20).
func (a *session) git(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	f := a.s.Forge
	switch p := req.Params.(type) {
	case *pb.Request_PrGet:
		return pullRes(f.Get(ctx, p.PrGet))
	case *pb.Request_PrMerge:
		return pullRes(f.Merge(ctx, a.who, p.PrMerge))
	case *pb.Request_PrFiles:
		return filesRes(f.Files(ctx, p.PrFiles))
	case *pb.Request_ThreadDiff:
		return filesRes(f.ThreadDiff(ctx, p.ThreadDiff.Thread))
	case *pb.Request_PrChecks:
		cs, err := f.Checks(ctx, p.PrChecks)
		if err != nil {
			return nil, err
		}
		return &pb.Response{Result: &pb.Response_CheckRuns{CheckRuns: cs}}, nil
	}
	return nil, bad("%s is not a git method", req.Method)
}

func pullRes(p *pb.PullRequest, err error) (*pb.Response, error) {
	if err != nil {
		return nil, err
	}
	return &pb.Response{Result: &pb.Response_PullRequest{PullRequest: p}}, nil
}

func filesRes(f *pb.ChangedFiles, err error) (*pb.Response, error) {
	if err != nil {
		return nil, err
	}
	return &pb.Response{Result: &pb.Response_ChangedFiles{ChangedFiles: f}}, nil
}
