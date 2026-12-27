package homes

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"sort"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// mirrored are the settings the project side reads and the control side owns: the workspace's settings, its agents
// and saved approval rules, and the model lists each harness reported (keys that start with "models:").
const mirrored = `SELECT key, value FROM settings WHERE key IN ('workspace', 'agents', 'policy.saved') OR key LIKE 'models:%' ORDER BY key`

// snapshot is the mirror as it stands: every computer's row, those settings, who is connected and who stays away.
func (s *Service) snapshot(ctx context.Context) (*structpb.Struct, error) {
	var machines, away []any
	rows, err := s.pool.Query(ctx, `SELECT to_jsonb(m) FROM machines m ORDER BY id`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			rows.Close()
			return nil, err
		}
		var row map[string]any
		if err := json.Unmarshal(raw, &row); err != nil {
			rows.Close()
			return nil, err
		}
		machines = append(machines, row)
		since, gone := s.online.AwayFor(row["id"].(string))
		if !gone {
			// It changes every few seconds, and the mirror is sent only when something else changed. Of a computer that is
			// away it says since when.
			delete(row, "last_seen")
		} else if since >= s.MoveAfter {
			away = append(away, row["id"])
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	settings := map[string]any{}
	rows, err = s.pool.Query(ctx, mirrored)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var key string
		var raw []byte
		if err := rows.Scan(&key, &raw); err != nil {
			rows.Close()
			return nil, err
		}
		// The value goes as its JSON text, so the copy is the same bytes whatever is inside.
		settings[key] = string(raw)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var online []any
	for _, d := range s.online.All() {
		o := map[string]any{"id": d.ID, "name": d.Name()}
		if d.Box != nil {
			if b, err := proto.Marshal(d.Box); err == nil {
				o["box"] = base64.StdEncoding.EncodeToString(b)
			}
		}
		online = append(online, o)
	}
	sort.Slice(online, func(i, j int) bool {
		return online[i].(map[string]any)["id"].(string) < online[j].(map[string]any)["id"].(string)
	})
	// What the broker was started with and the project side on a computer follows too.
	p := s.Paces
	paces := map[string]any{
		"pull_poll_ms": float64(p.PullPoll.Milliseconds()), "pull_idle_ms": float64(p.PullIdle.Milliseconds()),
		"question_wait_ms": float64(p.QuestionWait.Milliseconds()), "retention_ms": float64(p.Retention.Milliseconds()),
		"checkpoint_max_bytes": float64(p.CheckpointMaxBytes), "checkpoint_keep_ms": float64(p.CheckpointKeep.Milliseconds()),
		"approval_ttl_ms": float64(p.ApprovalTTL.Milliseconds()), "schedule_jitter_ms": float64(p.ScheduleJitter.Milliseconds()),
		"schedule_retry_ms": float64(p.ScheduleRetry.Milliseconds()),
	}
	return structpb.NewStruct(map[string]any{"machines": machines, "settings": settings, "online": online, "away": away, "paces": paces})
}

// spent is what each key has cost today on the computers other than machine: the daily limit is for all of them.
func (s *Service) spent(machine string) *structpb.Value {
	s.sharing.Lock()
	defer s.sharing.Unlock()
	out := &structpb.Struct{Fields: map[string]*structpb.Value{}}
	for login, usd := range s.shared.Elsewhere(machine) {
		out.Fields[login] = structpb.NewNumberValue(usd)
	}
	return structpb.NewStructValue(out)
}

// Sync sends the mirror to each computer whose project side runs, when it differs from what that computer last
// took. The broker calls it every second and when a computer comes or goes.
func (s *Service) Sync(ctx context.Context) {
	s.syncing.Lock()
	defer s.syncing.Unlock()
	s.mu.Lock()
	var to []*home
	for _, h := range s.homes {
		if h.greeted {
			to = append(to, h)
		}
	}
	s.mu.Unlock()
	if len(to) == 0 {
		return
	}
	snap, err := s.snapshot(ctx)
	if err != nil {
		s.logger.Error("mirror", "err", err)
		return
	}
	for _, h := range to {
		snap.Fields["spent"] = s.spent(h.d.ID)
		body, err := proto.MarshalOptions{Deterministic: true}.Marshal(snap)
		if err != nil {
			s.logger.Error("mirror", "err", err)
			return
		}
		sum := sha256.Sum256(body)
		s.mu.Lock()
		same := h.sent == sum
		s.mu.Unlock()
		if same {
			continue
		}
		// A computer whose standby took a project over sets its own rows of it aside first, and one that held a
		// project deleted while it was away deletes it: once it took the mirror its project side is routed work.
		s.drops(ctx, h)
		if err := s.Asides(ctx, h.d.ID); err != nil {
			s.logger.Warn("a project its standby took is not set aside yet", "machine", h.d.ID, "err", err)
			continue
		}
		if _, err := h.tun.Call(ctx, &pb.HostFrame{Kind: tunnel.KindMirror, Body: body}); err != nil {
			s.logger.Warn("mirror not taken", "machine", h.d.ID, "err", err)
			continue
		}
		first := s.tookMirror(h, sum)
		if first {
			// It also learns which streams the apps follow now, and an app that began to follow one of its streams
			// while it was away reads it now.
			go s.TellWatched(context.WithoutCancel(ctx))
			s.catchUp()
			// And the broker reads what that computer's Inbox and list of projects hold that it has not.
			go s.readShared(context.WithoutCancel(ctx), h.d.ID)
		}
	}
}

// ComputerRemoved has the computers that hold projects move their runs off a computer you removed. They take the
// mirror that says it is removed first: what they then say of it must not read it from a row that still has it in.
func (s *Service) ComputerRemoved(ctx context.Context, machine, why string) {
	s.Sync(ctx)
	s.Tell(ctx, &pb.HostFrame{Kind: tunnel.KindMachineLost, Machine: machine, Body: []byte(why)})
}
