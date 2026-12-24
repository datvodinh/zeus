package settings

import (
	"errors"
	"maps"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	pb "example.com/app/shared/gen/protocolv1"
)

// checkouts are the folders you gave on the page that hold, by repository, and why each other one does not, by its
// path. A sandboxed script sees every one of them, so a folder is taken only as the top of a repository of your own.
func (s *Service) checkouts(chosen *pb.MachineCheckouts) (map[string]string, map[string]string) {
	held, refused := map[string]string{}, map[string]string{}
	for _, c := range chosen.GetCheckouts() {
		if err := s.checkout(c.Path); err != nil {
			refused[c.Path] = err.Error()
			continue
		}
		repo := repository(c.Path)
		if other, ok := held[repo]; ok && other != c.Path {
			refused[c.Path] = repo + " already works in " + other
			continue
		}
		held[repo] = c.Path
	}
	return held, refused
}

func (s *Service) checkout(p string) error {
	if !filepath.IsAbs(p) || filepath.Clean(p) != p {
		return errors.New("give the whole path of the folder")
	}
	st, err := os.Stat(p)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return errors.New("no such folder on this computer")
	case err != nil:
		return errors.New("this folder cannot be read")
	case !st.IsDir():
		return errors.New("that is a file, not a folder")
	}
	if at, err := filepath.EvalSymlinks(p); err != nil || at != p {
		return errors.New("a link leads there: give the folder itself")
	}
	if home, err := os.UserHomeDir(); err == nil && within(home, p) {
		return errors.New("a home folder is not a checkout")
	}
	if state := filepath.Dir(s.cfg.File); within(state, p) || within(p, state) {
		return errors.New("the daemon keeps its own files there")
	}
	if !ownedByUs(st) {
		return errors.New("another user of this computer owns this folder")
	}
	switch git, err := os.Lstat(filepath.Join(p, ".git")); {
	case errors.Is(err, os.ErrNotExist):
		return errors.New("no git repository there")
	case err != nil:
		return errors.New("this folder cannot be read")
	case git.Mode().IsRegular():
		return errors.New("that is a worktree: give the checkout it came from")
	case !git.IsDir():
		return errors.New("its .git leads out of the folder")
	}
	return nil
}

// within says that p is dir or in it.
func within(p, dir string) bool {
	if at, err := filepath.EvalSymlinks(p); err == nil {
		p = at
	}
	rel, err := filepath.Rel(dir, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// repository is a checkout's name: owner/name of its origin as a thread names it, or its folder's name without one.
func repository(p string) string {
	out, _ := exec.Command("git", "-C", p, "config", "--local", "--get", "remote.origin.url").Output()
	from := strings.TrimSpace(string(out))
	if u, err := url.Parse(from); err == nil && u.Host != "" {
		from = u.Path
	} else if _, after, ok := strings.Cut(from, ":"); ok && !filepath.IsAbs(from) {
		from = after
	}
	from = strings.TrimSuffix(strings.Trim(filepath.ToSlash(from), "/"), ".git")
	if owner, name := path.Base(path.Dir(from)), path.Base(from); from != "" && owner != "." && owner != "/" {
		return strings.ToLower(owner + "/" + name)
	}
	return strings.ToLower(filepath.Base(p))
}

// Checkouts are the folders threads may work in, by repository.
func (s *Service) Checkouts() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.cfg.Local.Checkouts) > 0 {
		return maps.Clone(s.cfg.Local.Checkouts)
	}
	return maps.Clone(s.held)
}
