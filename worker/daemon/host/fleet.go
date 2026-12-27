package host

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/structpb"
)

// mirrorFleet makes the records' computers in tx the broker's fleet: each of its rows as the broker has it, and no
// other row that holds one of its keys. A row the fleet no longer has goes, or, while a run still names it, stays
// as a removed computer.
func mirrorFleet(ctx context.Context, tx pgx.Tx, machines []*structpb.Value) error {
	// Every column but the key follows the broker's row, whatever columns the schema has.
	var set string
	if err := tx.QueryRow(ctx, `SELECT string_agg(format('%I = EXCLUDED.%I', column_name, column_name), ', ')
		FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'machines' AND column_name <> 'id'`).Scan(&set); err != nil {
		return err
	}
	ids := []string{}
	for _, m := range machines {
		row, err := json.Marshal(m.GetStructValue().AsMap())
		if err != nil {
			return err
		}
		ids = append(ids, m.GetStructValue().Fields["id"].GetStringValue())
		// A row with this key under another id is this computer as an earlier pairing or broker knew it: the key
		// is the fleet's now, and that row keeps one no real key can be, so the runs that name it keep their row.
		if _, err := tx.Exec(ctx, `UPDATE machines o SET public_key = '\x00'::bytea || convert_to('removed:' || o.id, 'UTF8')
			FROM jsonb_populate_record(null::machines, $1::jsonb) n WHERE o.public_key = n.public_key AND o.id <> n.id`, string(row)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO machines SELECT * FROM jsonb_populate_record(null::machines, $1::jsonb) ON CONFLICT (id) DO UPDATE SET `+set, string(row)); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM machines m WHERE id <> ALL($1) AND NOT EXISTS (SELECT 1 FROM runs r WHERE r.machine_id = m.id)`, ids); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE machines SET status = 'revoked' WHERE id <> ALL($1) AND status <> 'revoked'`, ids)
	return err
}

// freeing says whether apply leaves a computer that was held back until it updated itself no longer so.
func freeing(ctx context.Context, tx pgx.Tx, apply func() error) (bool, error) {
	var held []string
	if err := tx.QueryRow(ctx, `SELECT coalesce(array_agg(id), '{}') FROM machines WHERE facts->>'updateTo' <> ''`).Scan(&held); err != nil {
		return false, err
	}
	if err := apply(); err != nil || len(held) == 0 {
		return false, err
	}
	var freed bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM machines WHERE id = ANY($1) AND coalesce(facts->>'updateTo', '') = '')`, held).Scan(&freed)
	return freed, err
}
