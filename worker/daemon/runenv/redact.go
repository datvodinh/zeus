package runenv

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf16"
)

// MinRedacted is the shortest value redacted: a shorter one is too likely to be ordinary text, and hiding every
// "yes" in a command's output would hide the output.
const MinRedacted = 4

// Redactor replaces every value of a run's file in text with the name of its variable.
type Redactor struct {
	all     []secret
	in      string
	longest int
}

type secret struct{ name, as, value string }

// Forms are a value as it is and as the programs of a computer write it in JSON: plain, safe in a page, in ASCII only as
// Python does, and with its slashes escaped too as PHP does. Each is under a word of its own, so that a mark can stand
// for the very one that was there.
func Forms(value string) map[string]string {
	out := map[string]string{"": value}
	add := func(as, form string) string {
		for _, known := range out {
			if known == form {
				return form
			}
		}
		out[as] = form
		return form
	}
	plain := add(" as JSON", quoted(value, false))
	add(" as safe JSON", quoted(value, true))
	var ascii strings.Builder
	for _, u := range utf16.Encode([]rune(plain)) {
		if u > '~' {
			fmt.Fprintf(&ascii, `\u%04x`, u)
		} else {
			ascii.WriteByte(byte(u))
		}
	}
	add(" as slashed JSON", strings.ReplaceAll(add(" as ASCII JSON", ascii.String()), "/", `\/`))
	return out
}

func quoted(value string, safe bool) string {
	var b strings.Builder
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(safe)
	_ = e.Encode(value)
	return strings.TrimSuffix(strings.TrimPrefix(b.String(), `"`), "\"\n")
}

// NewRedactor redacts values by the variable each is under, in all their forms. Longer ones are replaced first, so a
// value that holds another is hidden whole.
func NewRedactor(values map[string]string) *Redactor { return (&Redactor{}).And(values) }

// And redacts these values too. One that has a new value now is as secret as it was: a program may still have it.
func (r *Redactor) And(values map[string]string) *Redactor {
	out := &Redactor{}
	for name, v := range values {
		if len(v) < MinRedacted {
			continue
		}
		for as, form := range Forms(v) {
			out.all = append(out.all, secret{name, as, form})
		}
	}
	for _, s := range r.secrets() {
		if !slices.ContainsFunc(out.all, func(o secret) bool { return o.value == s.value }) {
			out.all = append(out.all, s)
		}
	}
	slices.SortFunc(out.all, func(a, b secret) int {
		return cmp.Or(cmp.Compare(len(b.value), len(a.value)), cmp.Compare(a.name, b.name))
	})
	if len(out.all) > 0 {
		out.longest = len(out.all[0].value)
	}
	return out
}

func (r *Redactor) secrets() []secret {
	if r == nil {
		return nil
	}
	return r.all
}

// In is the same redactor with marks that also say where the value was.
func (r *Redactor) In(where string) *Redactor {
	if r.Empty() {
		return r
	}
	return &Redactor{all: r.secrets(), in: " in " + where, longest: r.longest}
}

// Empty says there is nothing to redact.
func (r *Redactor) Empty() bool { return len(r.secrets()) == 0 }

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
		for i := range r.all {
			if j := strings.Index(s, r.all[i].value); j >= 0 && (at < 0 || j < at) {
				at, which = j, i
			}
		}
		if at < 0 || !final && at+r.longest > len(s) { // a longer one may begin here or before it
			break
		}
		b.WriteString(s[:at])
		b.WriteString("[redacted " + r.all[which].name)
		if r.in != "" {
			b.WriteString(r.all[which].as + r.in)
		}
		b.WriteString("]")
		s = s[at+len(r.all[which].value):]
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
