package workplace

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"example.com/app/shared/common/toolsock"
	"example.com/app/worker/daemon/artifacts"
)

// The project folder: every thread gets its own copy of the project's files at <work>/projects/<project>/<thread>/,
// pulled when a turn starts and pushed when it ends. A file changed on both sides keeps both (the broker names the
// second one a conflict copy). memory/ and README.md are rendered by the broker and read-only here.

const filesMax = 25 << 20

type syncEntry struct {
	Version int32  `json:"version"`
	Sha     string `json:"sha256"`
}

type projFiles struct {
	dir   string
	state string // the last synced version of each file, beside the folder
	mu    sync.Mutex
}

type remoteFile struct {
	Path     string `json:"path"`
	Sha256   string `json:"sha256"`
	Size     int64  `json:"size"`
	Version  int32  `json:"version"`
	ReadOnly bool   `json:"readonly"`
}

func (p *Place) projectFiles() *projFiles {
	if p.script() || p.a.Thread.GetProject() == "" {
		return nil
	}
	if dir := p.assetsDir(); dir != "" {
		// A worktree has the project's text files under .zeus/files/, and the mount has the rest.
		p.assets, p.staging = dir, p.stagingDir()
		return nil
	}
	return p.copyOfFiles()
}

func (p *Place) copyOfFiles() *projFiles {
	root := filepath.Join(p.d.cfg.WorkDir, "projects", p.a.Thread.GetProject())
	return &projFiles{dir: filepath.Join(root, p.a.Thread.Id), state: filepath.Join(root, p.a.Thread.Id+".sync.json")}
}

// assetsDir is the project's folder in the mounted bucket when the agent works in a git worktree, else "". The mount is
// read only, so the folder is missing until the project has its first asset.
func (p *Place) assetsDir() string {
	if p.d.cfg.Assets == nil {
		return ""
	}
	if _, err := os.Stat(filepath.Join(p.cwd, ".git")); err != nil {
		return ""
	}
	return p.d.cfg.Assets(p.a.Thread.GetProject())
}

// stagingDir is where the agent leaves the assets it adds or changes, <work>/staging/<project>/<thread>, or "" when this
// computer cannot send them.
func (p *Place) stagingDir() string {
	dir := filepath.Join(p.d.cfg.WorkDir, "staging", p.a.Thread.GetProject(), p.a.Thread.Id)
	if p.d.cfg.Stage == nil || os.MkdirAll(dir, 0o700) != nil {
		return ""
	}
	return dir
}

func (f *projFiles) load() map[string]syncEntry {
	m := map[string]syncEntry{}
	if b, err := os.ReadFile(f.state); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func (f *projFiles) save(m map[string]syncEntry) {
	b, _ := json.Marshal(m)
	_ = os.WriteFile(f.state, b, 0o600)
}

func fileSha(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

func generatedRel(rel string) bool { return rel == "README.md" || strings.HasPrefix(rel, "memory/") }

func (p *Place) filesURL(base, rel string) string {
	u := base + "/v1/files/" + p.id
	if rel != "" {
		u += "/raw?path=" + url.QueryEscape(rel)
	}
	return u
}

// filePut is the request that sends a changed file at turn end: the bytes as they are, on the version the agent had
// (proto/openapi/daemon.yaml, runFilePut).
func filePut(ctx context.Context, fileURL string, base int32, body io.Reader) *http.Request {
	req, _ := http.NewRequestWithContext(ctx, http.MethodPut, fileURL+"&base="+strconv.Itoa(int(base)), body)
	req.Header.Set("Content-Type", "application/octet-stream")
	return req
}

// SyncDown brings the copy up to date before a turn: newer files from the broker replace ones the agent left unchanged;
// a file changed here and there keeps both, the local one renamed.
func (p *Place) SyncDown(ctx context.Context) {
	own := p.files
	if own == nil {
		return
	}
	own.mu.Lock()
	defer own.mu.Unlock()
	if err := os.MkdirAll(own.dir, 0o700); err != nil {
		return
	}
	c, base, err := p.d.httpClient()
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, p.filesURL(base, ""), nil)
	res, err := c.Do(req)
	if err != nil {
		p.d.log.Warn("project files", "run", p.id, "err", err)
		return
	}
	var list struct {
		Files []remoteFile `json:"files"`
	}
	err = json.NewDecoder(res.Body).Decode(&list)
	_ = res.Body.Close()
	if err != nil || res.StatusCode != http.StatusOK {
		p.d.log.Warn("project files", "run", p.id, "status", res.StatusCode)
		return
	}
	state := own.load()
	seen := map[string]bool{}
	for _, f := range list.Files {
		seen[f.Path] = true
		local := filepath.Join(own.dir, filepath.FromSlash(f.Path))
		if !insideDir(own.dir, local) {
			continue
		}
		have := fileSha(local)
		if have == f.Sha256 {
			if !f.ReadOnly {
				state[f.Path] = syncEntry{Version: f.Version, Sha: f.Sha256}
			}
			continue
		}
		st, known := state[f.Path]
		if !f.ReadOnly && known && st.Version == f.Version {
			continue // only changed here: it goes up at turn end
		}
		if !f.ReadOnly && have != "" && (!known || have != st.Sha) {
			// Both have a version of their own: the agent's stays beside the broker's.
			ext := filepath.Ext(local)
			_ = os.Rename(local, strings.TrimSuffix(local, ext)+" (conflict, this computer)"+ext)
		}
		if err := p.download(ctx, c, base, f.Path, local, f.ReadOnly); err != nil {
			p.d.log.Warn("project file", "run", p.id, "path", f.Path, "err", err)
			continue
		}
		if !f.ReadOnly {
			state[f.Path] = syncEntry{Version: f.Version, Sha: f.Sha256}
		}
	}
	for rel, st := range state {
		if seen[rel] {
			continue
		}
		// Gone from the broker (deleted, or moved to .trash/): drop it here unless the agent changed it.
		local := filepath.Join(own.dir, filepath.FromSlash(rel))
		if fileSha(local) == st.Sha {
			_ = os.Remove(local)
		}
		delete(state, rel)
	}
	own.save(state)
}

func (p *Place) download(ctx context.Context, c *http.Client, base, rel, local string, readOnly bool) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, p.filesURL(base, rel), nil)
	res, err := c.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", res.StatusCode)
	}
	if err := os.MkdirAll(filepath.Dir(local), 0o700); err != nil {
		return err
	}
	tmp := local + ".part"
	_ = os.Chmod(local, 0o600)
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, io.LimitReader(res.Body, filesMax+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if readOnly {
		_ = os.Chmod(tmp, 0o400)
	}
	return os.Rename(tmp, local)
}

// SyncUp sends what a turn changed: in the project's files, and in the staging folder.
func (p *Place) SyncUp(ctx context.Context) {
	if left := p.sendFiles(ctx); len(left) > 0 {
		p.d.log.Info("project files left on this computer", "run", p.id, "paths", left)
	}
	p.stageUp(ctx)
}

// sendFiles sends new and edited files, and deletions. Files that look like secrets, links, .git folders and files over
// 25 MB stay on this computer. It returns the paths it left out.
func (p *Place) sendFiles(ctx context.Context) []string {
	own := p.files
	if own == nil {
		return nil
	}
	own.mu.Lock()
	defer own.mu.Unlock()
	c, base, err := p.d.httpClient()
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	state := own.load()
	sc := p.scanner()
	var left []string
	present := map[string]bool{}
	_ = filepath.WalkDir(own.dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(own.dir, path)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if rel == "." || generatedRel(rel) || strings.HasSuffix(rel, ".part") || !d.Type().IsRegular() {
			return nil
		}
		present[rel] = true
		sha := fileSha(path)
		if st, ok := state[rel]; ok && st.Sha == sha {
			return nil
		}
		if info, err := d.Info(); err != nil || info.Size() > filesMax || sc.File(path, rel) {
			left = append(left, rel)
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer func() { _ = f.Close() }()
		req := filePut(ctx, p.filesURL(base, rel), state[rel].Version, f)
		res, err := c.Do(req)
		if err != nil {
			p.d.log.Warn("project file upload", "run", p.id, "path", rel, "err", err)
			return nil
		}
		var out struct {
			Path     string `json:"path"`
			Version  int32  `json:"version"`
			Sha      string `json:"sha256"`
			Conflict bool   `json:"conflict"`
		}
		err = json.NewDecoder(res.Body).Decode(&out)
		_ = res.Body.Close()
		if err != nil || res.StatusCode != http.StatusOK {
			p.d.log.Warn("project file upload", "run", p.id, "path", rel, "status", res.StatusCode)
			return nil
		}
		if out.Conflict {
			// Theirs stays at rel, ours is now out.Path on the broker: mirror that here at the next pull.
			_ = os.Rename(path, filepath.Join(own.dir, filepath.FromSlash(out.Path)))
			present[out.Path] = true
			state[out.Path] = syncEntry{Version: out.Version, Sha: out.Sha}
			delete(state, rel)
			return nil
		}
		state[rel] = syncEntry{Version: out.Version, Sha: out.Sha}
		return nil
	})
	for rel, st := range state {
		if present[rel] {
			continue
		}
		req, _ := http.NewRequestWithContext(ctx, http.MethodDelete, p.filesURL(base, rel)+"&base="+strconv.Itoa(int(st.Version)), nil)
		if res, err := c.Do(req); err == nil {
			_ = res.Body.Close()
		}
		delete(state, rel)
	}
	own.save(state)
	return left
}

func insideDir(dir, p string) bool {
	rel, err := filepath.Rel(dir, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// keepArtifactsOut has git leave artifacts/ out of a worktree's commits: the drafts of what the thread publishes are
// not part of its pull request. A repository with an artifacts/ folder of its own keeps it as it is.
func keepArtifactsOut(dir string) {
	p := filepath.Join(dir, "artifacts")
	if _, err := os.Stat(p); err == nil {
		return
	}
	if os.MkdirAll(p, 0o750) == nil {
		_ = os.WriteFile(filepath.Join(p, ".gitignore"), []byte("*\n"), 0o644) //nolint:gosec // a .gitignore in the agent's own worktree
	}
}

// artifactTool answers the artifact tools, which reach the project's computer over this machine's certificate,
// a publish after the publish gate here; ok is false for any other tool.
func (p *Place) artifactTool(ctx context.Context, tool string, args json.RawMessage) (toolsock.Response, bool) {
	switch tool {
	case "artifact_publish", "artifact_get", "artifact_list", "artifact_comments", "artifact_reply", "artifact_rows":
	default:
		return toolsock.Response{}, false
	}
	c, base, err := p.d.httpClient()
	if err != nil {
		return toolsock.Response{Error: err.Error()}, true
	}
	a := artifacts.Run{ID: p.id, Dir: p.cwd, Known: p.scanner().Known, Client: c, Base: base}
	var text string
	switch tool {
	case "artifact_publish":
		text, err = a.Publish(ctx, args)
	case "artifact_get":
		text, err = a.Get(ctx, args)
	case "artifact_comments":
		text, err = a.Comments(ctx, args)
	case "artifact_reply":
		text, err = a.Reply(ctx, args)
	case "artifact_rows":
		text, err = a.Rows(ctx, args)
	default:
		text, err = a.List(ctx)
	}
	if err != nil {
		return toolsock.Response{Error: err.Error()}, true
	}
	return toolsock.Response{Text: text}, true
}

// stageUp sends what the agent left in its staging folder that changed since it last went up: each file to this
// computer's staging folder in the bucket, then a proposal naming it (proto/openapi/daemon.yaml, runFileStaged). A
// proposal refused waits for the file to change; a file that did not reach the bucket goes at the next turn end.
func (p *Place) stageUp(ctx context.Context) {
	if p.staging == "" {
		return
	}
	c, base, err := p.d.httpClient()
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	state, sent := p.staging+".json", map[string]string{}
	if b, err := os.ReadFile(state); err == nil {
		_ = json.Unmarshal(b, &sent)
	}
	present := map[string]bool{}
	// A folder it cannot read comes again as its own entry with the error, so only files are sent.
	_ = filepath.WalkDir(p.staging, func(path string, d fs.DirEntry, _ error) error {
		if d == nil || !d.Type().IsRegular() || strings.HasSuffix(path, ".part") {
			return nil
		}
		rel, _ := filepath.Rel(p.staging, path)
		rel = filepath.ToSlash(rel)
		present[rel] = true
		if sum := fileSha(path); sum != "" && sent[rel] != sum && p.stageOne(ctx, c, base, rel, path, sum) {
			sent[rel] = sum
		}
		return nil
	})
	for rel := range sent {
		if !present[rel] {
			delete(sent, rel)
		}
	}
	b, _ := json.Marshal(sent)
	_ = os.WriteFile(state, b, 0o600)
}

// stageOne puts one file, whose SHA-256 is sum, in the bucket and proposes it; it says whether the broker answered.
func (p *Place) stageOne(ctx context.Context, c *http.Client, base, rel, path, sum string) bool {
	key, size, err := p.d.cfg.Stage(ctx, p.a.Thread.GetProject(), p.a.Thread.Id, rel, path, sum)
	if err != nil {
		p.d.log.Warn("staged file upload", "run", p.id, "path", rel, "err", err)
		return false
	}
	q := url.Values{"path": {rel}, "key": {key}, "sha256": {sum}, "size": {strconv.FormatInt(size, 10)}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/files/"+p.id+"/staged?"+q.Encode(), nil)
	res, err := c.Do(req)
	if err != nil {
		p.d.log.Warn("staged file proposal", "run", p.id, "path", rel, "err", err)
		return false
	}
	_ = res.Body.Close()
	switch {
	case res.StatusCode >= http.StatusInternalServerError:
		p.d.log.Warn("staged file proposal", "run", p.id, "path", rel, "status", res.StatusCode)
		return false
	case res.StatusCode != http.StatusOK:
		p.d.log.Info("staged file refused", "run", p.id, "path", rel, "status", res.StatusCode)
	}
	return true
}
