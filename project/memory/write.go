package memory

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
)

// Write: the coordinator adds or edits an entry. With id it edits in place, and if_version must match the
// version it read (else it gets the current entry back). With path or subject alone it updates that subject's one
// entry, or adds one: the shape the old file tools had.
func (s *Service) Write(ctx context.Context, project string, args map[string]any) (map[string]any, error) {
	kind, subject, text := memArgs(args)
	str := func(k string) string { v, _ := args[k].(string); return strings.TrimSpace(v) }
	pinned, _ := args["pinned"].(bool)
	if str("scope") == "workspace" {
		return nil, bad("memory is a project's own: write it in each project that needs it")
	}
	workspace := false
	id := str("id")
	var cur *store.MemoryEntry
	if id != "" {
		e, err := s.q.GetMemory(ctx, id)
		if err != nil || (e.ProjectID.Valid && e.ProjectID.String != project) {
			return nil, wire.Errf("not_found", "no such memory entry")
		}
		cur = &e
	} else if subject != "" && kind == "" {
		if es, err := s.q.MemoryBySubject(ctx, store.MemoryBySubjectParams{Project: project, Subject: subject}); err == nil && len(es) == 1 {
			cur = &es[0]
		}
	}
	if done, _ := args["done"].(bool); done {
		// A kept commitment: it leaves the brief and stays in history.
		if cur == nil || cur.Kind != "commitment" || cur.Status != "active" {
			return nil, bad("done needs the id of an open commitment")
		}
		e, err := s.q.SetMemoryStatus(ctx, store.SetMemoryStatusParams{ID: cur.ID, Status: "done"})
		if err != nil {
			return nil, err
		}
		return memoryJSON(e), nil
	}
	if cur != nil {
		if kind == "" {
			kind = cur.Kind
		}
		if subject == "" {
			subject = cur.Subject
		}
		if _, ok := args["pinned"]; !ok {
			pinned = cur.Pinned
		}
		workspace = !cur.ProjectID.Valid
	}
	if kind == "" {
		kind = "fact"
	}
	if err := checkMemory(kind, subject, text); err != nil {
		return nil, err
	}
	cite := str("cite")
	actor, trust := "coordinator", "coordinator"
	if kind == "rule" || workspace {
		// Rules and workspace memory change how every agent behaves, so they come only from the person's words.
		if !s.humanSaid(ctx, project, cite) {
			return nil, bad("rules and workspace memory need cite: the id of the person's chat message that says it (propose it to them otherwise)")
		}
		actor, trust = "human", "principal"
	}
	if pinned && (cur == nil || !cur.Pinned) && s.pinnedFull(ctx, project, workspace) {
		return nil, bad("too many pinned entries: unpin or merge one first")
	}
	loc := s.host.TimeZone(ctx)
	var expires, due pgtype.Timestamptz
	if v := str("expires_at"); v != "" {
		t, err := parseWhen(v, loc)
		if err != nil {
			return nil, bad("expires_at: %v", err)
		}
		expires = pgtype.Timestamptz{Time: t, Valid: true}
	} else if cur != nil {
		expires = cur.ExpiresAt
	}
	if v := str("due"); v != "" {
		if kind != "commitment" {
			return nil, bad("due is for commitments")
		}
		t, err := parseWhen(v, loc)
		if err != nil {
			return nil, bad("due: %v", err)
		}
		due = pgtype.Timestamptz{Time: t, Valid: true}
	}
	if cite == "" && cur != nil {
		cite = cur.Cite
	}
	if cur != nil {
		want := cur.Version
		if v, ok := args["if_version"].(float64); ok {
			want = int32(v)
		}
		if cur.Status != "active" && cur.Status != "proposed" {
			return nil, bad("entry is %s; write a new one", cur.Status)
		}
		e, err := s.q.UpdateMemory(ctx, store.UpdateMemoryParams{
			ID: cur.ID, Version: want, Body: text, Kind: kind, Subject: subject, Pinned: pinned,
			Actor: actor, Trust: trust, ThreadID: cur.ThreadID, Cite: cite, ExpiresAt: expires,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			now, _ := s.q.GetMemory(ctx, cur.ID)
			return map[string]any{"error": "version_conflict", "current": memoryJSON(now)}, nil
		}
		if err != nil {
			return nil, err
		}
		_ = s.q.InsertMemoryVersion(ctx, store.InsertMemoryVersionParams{EntryID: cur.ID, Version: cur.Version, Body: cur.Body, Actor: cur.Actor, UpdatedAt: cur.UpdatedAt})
		if e.Status == "proposed" {
			e, _ = s.q.SetMemoryStatus(ctx, store.SetMemoryStatusParams{ID: e.ID, Status: "active"})
		}
		if due.Valid {
			e, _ = s.q.SetMemoryDue(ctx, store.SetMemoryDueParams{ID: e.ID, DueAt: due})
		}
		return memoryJSON(e), nil
	}
	pid := pgval.PText(project)
	if workspace {
		pid = pgtype.Text{}
	}
	e, err := s.q.InsertMemory(ctx, store.InsertMemoryParams{
		ID: ids.New("mem"), ProjectID: pid, Kind: kind, Subject: subject, Body: text,
		Pinned: pinned, Status: "active", Actor: actor, Trust: trust, Cite: cite, ExpiresAt: expires,
	})
	if err != nil {
		return nil, err
	}
	if due.Valid {
		e, _ = s.q.SetMemoryDue(ctx, store.SetMemoryDueParams{ID: e.ID, DueAt: due})
	}
	return memoryJSON(e), nil
}

// Propose: a worker suggests an entry. It stays proposed until the coordinator accepts it (rules wait for the
// person). Its own thread sees it at once.
func (s *Service) Propose(ctx context.Context, r store.Run, t store.Thread, args map[string]any) (map[string]any, error) {
	kind, subject, text := memArgs(args)
	if kind == "" {
		kind = "fact"
	}
	if kind == "commitment" {
		return nil, bad("commitments are the coordinator's; message_coordinator instead")
	}
	if err := checkMemory(kind, subject, text); err != nil {
		return nil, err
	}
	v, _ := memProposals.LoadOrStore(r.ID, &runProposals{})
	rp := v.(*runProposals)
	rp.mu.Lock()
	defer rp.mu.Unlock()
	if len(rp.ids) >= memoryProposalsMax {
		return nil, bad("at most %d proposals per turn: keep the ones that matter most", memoryProposalsMax)
	}
	supersedes, _ := args["supersedes"].(string)
	if supersedes != "" {
		if old, err := s.q.GetMemory(ctx, supersedes); err != nil || (old.ProjectID.Valid && old.ProjectID.String != t.ProjectID) {
			return nil, bad("supersedes: no such entry")
		}
	}
	e, err := s.q.InsertMemory(ctx, store.InsertMemoryParams{
		ID: ids.New("mem"), ProjectID: pgval.PText(t.ProjectID), Kind: kind, Subject: subject, Body: text,
		Status: "proposed", Supersedes: supersedes, Actor: "thread", Trust: "peer", ThreadID: t.ID,
	})
	if err != nil {
		return nil, err
	}
	rp.ids = append(rp.ids, e.ID)
	return map[string]any{"id": e.ID, "status": "proposed", "note": "The coordinator reviews it when this turn ends."}, nil
}

// Review: the coordinator accepts, merges or rejects a proposal. Accepting one that supersedes an entry
// retires the old one, keeping it for history. A held change's id reviews a file changed outside the app (held.go).
func (s *Service) Review(ctx context.Context, project string, args map[string]any) (map[string]any, error) {
	id, _ := args["id"].(string)
	if strings.HasPrefix(id, "hold_") {
		return s.reviewHold(ctx, project, id, args)
	}
	action, _ := args["action"].(string)
	e, err := s.q.GetMemory(ctx, id)
	if err != nil || !e.ProjectID.Valid || e.ProjectID.String != project {
		return nil, wire.Errf("not_found", "no such memory entry")
	}
	if e.Status != "proposed" {
		return nil, bad("entry is %s, not proposed", e.Status)
	}
	switch action {
	case "reject":
		e, err = s.q.SetMemoryStatus(ctx, store.SetMemoryStatusParams{ID: id, Status: "rejected"})
		if err != nil {
			return nil, err
		}
		return memoryJSON(e), nil
	case "merge":
		into, _ := args["into"].(string)
		text, _ := args["text"].(string)
		if into == "" || strings.TrimSpace(text) == "" {
			return nil, bad("merge needs into (the entry to keep) and text (the merged wording)")
		}
		out, err := s.Write(ctx, project, map[string]any{"id": into, "text": text})
		if err != nil {
			return nil, err
		}
		_, _ = s.q.SetMemoryStatus(ctx, store.SetMemoryStatusParams{ID: id, Status: "superseded", SupersededBy: into})
		return out, nil
	case "accept":
		if e.Kind == "rule" {
			return nil, bad("rules need the person: ask them, then memory_write the rule with cite")
		}
		// Active, the writer commits its file with the next mirror.
		e, err = s.q.SetMemoryStatus(ctx, store.SetMemoryStatusParams{ID: id, Status: "active"})
		if err != nil {
			return nil, err
		}
		if e.Supersedes != "" {
			_, _ = s.q.SetMemoryStatus(ctx, store.SetMemoryStatusParams{ID: e.Supersedes, Status: "superseded", SupersededBy: e.ID})
		}
		return memoryJSON(e), nil
	}
	return nil, bad("action is accept, merge or reject")
}

// Supersede: a newer fact replaces an older one; the old stays, marked, for history.
func (s *Service) Supersede(ctx context.Context, project string, args map[string]any) (map[string]any, error) {
	id, _ := args["id"].(string)
	text, _ := args["text"].(string)
	old, err := s.q.GetMemory(ctx, id)
	if err != nil || (old.ProjectID.Valid && old.ProjectID.String != project) {
		return nil, wire.Errf("not_found", "no such memory entry")
	}
	if old.Status != "active" {
		return nil, bad("entry is %s", old.Status)
	}
	if old.Kind == "rule" || !old.ProjectID.Valid {
		return nil, bad("rules and workspace memory change only with the person's words: memory_write with cite")
	}
	text = strings.TrimSpace(text)
	if err := checkMemory(old.Kind, old.Subject, text); err != nil {
		return nil, err
	}
	reason, _ := args["reason"].(string)
	e, err := s.q.InsertMemory(ctx, store.InsertMemoryParams{
		ID: ids.New("mem"), ProjectID: old.ProjectID, Kind: old.Kind, Subject: old.Subject,
		Body: text, Pinned: old.Pinned, Status: "active", Supersedes: old.ID, Actor: "coordinator", Trust: "coordinator", Cite: reason,
	})
	if err != nil {
		return nil, err
	}
	if _, err := s.q.SetMemoryStatus(ctx, store.SetMemoryStatusParams{ID: old.ID, Status: "superseded", SupersededBy: e.ID}); err != nil {
		return nil, err
	}
	return memoryJSON(e), nil
}
