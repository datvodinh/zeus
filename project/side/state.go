package side

import (
	"context"
	"errors"

	"example.com/app/project/state"
	"example.com/app/shared/seam"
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

// stateFiles is the state writer as the project's files see it: where their text files are kept.
type stateFiles struct{ st *state.Service }

func (g stateFiles) Write(ctx context.Context, project, p string, body []byte, message string) error {
	return g.st.Write(ctx, project, p, body, message)
}

func (g stateFiles) Delete(ctx context.Context, project, p, message string) error {
	return g.st.Delete(ctx, project, p, message)
}

func (g stateFiles) Read(ctx context.Context, project, p string) ([]byte, bool, error) {
	return g.st.Read(ctx, project, p)
}

func (g stateFiles) Files(ctx context.Context, project, prefix string) (map[string]string, map[string]bool, error) {
	l, err := g.st.List(ctx, project, prefix)
	return l.Files, l.Waiting, err
}
