package memory

import (
	"context"
	"slices"
	"strings"

	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/db/gen/store"
)

// Search matches every word of the query in the subject or text, the way grep would. Superseded entries
// come back only with include_history; proposals only for the coordinator and the thread that made them.
func (s *Service) Search(ctx context.Context, project string, t *store.Thread, args map[string]any) (map[string]any, error) {
	q, _ := args["query"].(string)
	words := strings.Fields(strings.ToLower(q))
	kinds := anyStrings(args["kinds"])
	subject, _ := args["subject"].(string)
	history, _ := args["include_history"].(bool)
	limit := 10
	if v, ok := args["limit"].(float64); ok && v > 0 && v <= 50 {
		limit = int(v)
	}
	s.Sync(ctx, project)
	all, err := s.q.ListMemory(ctx, store.ListMemoryParams{Project: project, Lim: 2000})
	if err != nil {
		return nil, err
	}
	var out []map[string]any
	for _, e := range all {
		if !s.Visible(e, t) || e.Status == "rejected" || e.Status == "moved" {
			continue
		}
		if (e.Status == "superseded" || e.Status == "done" || e.Status == "retired") && !history {
			continue
		}
		if e.Status == "proposed" && t != nil && e.ThreadID != t.ID {
			continue
		}
		if len(kinds) > 0 && !slices.Contains(kinds, e.Kind) {
			continue
		}
		if subject != "" && e.Subject != subject {
			continue
		}
		hay := strings.ToLower(e.Subject + " " + e.Body)
		ok := true
		for _, w := range words {
			if !strings.Contains(hay, w) {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		out = append(out, memoryJSON(e))
		if len(out) >= limit {
			break
		}
	}
	return map[string]any{"entries": out, "count": len(out)}, nil
}

// Get: one entry with its earlier versions and what replaced it, or a subject's active entries.
func (s *Service) Get(ctx context.Context, project string, t *store.Thread, args map[string]any) (map[string]any, error) {
	id, _ := args["id"].(string)
	if id == "" {
		subject, _ := args["subject"].(string)
		subject = strings.TrimSuffix(strings.TrimSpace(subject), ".md")
		es, err := s.q.MemoryBySubject(ctx, store.MemoryBySubjectParams{Project: project, Subject: subject})
		if err != nil {
			return nil, err
		}
		var out []map[string]any
		for _, e := range es {
			if s.Visible(e, t) {
				out = append(out, memoryJSON(e))
			}
		}
		return map[string]any{"subject": subject, "entries": out}, nil
	}
	e, err := s.q.GetMemory(ctx, id)
	if err != nil || (e.ProjectID.Valid && e.ProjectID.String != project) || !s.Visible(e, t) {
		return nil, wire.Errf("not_found", "no such memory entry")
	}
	out := memoryJSON(e)
	if vs, err := s.q.MemoryVersions(ctx, id); err == nil && len(vs) > 0 {
		var hist []map[string]any
		for _, v := range vs {
			hist = append(hist, map[string]any{"version": v.Version, "text": v.Body, "by": v.Actor, "updated": v.UpdatedAt.Time.UTC().Format("2006-01-02")})
		}
		out["earlier_versions"] = hist
	}
	// The supersede chain: what this entry replaced, back to the first, and what replaced it.
	var chain []map[string]any
	for prev, n := e.Supersedes, 0; prev != "" && n < 10; n++ {
		p, err := s.q.GetMemory(ctx, prev)
		if err != nil {
			break
		}
		chain = append(chain, map[string]any{"id": p.ID, "text": p.Body, "status": p.Status, "updated": p.UpdatedAt.Time.UTC().Format("2006-01-02")})
		prev = p.Supersedes
	}
	if len(chain) > 0 {
		out["replaced"] = chain
	}
	return out, nil
}

// Read keeps the old file-shaped tool working: a path is a subject.
func (s *Service) Read(ctx context.Context, project, path string) (map[string]any, error) {
	if path != "" {
		subject := strings.TrimSuffix(path, ".md")
		es, err := s.q.MemoryBySubject(ctx, store.MemoryBySubjectParams{Project: project, Subject: subject})
		if err != nil {
			return nil, err
		}
		var texts []string
		for _, e := range es {
			texts = append(texts, e.Body)
		}
		return map[string]any{"path": path, "text": strings.Join(texts, "\n")}, nil
	}
	all, err := s.q.ListMemory(ctx, store.ListMemoryParams{Project: project, Status: "active", Lim: 2000})
	if err != nil {
		return nil, err
	}
	var subjects []string
	for _, e := range all {
		if !slices.Contains(subjects, e.Subject) {
			subjects = append(subjects, e.Subject)
		}
	}
	return map[string]any{"files": subjects}, nil
}
