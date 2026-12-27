package host

import (
	"context"
	"encoding/base64"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	"example.com/app/project/side"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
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
	var freed, set bool
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) (err error) {
		if freed, err = freeing(ctx, tx, func() error {
			return mirrorFleet(ctx, tx, snap.Fields["machines"].GetListValue().GetValues())
		}); err != nil {
			return err
		}
		set, err = mirrorSettings(ctx, tx, snap.Fields["settings"].GetStructValue().GetFields())
		return err
	})
	if err != nil {
		return err
	}
	spent := map[string]float64{}
	for login, usd := range snap.Fields["spent"].GetStructValue().GetFields() {
		spent[login] = usd.GetNumberValue()
	}
	freed = sd.Hub.SpentElsewhere(spent) || freed
	s.connected(ctx, sd, snap.Fields["online"].GetListValue().GetValues())
	// Nothing else places what waited: a computer may have been connected all along as this one saw it.
	if set {
		go sd.Hub.SettingsChanged(context.WithoutCancel(ctx))
	} else if freed {
		go sd.Hub.ReplacePaused(context.WithoutCancel(ctx))
	}
	var away []string
	for _, id := range snap.Fields["away"].GetListValue().GetValues() {
		away = append(away, id.GetStringValue())
	}
	sd.StayAway(context.WithoutCancel(ctx), away)
	if p := snap.Fields["paces"].GetStructValue().GetFields(); p != nil {
		sd.Follow(pacesOf(p))
	}
	sd.State.Resume()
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

// mirrorSettings makes the settings in tx the broker's, and says whether you have changed yours. Once the agents that run
// your projects are others, or in another order, each coordinator begins with the first one again.
func mirrorSettings(ctx context.Context, tx pgx.Tx, settings map[string]*structpb.Value) (changed bool, err error) {
	if _, err := tx.Exec(ctx, `UPDATE coordinator_state SET host_index = 0, switched_until = NULL WHERE host_index > 0
		AND (SELECT value->'coordinatorHosts' FROM settings WHERE key = 'workspace') IS DISTINCT FROM nullif($1, '')::jsonb->'coordinatorHosts'`,
		settings["workspace"].GetStringValue()); err != nil {
		return false, err
	}
	var keys []string
	for key, v := range settings {
		keys = append(keys, key)
		wrote, err := tx.Exec(ctx, `INSERT INTO settings (key, value) VALUES ($1, $2::jsonb)
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value WHERE settings.value <> EXCLUDED.value`, key, v.GetStringValue())
		if err != nil {
			return false, err
		}
		changed = changed || key == "workspace" && wrote.RowsAffected() > 0
	}
	_, err = tx.Exec(ctx, `DELETE FROM settings WHERE (key IN ('workspace', 'agents', 'policy.saved') OR key LIKE 'models:%') AND key <> ALL($1)`, keys)
	return changed, err
}

// pacesOf reads the timings and limits the broker was started with from its mirror; one it leaves out is zero, which
// leaves the project side's own.
func pacesOf(p map[string]*structpb.Value) side.Config {
	ms := func(key string) time.Duration { return time.Duration(p[key].GetNumberValue()) * time.Millisecond }
	return side.Config{
		PullPoll: ms("pull_poll_ms"), PullIdle: ms("pull_idle_ms"), QuestionWait: ms("question_wait_ms"), Retention: ms("retention_ms"),
		CheckpointMaxBytes: int64(p["checkpoint_max_bytes"].GetNumberValue()), CheckpointKeep: ms("checkpoint_keep_ms"),
		ApprovalTTL: ms("approval_ttl_ms"), ScheduleJitter: ms("schedule_jitter_ms"), ScheduleRetryBackoff: ms("schedule_retry_ms"),
	}
}

// connected makes the set of connected computers the one the broker sees. sd is the project side that took the mirror:
// once it is closed it adds nobody, so that the next one hears of each computer.
func (s *Service) connected(ctx context.Context, sd *side.Side, now []*structpb.Value) {
	seen := map[string]bool{}
	for _, v := range now {
		o := v.GetStructValue().GetFields()
		id := o["id"].GetStringValue()
		seen[id] = true
		if d := s.online.Get(id); d != nil {
			d.Rename(o["name"].GetStringValue())
			continue
		}
		d := computers.NewMachine(id, o["name"].GetStringValue(), link{s: s, machine: id})
		if raw, err := base64.StdEncoding.DecodeString(o["box"].GetStringValue()); err == nil && len(raw) > 0 {
			box := &pb.BoxKey{}
			if proto.Unmarshal(raw, box) == nil {
				d.Box = box
			}
		}
		if !s.adds(sd, d) {
			return
		}
		go sd.MachineOnline(context.WithoutCancel(ctx), d)
	}
	for _, d := range s.online.All() {
		if !seen[d.ID] && s.online.Remove(d) {
			sd.MachineGone(ctx, d.ID)
		}
	}
}

func (s *Service) adds(sd *side.Side, d *computers.Machine) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.side != sd {
		return false
	}
	s.online.Add(d)
	return true
}
