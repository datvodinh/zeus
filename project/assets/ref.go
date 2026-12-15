package assets

import (
	"errors"
	"strings"

	"go.yaml.in/yaml/v3"
)

// RefSuffix ends a reference file: git keeps <path>.ref.yaml in place of an asset at <path> (D4), so a person and an
// agent see which bytes the work meant, and an overwrite in the bucket shows as a hash that no longer matches.
const RefSuffix = ".ref.yaml"

// Ref is a reference file: the object's path in the project's folder, its SHA-256 (hex), size and type.
type Ref struct {
	Object string `yaml:"object"`
	SHA256 string `yaml:"sha256"`
	Size   int64  `yaml:"size"`
	Type   string `yaml:"type,omitempty"`
}

const refHead = "# An asset in the project's bucket folder: git keeps this file in its place.\n"

// RefPath is where the reference file of an asset at p goes.
func RefPath(p string) string { return p + RefSuffix }

// AssetPath is the asset a reference file at p names by its place, or "" when p is not a reference file.
func AssetPath(p string) string {
	a, ok := strings.CutSuffix(p, RefSuffix)
	if !ok || a == "" || strings.HasSuffix(a, "/") {
		return ""
	}
	return a
}

// Render is the reference file's text.
func (r Ref) Render() []byte {
	b, _ := yaml.Marshal(r)
	return append([]byte(refHead), b...)
}

// ParseRef reads a reference file.
func ParseRef(body []byte) (Ref, error) {
	var r Ref
	if err := yaml.Unmarshal(body, &r); err != nil {
		return Ref{}, err
	}
	if Clean(r.Object) == "" || len(r.SHA256) != 64 || r.Size < 0 {
		return Ref{}, errors.New("a reference file names an object, its sha256 and its size")
	}
	return r, nil
}
