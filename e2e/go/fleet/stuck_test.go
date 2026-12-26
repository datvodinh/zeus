package fleet

import (
	"context"
	"net/http"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A broker with no database connection left to give answers nobody and does not end, so nothing that runs it starts it
// again. It notices, writes what it was stuck on and starts over, and the apps and computers are back by themselves.
func TestAStuckBrokerStartsOver(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-stuck-after", "3s"}})
	owner, app := b.Owner()
	app.Subscribe("fleet")
	b.Pair(app, stack.MachineOpts{Name: "solo", Role: "code"})
	log := func(line string) int { return strings.Count(b.Proc.Output(), line) }

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	db, err := pgx.Connect(ctx, b.DB)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close(context.WithoutCancel(ctx)) }()
	if _, err := db.Exec(ctx, `BEGIN; LOCK TABLE web_sessions IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}
	// As many requests as the broker has connections for sign-in, each waiting for the lock with one of them.
	for range max(4, runtime.NumCPU()) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.URL+"/v1/auth/state", http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Cookie", owner.Cookie())
		go func() {
			if res, err := http.DefaultClient.Do(req); err == nil {
				_ = res.Body.Close()
			}
		}()
	}

	stack.Eventually(t, 30*time.Second, "the broker to notice that it is stuck", func() bool { return log("the broker is stuck and starts over") == 1 })
	if _, err := db.Exec(ctx, `ROLLBACK`); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 30*time.Second, "the broker to serve again", func() bool { return log("broker listening") == 2 })
	if log("a database connection for sign-in") == 0 || log("goroutine profile:") == 0 {
		t.Error("its log does not say what it was stuck on")
	}
	later := owner.Open()
	stack.Eventually(t, 30*time.Second, "the computer to be back", func() bool {
		res, err := later.Try(&pb.Request_MachineList{MachineList: &pb.MachineList{}})
		ms := res.GetMachines().GetMachines()
		return err == nil && len(ms) == 1 && ms[0].Online
	})
	time.Sleep(4 * time.Second)
	if n := log("the broker is stuck and starts over"); n != 1 {
		t.Errorf("it started over %d times, want once", n)
	}
}
