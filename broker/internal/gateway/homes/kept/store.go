package kept

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/proto"

	pb "example.com/app/shared/gen/protocolv1"
)

// Postgres keeps the log in shared_kept and shared_marks.
type Postgres struct{ Pool *pgxpool.Pool }

func (p Postgres) Load(ctx context.Context) ([]Row, map[Mark]uint64, error) {
	rows, err := p.Pool.Query(ctx, `SELECT stream, machine_id, event FROM shared_kept`)
	if err != nil {
		return nil, nil, err
	}
	var out []Row
	for rows.Next() {
		var r Row
		var body []byte
		if err := rows.Scan(&r.Stream, &r.Machine, &body); err != nil {
			rows.Close()
			return nil, nil, err
		}
		r.Event = &pb.StreamEvent{}
		if proto.Unmarshal(body, r.Event) == nil {
			out = append(out, r)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	marks := map[Mark]uint64{}
	rows, err = p.Pool.Query(ctx, `SELECT machine_id, stream, seq FROM shared_marks`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var m Mark
		var seq uint64
		if err := rows.Scan(&m.Machine, &m.Stream, &seq); err != nil {
			return nil, nil, err
		}
		marks[m] = seq
	}
	return out, marks, rows.Err()
}

func (p Postgres) Keep(ctx context.Context, r Row, mark *Mark, seq uint64) error {
	body, err := proto.Marshal(r.Event)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, p.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO shared_kept (stream, item, machine_id, seq, event) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (stream, item) DO UPDATE SET machine_id = EXCLUDED.machine_id, seq = EXCLUDED.seq, event = EXCLUDED.event
			WHERE shared_kept.seq < EXCLUDED.seq`, r.Stream, r.Event.Id, r.Machine, r.Event.Seq, body); err != nil {
			return err
		}
		if mark == nil {
			return nil
		}
		_, err := tx.Exec(ctx, `INSERT INTO shared_marks (machine_id, stream, seq) VALUES ($1, $2, $3)
			ON CONFLICT (machine_id, stream) DO UPDATE SET seq = GREATEST(shared_marks.seq, EXCLUDED.seq)`, mark.Machine, mark.Stream, seq)
		return err
	})
}

func (p Postgres) SetMark(ctx context.Context, m Mark, seq uint64) error {
	_, err := p.Pool.Exec(ctx, `INSERT INTO shared_marks (machine_id, stream, seq) VALUES ($1, $2, $3)
		ON CONFLICT (machine_id, stream) DO UPDATE SET seq = EXCLUDED.seq`, m.Machine, m.Stream, seq)
	return err
}

func (p Postgres) Drop(ctx context.Context, stream, item string) error {
	_, err := p.Pool.Exec(ctx, `DELETE FROM shared_kept WHERE stream = $1 AND item = $2`, stream, item)
	return err
}
