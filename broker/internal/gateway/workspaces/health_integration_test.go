//go:build integration

package workspaces

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/broker/internal/worker/alive"
)

// A look at itself finds a broker that cannot serve, says what is missing, and is not misled by what is only slow or
// away: a workspace that opens (its migrations run), and a Postgres that is down.
func TestALookFindsABrokerThatCannotServe(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	cfg.HTTPAddr, cfg.DaemonAddr = freeAddr(t), freeAddr(t)
	h := started(t, cfg)
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- h.Run(ctx) }()
	t.Cleanup(func() {
		stop()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if code, _ := fetch(t, "http://"+cfg.HTTPAddr+"/v1/health"); code == http.StatusOK {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the broker did not start")
		}
	}
	missing := func() []string {
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()
		var m *alive.MissingError
		if err := h.look(ctx); errors.As(err, &m) {
			return m.What
		}
		return nil
	}
	if got := missing(); got != nil {
		t.Fatalf("a broker that works misses %q", got)
	}

	h.mu.Lock()
	if got := missing(); !slices.Equal(got, []string{"the list of workspaces"}) {
		t.Errorf("with the workspaces' lock held for good it misses %q", got)
	}
	h.opening.Store(time.Now().Add(-time.Minute).UnixNano())
	if got := missing(); got != nil {
		t.Errorf("while a workspace opens it misses %q, want nothing: its migrations may run", got)
	}
	h.opening.Store(time.Now().Add(-openMax).UnixNano())
	if got := missing(); !slices.Equal(got, []string{"the list of workspaces"}) {
		t.Errorf("with a workspace that never opens it misses %q", got)
	}
	h.opening.Store(0)
	h.mu.Unlock()

	var taken []*pgxpool.Conn
	for range h.pool.Config().MaxConns {
		c, err := h.pool.Acquire(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		taken = append(taken, c)
	}
	if got := missing(); !slices.Equal(got, []string{"a database connection for sign-in"}) {
		t.Errorf("with every connection of the pool taken it misses %q", got)
	}
	for _, c := range taken {
		c.Release()
	}

	away, err := pgxpool.New(t.Context(), "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	defer away.Close()
	if err := alive.Check(t.Context(), alive.Database("a database connection", away)); err != nil {
		t.Errorf("Postgres is away, and the broker takes itself for stuck: %v", err)
	}
	if got := missing(); got != nil {
		t.Errorf("a broker that works again misses %q", got)
	}
}
