package side

import (
	"context"
	"errors"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestGitResultsAreTheErrorOrTheValue(t *testing.T) {
	t.Parallel()
	boom := errors.New("boom")
	if res, err := pullRes(&pb.PullRequest{Number: 7}, boom); res != nil || !errors.Is(err, boom) {
		t.Errorf("pull with an error: %v, %v", res, err)
	}
	if res, err := filesRes(&pb.ChangedFiles{}, boom); res != nil || !errors.Is(err, boom) {
		t.Errorf("files with an error: %v, %v", res, err)
	}
	if res, err := integrationRes(&pb.Integration{}, boom); res != nil || !errors.Is(err, boom) {
		t.Errorf("integration with an error: %v, %v", res, err)
	}
	if res, err := pullRes(&pb.PullRequest{Number: 7}, nil); err != nil || res.GetPullRequest().GetNumber() != 7 {
		t.Errorf("pull: %v, %v", res, err)
	}
	files := &pb.ChangedFiles{}
	if res, err := filesRes(files, nil); err != nil || res.GetChangedFiles() != files {
		t.Errorf("files: %v, %v", res, err)
	}
	in := &pb.Integration{}
	if res, err := integrationRes(in, nil); err != nil || res.GetIntegration() != in {
		t.Errorf("integration: %v, %v", res, err)
	}
}

func TestGitDoesNotAnswerWhatIsNotAGitRequest(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	for _, req := range []*pb.Request{{}, {Params: &pb.Request_ThreadList{ThreadList: &pb.ThreadList{}}}} {
		if res, err := s.git(context.Background(), ada, req); res != nil || !errors.Is(err, errNotMine) {
			t.Errorf("%T: got %v, %v", req.Params, res, err)
		}
	}
}
