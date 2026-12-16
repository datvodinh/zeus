package inbox

import (
	"context"
	"fmt"
	"strings"
	"time"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/stategit"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// CardWait is how long a card about a project's state waits for a person: nothing runs or is lost meanwhile, so it
// waits longer than an agent's question. Unanswered, it is a no, as every card is.
const CardWait = 7 * 24 * time.Hour

// card puts a decision that is not a run's in the Inbox and answers it.
func (s *Service) card(ctx context.Context, project, action, detail, why, pattern string) (*pb.Approval, error) {
	now := time.Now()
	ap := &pb.Approval{
		Id: ids.New("ap"), Project: project, Action: action, Detail: detail, Risk: "high", Why: why,
		Status: "pending", Count: 1, CreatedMs: now.UnixMilli(), ExpiresMs: now.Add(CardWait).UnixMilli(),
	}
	if p, err := s.q.GetProject(ctx, project); err == nil {
		ap.ProjectName = p.Name
	}
	if pattern == "" {
		pattern = action + "|" + project + "|" + ap.Id
	}
	b, _ := jsonOut.Marshal(ap)
	if _, err := s.q.CreateApproval(ctx, store.CreateApprovalParams{
		ID: ap.Id, ProjectID: pgval.PText(project), Pattern: pattern, Body: b, ExpiresAt: pgval.Tsz(time.UnixMilli(ap.ExpiresMs)),
	}); err != nil {
		return nil, err
	}
	s.Publish(ctx, ap, store.Thread{})
	return ap, nil
}

// RepositoryChange asks a person about changes to the project's state on its integration branch that the project
// did not make: allowed, they are kept and briefs follow them; denied or unanswered, the version before is put back.
func (s *Service) RepositoryChange(ctx context.Context, project string, paths []string) (string, error) {
	detail := fmt.Sprintf("A commit on %s changed %s", stategit.IntegrationBranch, paths[0])
	if len(paths) > 1 {
		detail = fmt.Sprintf("Commits on %s changed %d files of %s/: %s", stategit.IntegrationBranch, len(paths), stategit.Folder, strings.Join(paths, ", "))
	}
	ap, err := s.card(ctx, project, "repository_change", detail,
		"Someone changed the project's memory, schedules, files or settings outside the app. Approve keeps the change, and "+
			"every brief follows it; Deny puts back the version before it. Until you decide, nothing reads it.", "")
	if err != nil {
		return "", err
	}
	return ap.Id, nil
}

// ScheduleChange asks a person to allow a schedule the coordinator made or changed that runs a script or names a
// connection: allowed it runs, denied or unanswered it stays paused. The card says what asking says, and one that
// says something else is taken away first; an empty asking only takes it away.
func (s *Service) ScheduleChange(ctx context.Context, sc *pb.Schedule, asking string) error {
	pattern := "schedule:" + sc.Id
	rows, err := s.q.PendingByPattern(ctx, pattern)
	if err != nil {
		return err
	}
	for _, r := range rows {
		ap := &pb.Approval{}
		_ = jsonIn.Unmarshal(r.Body, ap)
		if ap.Detail == asking {
			return nil
		}
		if _, err := s.q.DecideApproval(ctx, store.DecideApprovalParams{ID: r.ID, Status: "expired"}); err == nil {
			ap.Status = "expired"
			s.finishApproval(ctx, ap, "expired", "")
		}
	}
	if asking == "" {
		return nil
	}
	_, err = s.card(ctx, sc.Project, "schedule", asking,
		"The coordinator made or changed a schedule that runs a script or uses a connection. It runs only once you approve it.", pattern)
	return err
}
