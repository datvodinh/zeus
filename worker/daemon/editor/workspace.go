package editor

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

// workspaceName is the workspace file of a session, in its own folder.
const workspaceName = "trees.code-workspace"

type wsFolder struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type wsFile struct {
	Folders  []wsFolder     `json:"folders"`
	Settings map[string]any `json:"settings"`
}

// treeDirs are the work folders of the trees that are on this computer, by thread; a tree whose folder is not here
// is left out.
func (s *Service) treeDirs(trees []*pb.EditorTree) map[string]string {
	out := map[string]string{}
	for _, t := range trees {
		if !safeID.MatchString(t.Thread) {
			continue
		}
		p := filepath.Join(s.cfg.WorkDir, t.Thread)
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			out[t.Thread] = p
		}
	}
	return out
}

// folderNames names each tree's folder by its thread's title; two equal titles get their thread's id after them.
func folderNames(trees []*pb.EditorTree) map[string]string {
	count := map[string]int{}
	for _, t := range trees {
		count[strings.TrimSpace(t.Title)]++
	}
	out := map[string]string{}
	for _, t := range trees {
		title := strings.TrimSpace(t.Title)
		switch {
		case title == "":
			out[t.Thread] = t.Thread
		case count[title] > 1:
			out[t.Thread] = title + " (" + t.Thread + ")"
		default:
			out[t.Thread] = title
		}
	}
	return out
}

// writeWorkspace writes the session's workspace: one folder per tree, in the order asked, and each tree whose agent
// is running a turn read-only. It is written whole into a new file and moved over the old one, so the editor never
// reads half of it.
func writeWorkspace(path string, trees []*pb.EditorTree, dirs map[string]string, busy func(string) bool) error {
	names := folderNames(trees)
	ws := wsFile{Settings: maps.Clone(settings)}
	readonly := map[string]bool{}
	for _, t := range trees {
		dir, ok := dirs[t.Thread]
		if !ok {
			continue
		}
		ws.Folders = append(ws.Folders, wsFolder{Name: names[t.Thread], Path: dir})
		if busy != nil && busy(t.Thread) {
			readonly[filepath.ToSlash(dir)+"/**"] = true
		}
	}
	if len(ws.Folders) == 0 {
		return errors.New("none of those threads' folders is on this computer")
	}
	ws.Settings["files.readonlyInclude"] = readonly
	b, err := json.MarshalIndent(ws, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".new"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	// Windows refuses to replace a file while the editor reads it, which it does as soon as it changes.
	for try := 0; ; try++ {
		if err = os.Rename(tmp, path); err == nil || try == 20 {
			return err
		}
		time.Sleep(25 * time.Millisecond)
	}
}
