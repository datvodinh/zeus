package runenv

import (
	"cmp"
	"io"
	"slices"
	"strings"
)

// MinRedacted is the shortest value redacted: a shorter one is too likely to be ordinary text, and hiding every
// "yes" in a command's output would hide the output.
const MinRedacted = 4

// Redactor replaces every value of a run's file in text with the name of its variable.
type Redactor struct {
	vals    []string
	marks   []string
	longest int
}

// NewRedactor redacts values by the variable each is under. Longer values are replaced first, so a value that
// holds another is hidden whole.
func NewRedactor(values map[string]string) *Redactor {
	type kv struct{ k, v string }
	var all []kv
	for k, v := range values {
		if len(v) >= MinRedacted {
			all = append(all, kv{k, v})
		}
	}
	slices.SortFunc(all, func(a, b kv) int {
		return cmp.Or(cmp.Compare(len(b.v), len(a.v)), cmp.Compare(a.k, b.k))
	})
	r := &Redactor{}
	for _, e := range all {
		r.vals = append(r.vals, e.v)
		r.marks = append(r.marks, "[redacted "+e.k+"]")
		r.longest = max(r.longest, len(e.v))
	}
	return r
}

// Empty says there is nothing to redact.
func (r *Redactor) Empty() bool { return r == nil || len(r.vals) == 0 }

// String redacts s.
func (r *Redactor) String(s string) string {
	if r.Empty() {
		return s
	}
	out, rest := r.cut(s, true)
	return out + rest
}

// cut redacts s and returns what is safe to pass on, and, unless final, the tail a value may still begin in.
func (r *Redactor) cut(s string, final bool) (done, rest string) {
	var b strings.Builder
	for {
		at, which := -1, -1
		for i, v := range r.vals {
			if j := strings.Index(s, v); j >= 0 && (at < 0 || j < at) {
				at, which = j, i
			}
		}
		if at < 0 {
			break
		}
		b.WriteString(s[:at])
		b.WriteString(r.marks[which])
		s = s[at+len(r.vals[which]):]
	}
	if final {
		b.WriteString(s)
		return b.String(), ""
	}
	keep := min(len(s), r.longest-1)
	b.WriteString(s[:len(s)-keep])
	return b.String(), s[len(s)-keep:]
}

// Stream copies src to dst redacted, holding back only what a value may still begin in.
func (r *Redactor) Stream(dst io.Writer, src io.Reader) error {
	buf := make([]byte, 32*1024)
	pending := ""
	for {
		n, err := src.Read(buf)
		if n > 0 {
			if r.Empty() {
				if _, werr := dst.Write(buf[:n]); werr != nil {
					return werr
				}
			} else {
				var done string
				done, pending = r.cut(pending+string(buf[:n]), false)
				if _, werr := io.WriteString(dst, done); werr != nil {
					return werr
				}
			}
		}
		if err == io.EOF {
			_, werr := io.WriteString(dst, r.String(pending))
			return werr
		}
		if err != nil {
			return err
		}
	}
}

// Wrap has a shell command's output, stderr too, pass through `<self> redact --file <file>` before the model reads
// it, and keeps the command's own exit status.
func Wrap(command, self, file string) string {
	return "set -o pipefail; { " + command + "\n} 2>&1 | " + quote(self) + " redact --file " + quote(file)
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
