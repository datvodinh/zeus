package backup

import (
	"context"
	"encoding/json"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"
)

// goneSetting is the settings row that holds, by project, since when (unix ms) a backup's project was in no place.
// A settings row and not a column: a migration would change every computer's records schema for a broker table.
const goneSetting = "backup.gone"

// goneFor is how long a backup outlives its project. A project in the middle of a restore or a move is in no place
// for a moment; a deleted backup is never recovered, so the wait is long.
const goneFor = 7 * 24 * time.Hour

// dropBackup says whether the backup of a project goes: it was deleted, or the places every project is kept were read
// and it has been in none of them since since for at least wait. A project in any place keeps its backup.
func dropBackup(deleted, read, known bool, since, now time.Time, wait time.Duration) bool {
	if deleted {
		return true
	}
	return read && !known && !since.IsZero() && now.Sub(since) >= wait
}

// dropGone deletes the backups of projects that are gone: deleted ones at once, and ones in no place once they have
// been so for goneFor. Since when each was in no place is kept in the broker's settings, across restarts. The
// caller holds going.
func (s *Service) dropGone(ctx context.Context, now time.Time) {
	known, err := s.homes.Known(ctx)
	if err != nil {
		return
	}
	rows, err := s.pool.Query(ctx, `SELECT project_id FROM project_backups`)
	if err != nil {
		return
	}
	projects, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return
	}
	was := s.goneSince(ctx)
	next := map[string]int64{}
	for _, p := range projects {
		if known[p] {
			continue
		}
		since := now
		if ms, had := was[p]; had {
			since = time.UnixMilli(ms)
		}
		if !dropBackup(s.homes.Deleted(ctx, p), true, false, since, now, s.goneFor) {
			next[p] = since.UnixMilli()
			continue
		}
		if err := s.forget(ctx, p); err != nil {
			next[p] = since.UnixMilli()
			s.logger.Warn("the backup of a project that is gone is not deleted", "project", p, "err", err)
			continue
		}
		s.logger.Info("the backup of a project that is gone deleted", "project", p, "since", since.UTC().Format(time.RFC3339))
	}
	if !maps.Equal(was, next) {
		s.setGoneSince(ctx, next)
	}
}

func (s *Service) goneSince(ctx context.Context) map[string]int64 {
	out := map[string]int64{}
	var raw []byte
	if err := s.pool.QueryRow(ctx, `SELECT value FROM settings WHERE key = $1`, goneSetting).Scan(&raw); err != nil {
		return out
	}
	_ = json.Unmarshal(raw, &out)
	return out
}

func (s *Service) setGoneSince(ctx context.Context, since map[string]int64) {
	raw, err := json.Marshal(since)
	if err == nil {
		_, err = s.pool.Exec(ctx, `INSERT INTO settings (key, value) VALUES ($1, $2) ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, goneSetting, raw)
	}
	if err != nil {
		s.logger.Warn("since when backups' projects are gone is not kept", "err", err)
	}
}
