package inbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/project/policy"
	"example.com/app/project/state"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// PolicyFile is the project's policy in its repository. Settings write it; the policy check reads the version the
// project side trusts (policy_files): the one it wrote, or one a pull request merged after a person allowed
// it in the Inbox (D8). Any other version on the integration branch is put back.
var PolicyFile = state.File("policy.yaml")

type policyFiles struct {
	files *state.Service
	every atomic.Int64
}

// UsePolicyFiles has the policy written to and read from the repository through files.
func (s *Service) UsePolicyFiles(files *state.Service) { s.policy.files = files }

// SetFilesPace has PolicyLoop pass this often from now on; a value that is not positive leaves it as it was.
func (s *Service) SetFilesPace(d time.Duration) {
	if d > 0 {
		s.policy.every.Store(int64(d))
	}
}

// PolicyLoop writes and checks every project's policy file, every interval, until ctx ends.
func (s *Service) PolicyLoop(ctx context.Context, every time.Duration) {
	if s.policy.files == nil {
		return
	}
	if s.policy.every.Load() <= 0 {
		s.SetFilesPace(every)
	}
	t := time.NewTicker(time.Second)
	defer t.Stop()
	var last time.Time
	for {
		if time.Since(last) >= time.Duration(s.policy.every.Load()) {
			last = time.Now()
			ps, _ := s.q.MemoryProjects(ctx)
			for _, p := range ps {
				if err := s.policyPass(ctx, p); err != nil && !errors.Is(err, state.ErrNoRepository) {
					s.logger.Info("policy file not checked; the policy stays as it was", "project", p, "err", err)
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// fromSettings is the project's policy as Settings say it: the agent mode, Network, and the saved rules that apply to
// every project or to this one.
func (s *Service) fromSettings(ctx context.Context, project string) policy.File {
	st := s.host.Settings(ctx)
	f := policy.File{Mode: st.GetAgentMode(), Network: networkOf(st)}
	if b, err := s.q.GetSetting(ctx, "policy.saved"); err == nil {
		var saved []policy.Rule
		if json.Unmarshal(b, &saved) == nil {
			for _, r := range saved {
				if r.Project == "" || r.Project == project {
					r.Project = ""
					f.Rules = append(f.Rules, r)
				}
			}
		}
	}
	return f
}

// policyPass writes the file when Settings changed since it was written, and otherwise puts back a version on the
// branch it does not trust.
func (s *Service) policyPass(ctx context.Context, project string) error {
	pr, err := s.q.GetPolicyFile(ctx, project)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	body := s.fromSettings(ctx, project).Render()
	sha := state.BlobSHA(body)
	if pr.WrittenFrom != sha {
		if err := s.policy.files.Write(ctx, project, PolicyFile, body, "Policy: from Settings"); err != nil {
			return err
		}
		return s.q.SetPolicyTrust(ctx, store.SetPolicyTrustParams{ProjectID: project, WrittenFrom: sha, Sha: sha, Body: string(body)})
	}
	l, err := s.policy.files.List(ctx, project, PolicyFile)
	if err != nil {
		return err
	}
	if l.Waiting[PolicyFile] || l.Files[PolicyFile] == pr.Sha {
		return nil
	}
	s.host.Audit(ctx, "policy", "policy.file_put_back", map[string]string{"project": project, "found": l.Files[PolicyFile]})
	return s.policy.files.Write(ctx, project, PolicyFile, []byte(pr.Body), "Policy: put back; a change to it needs a pull request a person allows")
}

// projectRules is what decides for a project: its trusted file when a pull request a person allowed changed it
// since Settings wrote it, else Settings as they are now (which the file follows).
func (s *Service) projectRules(ctx context.Context, project string) ([]policy.Rule, string, bool) {
	if project == "" {
		return nil, "", false
	}
	pr, err := s.q.GetPolicyFile(ctx, project)
	if err != nil || pr.Sha == "" || pr.Sha == pr.WrittenFrom {
		return nil, "", false
	}
	f, err := policy.ParseFile([]byte(pr.Body))
	if err != nil {
		return nil, "", false
	}
	return policy.ForFile(f), f.Mode, true
}

// settingsRules is the policy Settings say: the mode, Network and every saved "always allow" rule.
func (s *Service) settingsRules(ctx context.Context, st *pb.Settings) []policy.Rule {
	rules := policy.ForMode(st.GetAgentMode(), networkOf(st))
	if b, err := s.q.GetSetting(ctx, "policy.saved"); err == nil {
		var saved []policy.Rule
		if json.Unmarshal(b, &saved) == nil {
			// Saved allow rules sit with the allow rules; deny rules still win.
			rules = append(rules, saved...)
		}
	}
	return rules
}

// policyPattern names one pull request's policy change at one head: a new push asks again.
func policyPattern(project, repo string, number int, head string) string {
	return fmt.Sprintf("policy|%s|%s#%d@%s", project, repo, number, head)
}

// PolicyChange says whether the coordinator may merge a pull request that changes the policy file: only once a
// person allowed it in the Inbox. The first ask puts the card there.
func (s *Service) PolicyChange(ctx context.Context, project, repo string, number int, head string) (bool, string) {
	pattern := policyPattern(project, repo, number, head)
	row, err := s.q.LatestApprovalByPattern(ctx, pattern)
	switch {
	case err == nil && row.Status == "allowed":
		return true, ""
	case err == nil && row.Status == "pending":
		return false, fmt.Sprintf("#%d changes %s, the project's policy: it waits for the person in the Inbox; merge it again once they allow", number, PolicyFile)
	case err == nil && row.Status == "denied":
		return false, fmt.Sprintf("#%d changes %s and the person denied it: close it, or have its thread drop the change to the policy", number, PolicyFile)
	case err != nil && !errors.Is(err, pgx.ErrNoRows):
		return false, err.Error()
	}
	ap := &pb.Approval{
		Id: ids.New("ap"), Project: project, Action: "policy_change", Detail: fmt.Sprintf("%s#%d changes %s", repo, number, PolicyFile),
		Risk: "high", Why: "A pull request into the integration branch changes the project's policy: what agents may do without asking",
		Status: "pending", Count: 1, CreatedMs: time.Now().UnixMilli(), ExpiresMs: time.Now().Add(s.waits().ApprovalTTL).UnixMilli(),
	}
	if p, err := s.q.GetProject(ctx, project); err == nil {
		ap.ProjectName = p.Name
	}
	b, _ := jsonOut.Marshal(ap)
	if _, err := s.q.CreateApproval(ctx, store.CreateApprovalParams{
		ID: ap.Id, ProjectID: pgval.PText(project), Pattern: pattern, Body: b, ExpiresAt: pgval.Tsz(time.UnixMilli(ap.ExpiresMs)),
	}); err != nil {
		return false, err.Error()
	}
	s.Publish(ctx, ap, store.Thread{})
	return false, fmt.Sprintf("#%d changes %s, the project's policy: the person decides in the Inbox; merge it again once they allow", number, PolicyFile)
}

// PolicyMerged trusts the policy file a merge a person allowed, or made, left on the integration branch.
func (s *Service) PolicyMerged(ctx context.Context, project string, body []byte) {
	if err := s.q.TrustPolicy(ctx, store.TrustPolicyParams{ProjectID: project, Sha: state.BlobSHA(body), Body: string(body)}); err != nil {
		s.logger.Warn("merged policy not trusted", "project", project, "err", err)
	}
}

// policyDecided tells the coordinator what the person decided about a policy change.
func (s *Service) policyDecided(ctx context.Context, ap *pb.Approval, status string) {
	text := ap.Detail + ": the person allowed it; merge it now"
	if status != "allowed" {
		text = ap.Detail + ": the person denied it; close it, or have its thread drop the change to the policy"
	}
	s.host.Wake(ctx, ap.Project, "approval.resolved", envelope("approval.resolved", ap.Id, "inbox", "relay", ap.ProjectName, text))
}
