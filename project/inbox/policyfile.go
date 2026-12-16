package inbox

import (
	"context"
	"encoding/json"
	"errors"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/project/policy"
	"example.com/app/project/state"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// PolicyFile is the project's policy in its repository. Settings write it; the policy check reads the version the
// project side trusts (policy_files): the one it wrote, or a change on the branch a person kept in the Inbox. Any
// other change waits for them, as every change the project did not make does.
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

// policyPass writes the file when Settings changed since it was written.
func (s *Service) policyPass(ctx context.Context, project string) error {
	pr, err := s.q.GetPolicyFile(ctx, project)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	body := s.fromSettings(ctx, project).Render()
	sha := state.BlobSHA(body)
	if pr.WrittenFrom == sha {
		return nil
	}
	if err := s.policy.files.Write(ctx, project, PolicyFile, body, "Policy: from Settings"); err != nil {
		return err
	}
	return s.q.SetPolicyTrust(ctx, store.SetPolicyTrustParams{ProjectID: project, WrittenFrom: sha, Sha: sha, Body: string(body)})
}

// projectRules is what decides for a project: its trusted file when a person kept a change to it since Settings
// wrote it, else Settings as they are now (which the file follows).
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

// PolicyKept trusts the policy file a person kept on the branch; a removal they kept leaves Settings to decide.
func (s *Service) PolicyKept(ctx context.Context, project string, body []byte, found bool) error {
	if !found {
		return s.q.TrustPolicy(ctx, store.TrustPolicyParams{ProjectID: project})
	}
	if _, err := policy.ParseFile(body); err != nil {
		return err
	}
	return s.q.TrustPolicy(ctx, store.TrustPolicyParams{ProjectID: project, Sha: state.BlobSHA(body), Body: string(body)})
}
