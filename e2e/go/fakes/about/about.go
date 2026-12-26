// Package about finds what a turn is about in all that a fake agent is told.
package about

import "regexp"

var stands = regexp.MustCompile(`(?s)How your project stands now:.*?</app-note>`)

// Event is a prompt without how the project stands: that names all threads and what they said last, and a rule is for the
// words of an event.
func Event(prompt string) string { return stands.ReplaceAllString(prompt, "") }
