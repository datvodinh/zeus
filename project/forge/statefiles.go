package forge

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"example.com/app/shared/common/stategit"
	"example.com/app/shared/seam"
)

// The project's .zeus/ changes only through its state writer: a pull request that touches it carries changes no
// proposal named, so the coordinator never merges one (single-writer).

// stateFilesIn are the .zeus/ paths pull request n changes.
func stateFilesIn(ctx context.Context, r seam.Repo, n int) ([]string, error) {
	var out []string
	for page := 1; ; page++ {
		files, err := r.Files(ctx, n, page)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			for _, p := range []string{f.Path, f.OldPath} {
				if strings.HasPrefix(p, stategit.Folder+"/") {
					out = append(out, p)
					break
				}
			}
		}
		if len(files) < seam.FilesPage {
			return out, nil
		}
	}
}

// coordinatorPatch and coordinatorPatches bound the patches pull_request_files answers, per file and in all.
const (
	coordinatorPatch   = 4 << 10
	coordinatorPatches = 64 << 10
)

// CoordinatorFiles is pull_request_files: what a pull request of the project changes, each file's patch cut short,
// so the coordinator reads what it merges.
func (s *Service) CoordinatorFiles(ctx context.Context, project, argsJSON string) (string, error) {
	var a struct {
		Repo   string `json:"repo"`
		Number int    `json:"number"`
		Page   int    `json:"page"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &a)
	pr, err := s.withRepository(ctx, project)
	if err != nil {
		return "", err
	}
	repo := repoName(a.Repo)
	if repo == "" {
		repo = pr.Repository
	}
	if a.Number <= 0 || !s.ours(ctx, key{project, repo, a.Number}) {
		return "", errors.New("no such pull request in this project")
	}
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	r, err := s.repo(ctx, repo)
	if err != nil {
		return "", err
	}
	page := max(a.Page, 1)
	fs, err := r.Files(ctx, a.Number, page)
	if err != nil {
		return "", err
	}
	type file struct {
		Path      string `json:"path"`
		OldPath   string `json:"old_path,omitempty"`
		Status    string `json:"status"`
		Additions int32  `json:"additions"`
		Deletions int32  `json:"deletions"`
		Patch     string `json:"patch,omitempty"`
		Cut       bool   `json:"patch_cut,omitempty"`
		State     bool   `json:"project_state,omitempty"`
	}
	out := struct {
		Files    []file `json:"files"`
		NextPage int    `json:"next_page,omitempty"`
		Note     string `json:"note,omitempty"`
	}{}
	room := coordinatorPatches
	for _, f := range fs {
		x := file{Path: f.Path, OldPath: f.OldPath, Status: fileStatus(f.Status), Additions: f.Additions, Deletions: f.Deletions}
		x.State = strings.HasPrefix(f.Path, stategit.Folder+"/") || strings.HasPrefix(f.OldPath, stategit.Folder+"/")
		if p := f.Patch; p != "" && room > 0 {
			limit := min(coordinatorPatch, room)
			if len(p) > limit {
				p, x.Cut = p[:limit], true
			}
			x.Patch, room = p, room-len(p)
		} else if p != "" {
			x.Cut = true
		}
		out.Files = append(out.Files, x)
	}
	if len(fs) == seam.FilesPage {
		out.NextPage = page + 1
	}
	for _, f := range out.Files {
		if f.State {
			out.Note = "This pull request changes .zeus/, which you cannot merge: ask the thread to take those changes out " +
				"of its branch and propose them (memory_propose, file_propose)."
			break
		}
	}
	b, _ := json.Marshal(out)
	return string(b), nil
}
