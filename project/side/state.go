package side

import (
	"context"
	"errors"

	"example.com/app/project/artifacts"
	"example.com/app/project/files"
	"example.com/app/project/inbox"
	"example.com/app/project/memory"
	"example.com/app/project/schedules"
	"example.com/app/project/state"
	"example.com/app/shared/db/gen/store"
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

func (g stateFiles) Blob(ctx context.Context, project, sha string) ([]byte, error) {
	return g.st.Blob(ctx, project, sha)
}

// Hold asks the person about changes on the branch the writer did not make: one card for all of them.
func (h stateHost) Hold(ctx context.Context, project string, holds []store.StateHold) (string, error) {
	paths := make([]string, 0, len(holds))
	for _, x := range holds {
		paths = append(paths, x.Path)
	}
	return h.s.Inbox.RepositoryChange(ctx, project, paths)
}

// keepers take a change kept on the branch into the records of the feature whose file it is. Memory's changes are
// the coordinator's to review, never a card for the person.
func (s *Side) keepers() {
	s.State.Importer(memory.Folder, s.Memory.Import)
	s.State.Reviewer(memory.Folder, s.Memory.ChangedOutside)
	s.State.Importer(schedules.Folder, s.Schedules.Import)
	s.State.Importer(files.GitFolder, s.Files.Import)
	s.State.Importer(artifacts.Folder, s.Artifacts.Import)
	s.State.Importer(inbox.PolicyFile, func(ctx context.Context, project, _ string, body []byte, found bool, _ string) error {
		return s.Inbox.PolicyKept(ctx, project, body, found)
	})
	s.State.Importer(state.InstructionsFile, func(ctx context.Context, project, _ string, body []byte, found bool, _ string) error {
		text := ""
		if found {
			text = string(body)
		}
		if err := s.q.SetProjectInstructions(ctx, store.SetProjectInstructionsParams{ID: project, Instructions: text}); err != nil {
			return err
		}
		s.Projects.Changed(ctx, project, false)
		return nil
	})
}
