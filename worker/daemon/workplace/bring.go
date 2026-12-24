package workplace

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// atOnce is how many of the project's files are fetched at the same time.
	atOnce = 16
	// others is how many copies of other agents here are looked in for a file, the newest first.
	others = 8
)

// copies says that the agent gets its own copy of the project's files, whatever its folder is.
func (p *Place) copies() bool {
	project := p.a.Thread.GetProject()
	return !p.script() && project != "" && (p.d.cfg.Assets == nil || p.d.cfg.Assets(project) == "")
}

// SyncDown brings the copy up to date before a turn, unless that was done a moment ago, and after since: newer files from
// the broker replace ones the agent left unchanged; a file changed here and there keeps both, the local one renamed.
// A coordinator has none: here it is the clone of the project's repository.
func (p *Place) SyncDown(ctx context.Context, since time.Time) {
	if p.coordinates() {
		p.d.cfg.Coordinator.KeepClone(p.a.Thread.Project, since)
		return
	}
	own := p.files
	if own == nil {
		return
	}
	own.mu.Lock()
	defer own.mu.Unlock()
	if own.asked.After(since) && time.Since(own.asked) < recent {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	for range 3 {
		from := time.Now()
		list, err := p.listFiles(ctx)
		if err == nil {
			err = p.bring(ctx, list)
		}
		if err == nil {
			own.asked = from
			return
		}
		p.d.log.Warn("project files", "run", p.id, "err", err)
		if !errors.Is(err, errAnother) {
			return
		}
	}
}

// errAnother: a file changed between the list and the file itself. The next list has it.
var errAnother = errors.New("it is another one by now")

func (p *Place) listFiles(ctx context.Context) ([]remoteFile, error) {
	body, err := p.file(ctx, "")
	if err != nil {
		return nil, err
	}
	defer func() { _ = body.Close() }()
	var list struct {
		Files []remoteFile `json:"files"`
	}
	err = json.NewDecoder(body).Decode(&list)
	return list.Files, err
}

// file is one of the project, or its list.
func (p *Place) file(ctx context.Context, rel string) (io.ReadCloser, error) {
	c, base, err := p.d.httpClient()
	if err != nil {
		return nil, err
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, p.filesURL(base, rel), nil)
	res, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		_ = res.Body.Close()
		return nil, fmt.Errorf("status %d", res.StatusCode)
	}
	return res.Body, nil
}

// bring has the copy be as a list says, but for what the agent changed.
func (p *Place) bring(ctx context.Context, list []remoteFile) error {
	own := p.files
	dir, err := own.open()
	if err != nil {
		return err
	}
	defer func() { _, _ = dir.RemoveAll(parts), dir.Close() }()
	if err := dir.MkdirAll(parts, 0o700); err != nil {
		return err
	}
	state, seen := own.load(), map[string]bool{}
	var news []*coming
	for _, f := range list {
		seen[f.Path] = true
		if !filepath.IsLocal(filepath.FromSlash(f.Path)) {
			continue
		}
		st, known := state[f.Path]
		switch {
		case fileSha(dir, f.Path) == f.Sha256:
			if !f.ReadOnly {
				state[f.Path] = syncEntry{Version: f.Version, Sha: f.Sha256}
			}
		case !f.ReadOnly && known && st.Version == f.Version:
			// Only changed here: it goes up at turn end.
		default:
			news = append(news, &coming{remoteFile: f, was: st.Sha, dir: dir, part: filepath.Join(parts, strconv.Itoa(len(news)))})
		}
	}
	p.fetchAll(ctx, news)
	var errs []error
	for _, f := range news {
		if f.err == nil {
			f.err = f.arrive()
		}
		switch {
		case f.err != nil:
			errs = append(errs, fmt.Errorf("%s: %w", f.Path, f.err))
		case !f.ReadOnly:
			state[f.Path] = syncEntry{Version: f.Version, Sha: f.Sha256}
		}
	}
	for rel, st := range state {
		if seen[rel] {
			continue
		}
		// Gone from the broker (deleted, or moved to .trash/): drop it here unless the agent changed it.
		if fileSha(dir, rel) == st.Sha {
			_ = dir.Remove(filepath.FromSlash(rel))
		}
		delete(state, rel)
	}
	own.save(state)
	return errors.Join(errs...)
}

// coming is a file on its way into the copy.
type coming struct {
	remoteFile
	was  string // the last one of it that came
	dir  *os.Root
	part string
	err  error
}

// fetchAll has them be in their parts.
func (p *Place) fetchAll(ctx context.Context, news []*coming) {
	if len(news) == 0 {
		return
	}
	near, free := p.files.nearby(), make(chan struct{}, atOnce)
	var all sync.WaitGroup
	for _, f := range news {
		free <- struct{}{}
		all.Go(func() {
			defer func() { <-free }()
			if !slices.ContainsFunc(near, f.from) {
				f.err = p.download(ctx, f)
			}
		})
	}
	all.Wait()
}

func (p *Place) download(ctx context.Context, f *coming) error {
	body, err := p.file(ctx, f.Path)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()
	return f.write(body)
}

// from takes the file from another copy, if that has the very same.
func (f *coming) from(dir string) bool {
	path := filepath.Join(dir, filepath.FromSlash(f.Path))
	if st, err := os.Lstat(path); err != nil || !st.Mode().IsRegular() || st.Size() != f.Size {
		return false
	}
	src, err := os.Open(path)
	if err != nil {
		return false
	}
	defer func() { _ = src.Close() }()
	return f.write(src) == nil
}

func (f *coming) write(from io.Reader) error {
	dst, err := f.dir.OpenFile(f.part, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	sum := sha256.New()
	_, err = io.Copy(io.MultiWriter(dst, sum), io.LimitReader(from, filesMax+1))
	if err = errors.Join(err, dst.Close()); err == nil && hex.EncodeToString(sum.Sum(nil)) != f.Sha256 {
		err = errAnother
	}
	return err
}

// arrive puts the file in its place. When the agent has a version of its own there, that stays beside it.
func (f *coming) arrive() error {
	to := filepath.FromSlash(f.Path)
	if err := f.dir.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return err
	}
	if have := fileSha(f.dir, f.Path); !f.ReadOnly && have != "" && have != f.was {
		if err := f.dir.Rename(to, conflict(f.dir, to)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if f.ReadOnly {
		_ = f.dir.Chmod(f.part, 0o400)
	}
	_ = f.dir.Chmod(to, 0o600)
	return f.dir.Rename(f.part, to)
}

// conflict is a name beside a file for the agent's version of it.
func conflict(dir *os.Root, path string) string {
	ext := filepath.Ext(path)
	for n := 1; ; n++ {
		here := " (conflict, this computer)"
		if n > 1 {
			here = fmt.Sprintf(" (conflict, this computer %d)", n)
		}
		name := strings.TrimSuffix(path, ext) + here + ext
		if _, err := dir.Lstat(name); err != nil {
			return name
		}
	}
}

// parts is the folder in a copy that holds what is on its way into it.
const parts = ".part"

// nearby are the newest copies that other agents on this computer have of the same project's files.
func (f *projFiles) nearby() []string {
	type copied struct {
		dir string
		at  time.Time
	}
	var all []copied
	states, _ := filepath.Glob(filepath.Join(filepath.Dir(f.dir), "*.sync.json"))
	for _, state := range states {
		if st, err := os.Stat(state); err == nil && state != f.state {
			all = append(all, copied{strings.TrimSuffix(state, ".sync.json"), st.ModTime()})
		}
	}
	slices.SortFunc(all, func(a, b copied) int { return cmp.Or(b.at.Compare(a.at), strings.Compare(a.dir, b.dir)) })
	dirs := make([]string, 0, others)
	for _, c := range all[:min(len(all), others)] {
		dirs = append(dirs, c.dir)
	}
	return dirs
}
