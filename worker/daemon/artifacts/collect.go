// Package artifacts is the worker's side of artifact_publish, artifact_get and artifact_list (docs/product/
// artifacts.md): the publish gate, which reads a folder of the run's and refuses what must not leave the computer,
// and the calls to the project's computer through the broker.
package artifacts

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"example.com/app/shared/common/artifact"
)

// Collect reads what a publish names: a folder of the run's, or one file, inside dir. Hidden files are left out; a
// link, a file outside dir and anything over the limits are refused. folder is the folder's path, "" for one file.
func Collect(dir, rel string) (folder string, files []artifact.File, err error) {
	rel = strings.TrimSpace(rel)
	if rel == "" {
		return "", nil, errors.New("path is a folder in your working folder, e.g. artifacts/q4-plan, or one file")
	}
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", nil, err
	}
	target := filepath.Join(root, filepath.FromSlash(rel))
	if filepath.IsAbs(rel) {
		target = filepath.Clean(rel)
	}
	resolved, err := filepath.EvalSymlinks(target)
	if err != nil {
		return "", nil, fmt.Errorf("nothing at %s: write the files there first", rel)
	}
	if !inside(root, resolved) {
		return "", nil, fmt.Errorf("%s is outside your working folder", rel)
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", nil, err
	}
	at := resolved
	if !info.IsDir() {
		at = filepath.Dir(resolved)
	}
	in, err := os.OpenRoot(at)
	if err != nil {
		return "", nil, err
	}
	defer func() { _ = in.Close() }()
	if !info.IsDir() {
		b, err := readOne(in, filepath.Base(resolved), info)
		if err != nil {
			return "", nil, err
		}
		return "", []artifact.File{{Path: filepath.Base(resolved), Data: b}}, nil
	}
	var total int64
	err = fs.WalkDir(in.FS(), ".", func(r string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if r != "." && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 || !d.Type().IsRegular() {
			return fmt.Errorf("%s is a link or not a plain file: copy the file itself into the folder", r)
		}
		if len(files) == artifact.MaxFiles {
			return fmt.Errorf("an artifact has at most %d files", artifact.MaxFiles)
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		if total += fi.Size(); total > artifact.MaxBytes {
			return fmt.Errorf("an artifact's files are at most %d MB together", artifact.MaxBytes>>20)
		}
		b, err := in.ReadFile(r)
		if err != nil {
			return err
		}
		files = append(files, artifact.File{Path: r, Data: b})
		return nil
	})
	if err != nil {
		return "", nil, err
	}
	if len(files) == 0 {
		return "", nil, fmt.Errorf("%s has no files", rel)
	}
	return filepath.ToSlash(rel), files, nil
}

func readOne(dir *os.Root, name string, info fs.FileInfo) ([]byte, error) {
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a plain file", name)
	}
	if info.Size() > artifact.MaxBytes {
		return nil, fmt.Errorf("an artifact's files are at most %d MB together", artifact.MaxBytes>>20)
	}
	return dir.ReadFile(name)
}

func inside(root, p string) bool {
	r, err := filepath.Rel(root, p)
	return err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}

// Write puts a version's files in folder, which it empties first: the folder is the version as it is. It is one inside
// dir: a link that leads out of dir is an error.
func Write(dir, folder string, files []artifact.File) error {
	target := filepath.Clean(filepath.FromSlash(folder))
	if !filepath.IsLocal(target) || target == "." {
		return fmt.Errorf("%s is outside your working folder", folder)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	if err := root.RemoveAll(target); err != nil {
		return err
	}
	for _, f := range files {
		if _, err := artifact.CleanPath(f.Path); err != nil {
			return err
		}
		p := filepath.Join(target, filepath.FromSlash(f.Path))
		if err := root.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			return err
		}
		if err := root.WriteFile(p, f.Data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
