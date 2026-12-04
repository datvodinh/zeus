package host

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/computers"
)

// mirror takes the broker's copy of what the project side reads from the control side and makes the records say
// the same: your computers' rows, the workspace's settings, and who is connected.
func (s *Service) mirror(ctx context.Context, body []byte) error {
	var snap structpb.Struct
	if err := proto.Unmarshal(body, &snap); err != nil {
		return wire.Errf("bad_request", "the mirror does not parse")
	}
	s.mu.Lock()
	pool, sd := s.pool, s.side
	s.mu.Unlock()
	if sd == nil {
		return errors.New("the project side is not running")
	}
	s.mirroring.Lock()
	defer s.mirroring.Unlock()
	var ids, keys []string
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		// Every column but the key follows the broker's row, whatever columns the schema has.
		var set string
		if err := tx.QueryRow(ctx, `SELECT string_agg(format('%I = EXCLUDED.%I', column_name, column_name), ', ')
			FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'machines' AND column_name <> 'id'`).Scan(&set); err != nil {
			return err
		}
		for _, m := range snap.Fields["machines"].GetListValue().GetValues() {
			row, err := json.Marshal(m.GetStructValue().AsMap())
			if err != nil {
				return err
			}
			ids = append(ids, m.GetStructValue().Fields["id"].GetStringValue())
			if _, err := tx.Exec(ctx, `INSERT INTO machines SELECT * FROM jsonb_populate_record(null::machines, $1::jsonb) ON CONFLICT (id) DO UPDATE SET `+set, string(row)); err != nil {
				return err
			}
		}
		for key, v := range snap.Fields["settings"].GetStructValue().GetFields() {
			keys = append(keys, key)
			if _, err := tx.Exec(ctx, `INSERT INTO settings (key, value) VALUES ($1, $2::jsonb) ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, key, v.GetStringValue()); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `DELETE FROM settings WHERE (key IN ('workspace', 'agents', 'policy.saved') OR key LIKE 'models:%') AND key <> ALL($1)`, keys)
		return err
	})
	if err != nil {
		return err
	}
	// A computer you removed goes, unless the records still name it (its runs keep their row).
	_, _ = pool.Exec(ctx, `DELETE FROM machines WHERE id <> ALL($1)`, ids)
	s.connected(ctx, snap.Fields["online"].GetListValue().GetValues())
	if p := snap.Fields["paces"].GetStructValue().GetFields(); p != nil {
		ms := func(key string) time.Duration { return time.Duration(p[key].GetNumberValue()) * time.Millisecond }
		sd.Forge.SetPace(ms("pull_poll_ms"), ms("pull_idle_ms"))
	}
	if s.announce.CompareAndSwap(true, false) {
		if rows, err := pool.Query(ctx, `SELECT id FROM projects`); err == nil {
			ids, _ := pgx.CollectRows(rows, pgx.RowTo[string])
			for _, id := range ids {
				sd.Projects.Changed(context.WithoutCancel(ctx), id, true)
			}
		}
	}
	return nil
}

// connected makes the set of connected computers the one the broker sees.
func (s *Service) connected(ctx context.Context, now []*structpb.Value) {
	s.mu.Lock()
	sd := s.side
	s.mu.Unlock()
	seen := map[string]bool{}
	for _, v := range now {
		o := v.GetStructValue().GetFields()
		id := o["id"].GetStringValue()
		seen[id] = true
		if s.online.Is(id) {
			continue
		}
		d := computers.NewMachine(id, o["name"].GetStringValue(), link{s: s, machine: id})
		if raw, err := base64.StdEncoding.DecodeString(o["box"].GetStringValue()); err == nil && len(raw) > 0 {
			box := &pb.BoxKey{}
			if proto.Unmarshal(raw, box) == nil {
				d.Box = box
			}
		}
		s.online.Add(d)
		go sd.MachineOnline(context.WithoutCancel(ctx), d)
	}
	for _, d := range s.online.All() {
		if !seen[d.ID] && s.online.Remove(d) {
			sd.MachineGone(ctx, d.ID)
		}
	}
}
