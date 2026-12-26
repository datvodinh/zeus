package memory

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"example.com/app/shared/db/gen/store"
)

// Memory upkeep without a model: commitments wake the coordinator when they come due, and once a night the broker
// rejects stale proposals and folds exact duplicates. Only what needs judgment (crowded subjects, commitments long
// overdue) wakes the coordinator, so a quiet project costs nothing.

// upkeepHour is when the nightly pass runs, in your time zone.
const upkeepHour = 3

// parseWhen reads an RFC 3339 time, or a date and time ("2026-11-27 09:00") or a date in your time zone.
func parseWhen(v string, loc *time.Location) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t, nil
	}
	for _, f := range []string{"2006-01-02 15:04", "2006-01-02T15:04", "2006-01-02"} {
		if t, err := time.ParseInLocation(f, v, loc); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("use an RFC 3339 time or 2006-01-02 15:04 in your time zone")
}

// Tick runs the commitment reminders and the nightly pass. The broker calls it every 15 seconds.
func (s *Service) Tick(ctx context.Context) {
	s.commitmentsDue(ctx)
	s.memoryUpkeep(ctx)
	s.Files(ctx)
}

// commitmentsDue wakes the coordinator once for each commitment whose time has come.
func (s *Service) commitmentsDue(ctx context.Context) {
	es, err := s.q.DueCommitments(ctx)
	if err != nil {
		return
	}
	for _, e := range es {
		err := s.host.Wake(ctx, e.ProjectID.String, "commitment.due", e.ID, e.Subject,
			e.Body+"\nKeep it now, or move it (memory_write id, due), or mark it done (memory_write id, done).")
		if err == nil {
			_ = s.q.MarkReminded(ctx, e.ID) // rather twice than never
		}
	}
}

// memoryUpkeep is the nightly pass, once a day in the hour after upkeepHour in your time zone.
func (s *Service) memoryUpkeep(ctx context.Context) {
	now := time.Now().In(s.host.TimeZone(ctx))
	if now.Hour() != upkeepHour {
		return
	}
	// Keyed by day and time zone: moving to another zone runs the pass for that zone's night.
	mark, _ := json.Marshal(now.Format("2006-01-02") + " " + now.Location().String())
	if b, err := s.q.GetSetting(ctx, "memory.upkeep.last"); err == nil && bytes.Equal(b, mark) {
		return
	}
	_ = s.q.PutSetting(ctx, store.PutSettingParams{Key: "memory.upkeep.last", Value: mark})
	s.runMemoryUpkeep(ctx)
}

// runMemoryUpkeep does the work.
func (s *Service) runMemoryUpkeep(ctx context.Context) {
	_ = s.q.StaleProposals(ctx)
	_, _ = s.q.FoldDuplicates(ctx)
	notes := map[string][]string{}
	if rows, err := s.q.CrowdedSubjects(ctx); err == nil {
		for _, r := range rows {
			notes[r.Project] = append(notes[r.Project], fmt.Sprintf("subject %q has %d active entries: merge them (memory_review merge or memory_supersede)", r.Subject, r.N))
		}
	}
	if es, err := s.q.OverdueCommitments(ctx); err == nil {
		for _, e := range es {
			notes[e.ProjectID.String] = append(notes[e.ProjectID.String], fmt.Sprintf("commitment %s %q was due %s and is still open: keep it, move it or mark it done",
				e.ID, e.Subject, e.DueAt.Time.UTC().Format("Jan 2")))
		}
	}
	for project, ns := range notes {
		_ = s.host.Wake(ctx, project, "memory.upkeep", "upkeep:"+time.Now().UTC().Format("2006-01-02"), "Memory upkeep",
			strings.Join(ns, "\n"))
	}
}
