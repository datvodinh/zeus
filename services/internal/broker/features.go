package broker

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/files"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/memory"
	"example.com/app/services/internal/broker/schedules"
)

// features are the broker's feature packages (docs/structure.md). Each one reaches the rest of the broker only
// through its Host, implemented in <feature>_host.go.
type features struct {
	online    *fleet.Online
	schedules *schedules.Service
	memory    *memory.Service
	files     *files.Service
}

func newFeatures(s *Server, cfg Config, pool *pgxpool.Pool, q *store.Queries) features {
	return features{
		online:    fleet.NewOnline(),
		schedules: schedules.New(schedules.Config{Jitter: cfg.ScheduleJitter, RetryBackoff: cfg.ScheduleRetryBackoff}, pool, q, s.log, scheduleHost{s}),
		memory:    memory.New(q, s.log, memoryHost{s}),
		files:     files.New(q, s.blobs, filesHost{s}),
	}
}
