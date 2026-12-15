package forge

import (
	"context"

	"example.com/app/shared/common/stategit"
	"example.com/app/shared/seam"
)

// policyPath is the project's policy file: a pull request that changes it merges only once a person allowed it (D8).
const policyPath = stategit.Folder + "/policy.yaml"

// touchesPolicy says whether pull request n changes the policy file.
func touchesPolicy(ctx context.Context, r seam.Repo, n int) (bool, error) {
	for page := 1; ; page++ {
		files, err := r.Files(ctx, n, page)
		if err != nil {
			return false, err
		}
		for _, f := range files {
			if f.Path == policyPath || f.OldPath == policyPath {
				return true, nil
			}
		}
		if len(files) < seam.FilesPage {
			return false, nil
		}
	}
}

// policyMerged tells the project side the policy file a merge left on the integration branch, which it now trusts.
func (s *Service) policyMerged(ctx context.Context, project string, r seam.Repo) {
	body, found, err := r.ReadFile(ctx, stategit.IntegrationBranch, policyPath)
	if err != nil || !found {
		return
	}
	s.host.PolicyMerged(ctx, project, body)
}
