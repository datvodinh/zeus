package state

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/db/gen/store"
)

// ThreadFile is where a thread's summary is kept once it resolves.
func ThreadFile(id string) string { return File("threads/" + id + ".md") }

// ThreadResolved keeps a resolved thread's summary as .zeus/threads/<id>.md: YAML front matter (the thread, its
// title, goal and when it started and resolved), then the summary its last run left. A summary that holds a secret
// is left out and the file says so.
func (s *Service) ThreadResolved(ctx context.Context, t store.Thread, summary string) {
	write := func(body string) error {
		return s.Write(ctx, t.ProjectID, ThreadFile(t.ID), []byte(threadSummary(t, body, time.Now())), "Summary of the thread "+oneLine(t.Title))
	}
	err := write(summary)
	if we, ok := errors.AsType[*wire.Error](err); ok && we.Code == "secret_in_state" {
		err = write("(The summary held what looks like a secret, so it is not kept here.)")
	}
	if err != nil && !errors.Is(err, ErrNoRepository) {
		s.log.Warn("thread summary not kept", "thread", t.ID, "err", err)
	}
}

func threadSummary(t store.Thread, summary string, resolved time.Time) string {
	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "thread: %s\n", t.ID)
	fmt.Fprintf(&b, "title: %s\n", strconv.Quote(t.Title))
	fmt.Fprintf(&b, "goal: %s\n", strconv.Quote(t.Goal))
	if t.CreatedAt.Valid {
		fmt.Fprintf(&b, "started: %s\n", t.CreatedAt.Time.UTC().Format(time.RFC3339))
	}
	fmt.Fprintf(&b, "resolved: %s\n", resolved.UTC().Format(time.RFC3339))
	b.WriteString("---\n\n")
	if summary = strings.TrimSpace(summary); summary == "" {
		summary = "(No summary.)"
	}
	b.WriteString(summary + "\n")
	return b.String()
}

func oneLine(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 60 {
		s = string(r[:60]) + "…"
	}
	return s
}
