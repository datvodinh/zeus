package artifact

import (
	"archive/tar"
	"bytes"
	"errors"
	"fmt"
	"io"
	"sort"

	"example.com/app/shared/common/secrets"
)

// File is one file of a version: its path in the artifact's folder and its bytes.
type File struct {
	Path string
	Data []byte
}

// Size is the bytes of every file.
func Size(files []File) int64 {
	var n int64
	for _, f := range files {
		n += int64(len(f.Data))
	}
	return n
}

// WriteTar writes the files as a tar stream, the body of a publish and of a version a run fetches, in path order.
func WriteTar(w io.Writer, files []File) error {
	sorted := append([]File(nil), files...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Path < sorted[j].Path })
	tw := tar.NewWriter(w)
	for _, f := range sorted {
		if err := tw.WriteHeader(&tar.Header{Name: f.Path, Mode: 0o644, Size: int64(len(f.Data)), Typeflag: tar.TypeReg, Format: tar.FormatPAX}); err != nil {
			return err
		}
		if _, err := tw.Write(f.Data); err != nil {
			return err
		}
	}
	return tw.Close()
}

// ReadTar reads a version's files from a tar stream and checks them: regular files only, each path clean and once,
// at most MaxFiles files and MaxBytes bytes.
func ReadTar(r io.Reader) ([]File, error) {
	tr := tar.NewReader(io.LimitReader(r, MaxBundle))
	var out []File
	seen := map[string]bool{}
	var total int64
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("the bundle is not a whole tar stream: %w", err)
		}
		if h.Typeflag != tar.TypeReg {
			return nil, fmt.Errorf("%q is not a regular file: a version holds files only", h.Name)
		}
		p, err := CleanPath(h.Name)
		if err != nil {
			return nil, err
		}
		if seen[p] {
			return nil, fmt.Errorf("%q is in the bundle twice", p)
		}
		seen[p] = true
		if len(out) == MaxFiles {
			return nil, fmt.Errorf("an artifact has at most %d files", MaxFiles)
		}
		total += h.Size
		if h.Size < 0 || total > MaxBytes {
			return nil, fmt.Errorf("an artifact's files are at most %d MB together", MaxBytes>>20)
		}
		b, err := io.ReadAll(io.LimitReader(tr, h.Size+1))
		if err != nil || int64(len(b)) != h.Size {
			return nil, fmt.Errorf("%q is cut short", p)
		}
		out = append(out, File{Path: p, Data: b})
	}
	if len(out) == 0 {
		return nil, errors.New("the artifact has no files")
	}
	return out, nil
}

// SecretError is where a file holds what looks like a secret; What says which kind, never the value.
type SecretError struct {
	Path string
	Line int
	What string
}

func (s *SecretError) Error() string {
	if s.Line == 0 {
		return s.Path + " is named like a file of secrets: leave it out of the artifact"
	}
	return fmt.Sprintf("%s line %d holds %s: write the name of the connection that holds it, never the value", s.Path, s.Line, s.What)
}

// FindSecret is the first file whose name says it holds a secret, or that holds one of the known values (exact, 8
// bytes or more) or something shaped like a secret, with its line; nil when there is none.
func FindSecret(files []File, known [][]byte) *SecretError {
	for _, f := range files {
		if secrets.FileName(f.Path) {
			return &SecretError{Path: f.Path, What: "a secret file name"}
		}
		for _, k := range known {
			if len(k) < 8 {
				continue
			}
			if i := bytes.Index(f.Data, k); i >= 0 {
				return &SecretError{Path: f.Path, Line: lineAt(f.Data, i), What: "the value of a connection"}
			}
		}
		if i := secrets.Index(f.Data); i >= 0 {
			return &SecretError{Path: f.Path, Line: lineAt(f.Data, i), What: "what looks like a key or a token"}
		}
	}
	return nil
}

func lineAt(b []byte, i int) int { return bytes.Count(b[:i], []byte{'\n'}) + 1 }
