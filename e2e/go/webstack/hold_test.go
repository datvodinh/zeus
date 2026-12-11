package webstack

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/e2e/stack"
)

// holdRoutes hold up a paired computer's records, so a project moving to it stays on its way until let go: a lock on
// a table the move writes, which it waits for.
func (ws *webStack) holdRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /broker/{id}/machine/{name}/hold/{to}", func(w http.ResponseWriter, r *http.Request) {
		wb, err := ws.get(r.PathValue("id"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		ws.mu.Lock()
		m := wb.machines[r.PathValue("name")]
		ws.mu.Unlock()
		if m == nil || m.RecordsSchema() == "" {
			reply(w, nil, fmt.Errorf("no machine %s with records", r.PathValue("name")))
			return
		}
		key := r.PathValue("id") + "/" + r.PathValue("name")
		if r.PathValue("to") == "off" {
			if tx, ok := ws.holds.LoadAndDelete(key); ok {
				_ = tx.(pgx.Tx).Rollback(context.Background())
				_ = tx.(pgx.Tx).Conn().Close(context.Background())
			}
			reply(w, map[string]bool{"ok": true}, nil)
			return
		}
		tx, err := hold(r.Context(), wb.b, m.RecordsSchema())
		if err != nil {
			reply(w, nil, err)
			return
		}
		ws.holds.Store(key, tx)
		reply(w, map[string]bool{"ok": true}, nil)
	})
}

// hold takes the lock once the computer's records are open.
func hold(ctx context.Context, b *stack.Broker, schema string) (pgx.Tx, error) {
	for end := time.Now().Add(30 * time.Second); ; {
		if b.Strings(`SELECT count(*)::text FROM information_schema.tables WHERE table_schema = $1 AND table_name = 'file_uploads'`, schema)[0] == "1" {
			break
		}
		if time.Now().After(end) {
			return nil, fmt.Errorf("the records in %s never opened", schema)
		}
		time.Sleep(100 * time.Millisecond)
	}
	conn, err := pgx.Connect(context.WithoutCancel(ctx), b.DB)
	if err != nil {
		return nil, err
	}
	tx, err := conn.Begin(context.WithoutCancel(ctx))
	if err == nil {
		_, err = tx.Exec(ctx, `LOCK TABLE `+schema+`.file_uploads IN EXCLUSIVE MODE`)
	}
	if err != nil {
		_ = conn.Close(context.WithoutCancel(ctx))
		return nil, err
	}
	return tx, nil
}
