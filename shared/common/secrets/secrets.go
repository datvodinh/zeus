// Package secrets recognises text that holds a credential: private keys and the token shapes of the providers
// agents use. The daemon checks files before they leave a computer; the broker checks what agents write to memory.
package secrets

import (
	"regexp"
	"strings"
)

var shapes = regexp.MustCompile(strings.Join([]string{
	`-----BEGIN [A-Z ]*PRIVATE KEY-----`,
	`sk-ant-[A-Za-z0-9_-]{8,}`,
	`sk-or-[A-Za-z0-9_-]{8,}`,
	`sk-(?:proj-)?[A-Za-z0-9]{20,}`,
	`gh[pousr]_[A-Za-z0-9]{20,}`,
	`github_pat_[A-Za-z0-9_]{20,}`,
	`AKIA[0-9A-Z]{16}`,
	`xox[abprs]-[A-Za-z0-9-]{10,}`,
	`AIza[0-9A-Za-z_-]{35}`,
}, "|"))

// Match reports whether b holds something shaped like a secret.
func Match(b []byte) bool { return shapes.Match(b) }
