package side

import (
	"context"
	"errors"

	"example.com/app/services/internal/project/state"
	"example.com/app/services/internal/seam"
)

// stateHost is what the state writer may use from the rest of the project side.
type stateHost struct{ s *Side }

func (h stateHost) Repo(ctx context.Context, repo string) (seam.Repo, error) {
	return h.s.Forge.Repo(ctx, repo)
}

func (h stateHost) Changed(ctx context.Context, project string) {
	h.s.Projects.Changed(ctx, project, false)
}

// WriteInstructions keeps the project's instructions in .zeus/instructions.md; a project with no repository keeps
// them in its records only.
func (h projectsHost) WriteInstructions(ctx context.Context, project, text string) error {
	var err error
	if text == "" {
		err = h.s.State.Delete(ctx, project, state.InstructionsFile, "Clear the project's instructions")
	} else {
		err = h.s.State.Write(ctx, project, state.InstructionsFile, []byte(text), "Update the project's instructions")
	}
	if errors.Is(err, state.ErrNoRepository) {
		return nil
	}
	return err
}
