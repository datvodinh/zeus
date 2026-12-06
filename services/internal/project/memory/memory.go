// Package memory is project memory.
package memory

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	pb "example.com/app/services/gen/protocolv1"

	"example.com/app/services/internal/common/secrets"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/eventlog"
	"example.com/app/services/internal/project/state"
)

// Project memory: typed entries with who wrote them. Workers propose, the coordinator curates, the person overrides,
// and only the person's own words make rules. Every run gets the same budgeted brief (state board, rules,
// commitments, knowledge) whatever harness it runs on; the rest is a memory_search away.

var memoryKinds = []string{"fact", "decision", "rule", "preference", "commitment", "pointer", "lesson"}

const (
	memoryBodyMax      = 600
	memoryPinnedMax    = 40 // per project
	memoryPinnedMaxWS  = 20 // workspace-wide
	memoryProposalsMax = 3  // per run (one turn and its follow-ups)
	briefBudget        = 6000
	briefNowBudget     = 2000
)

// memProposals holds each run's proposals for this turn: capped so a chatty agent cannot flood the curator, and
// listed in the thread.idle wake so the coordinator reviews them.
var memProposals sync.Map

type runProposals struct {
	mu  sync.Mutex
	ids []string
}

// TakeProposals returns and forgets the proposals a run made this turn.
func (s *Service) TakeProposals(run string) []string {
	v, ok := memProposals.LoadAndDelete(run)
	if !ok {
		return nil
	}
	p := v.(*runProposals)
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.ids
}

func memoryJSON(e store.MemoryEntry) map[string]any {
	scope := "project"
	if !e.ProjectID.Valid {
		scope = "workspace"
	}
	m := map[string]any{
		"id": e.ID, "kind": e.Kind, "subject": e.Subject, "text": e.Body, "status": e.Status, "version": e.Version,
		"pinned": e.Pinned, "scope": scope, "by": e.Actor, "updated": e.UpdatedAt.Time.UTC().Format("2006-01-02"),
	}
	if e.Env != "" {
		m["env"] = e.Env
	}
	if e.ThreadID != "" {
		m["thread"] = e.ThreadID
	}
	if e.SupersededBy != "" {
		m["superseded_by"] = e.SupersededBy
	}
	if e.Supersedes != "" {
		m["supersedes"] = e.Supersedes
	}
	if e.DueAt.Valid {
		m["due"] = e.DueAt.Time.UTC().Format(time.RFC3339)
	}
	if e.ExpiresAt.Valid {
		m["expires_at"] = e.ExpiresAt.Time.UTC().Format(time.RFC3339)
	}
	return m
}

// Visible: env-scoped entries reach only sessions in that environment; the coordinator (nil thread) sees all.
func (s *Service) Visible(e store.MemoryEntry, t *store.Thread) bool {
	return t == nil || e.Env == "" || e.Env == s.host.Env(*t)
}

func memArgs(args map[string]any) (kind, subject, text string) {
	str := func(k string) string { v, _ := args[k].(string); return strings.TrimSpace(v) }
	kind, subject, text = str("kind"), str("subject"), str("text")
	if subject == "" {
		subject = strings.TrimSuffix(str("path"), ".md")
	}
	return kind, subject, text
}

func checkMemory(kind, subject, text string) error {
	if !slices.Contains(memoryKinds, kind) {
		return bad("kind is one of %s", strings.Join(memoryKinds, ", "))
	}
	if subject == "" || len(subject) > 80 {
		return bad("subject is 1 to 80 characters, e.g. checkout or deploy")
	}
	if text == "" {
		return bad("text is empty")
	}
	if len([]rune(text)) > memoryBodyMax {
		return bad("text is over %d characters: keep the fact short and put the detail in a project file, then point to it", memoryBodyMax)
	}
	if secrets.Match([]byte(text)) {
		return bad("that looks like a secret; memory never holds credentials")
	}
	return nil
}

// humanSaid returns the person's chat message with this id in the project, so a rule can cite their own words.
func (s *Service) humanSaid(ctx context.Context, project, id string) (string, bool) {
	if id == "" {
		return "", false
	}
	evs, err := s.log.Last(ctx, eventlog.ChatStream(project), []string{"chat.message"}, 2000)
	if err != nil {
		return "", false
	}
	for _, ev := range evs {
		if m := ev.GetChatMessage(); m != nil && ev.Id == id && m.Author == "human" {
			return m.Text, true
		}
	}
	return "", false
}

func (s *Service) pinnedFull(ctx context.Context, project string, workspace bool) bool {
	scope, limit := project, memoryPinnedMax
	if workspace {
		scope, limit = "", memoryPinnedMaxWS
	}
	n, err := s.q.CountPinned(ctx, scope)
	return err == nil && n >= int64(limit)
}

// Host is what memory needs from the rest of the broker.
type Host interface {
	// Wake wakes the project's coordinator with an event from memory.
	Wake(ctx context.Context, project, kind, id, subject, body string)
	TimeZone(ctx context.Context) *time.Location
	// Env is the environment a thread runs in.
	Env(t store.Thread) string
	// VisibleTo reports whether thread from may see thread to.
	VisibleTo(ctx context.Context, from, to store.Thread) bool
	PendingApprovals(ctx context.Context) ([]*pb.Approval, error)
	Schedules(ctx context.Context, project string) ([]*pb.Schedule, error)
	// MergeProposal merges a memory proposal's pull request into the integration branch, as the coordinator.
	MergeProposal(ctx context.Context, project string, number int) error
}

// Service is project memory: the tools agents call, the brief every run gets and the nightly upkeep.
type Service struct {
	q     *store.Queries
	log   *eventlog.Log
	host  Host
	files *state.Service
	slog  *slog.Logger
	syncs syncs
}

// New builds project memory; files is the state writer its files go through, nil where memory is rows only.
func New(q *store.Queries, log *eventlog.Log, host Host, files *state.Service, logger *slog.Logger) *Service {
	return &Service{q: q, log: log, host: host, files: files, slog: logger}
}

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

func anyStrings(v any) []string {
	arr, _ := v.([]any)
	var out []string
	for _, x := range arr {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
