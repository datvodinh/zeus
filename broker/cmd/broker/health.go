package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"syscall"
	"time"

	"example.com/app/broker/internal/worker/alive"
)

// silentMax is how long a broker may take connections and answer none before its container's health check ends it.
const silentMax = time.Minute

// health asks the broker listening on addr (its -http address) for /v1/health, from the same computer.
func health(addr string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	status, err := alive.Ask(ctx, addr)
	if err != nil {
		return err
	}
	if status != http.StatusOK {
		return fmt.Errorf("health: %d %s", status, http.StatusText(status))
	}
	return nil
}

// healthOrEnd is the check of the broker's container. It ends a broker that answers nobody, so Docker starts it again:
// by itself Docker only calls such a container unhealthy.
func healthOrEnd(addr string) error {
	return endSilent(func() error { return health(addr) }, silentMax, endContainer)
}

// endSilent asks until there is an answer, whatever it is, and calls end once there was none for most. A broker that
// refuses connections is not silent: it is starting, or its migrations run.
func endSilent(ask func() error, most time.Duration, end func() error) error {
	for from := time.Now(); ; {
		err := ask()
		if !errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		if time.Since(from) >= most {
			return errors.Join(fmt.Errorf("the broker answered nobody for %v and is ended", most), end())
		}
	}
}

// endContainer ends the first process of this container, which writes what it was doing to its log. Outside the
// broker's container that is another program, and nothing is ended.
func endContainer() error {
	self, err := os.Stat("/proc/self/exe")
	if err != nil {
		return err
	}
	first, err := os.Stat("/proc/1/exe")
	if err != nil {
		return err
	}
	if !os.SameFile(self, first) {
		return errors.New("health -end ends the broker in its own container only")
	}
	_ = syscall.Kill(1, syscall.SIGCONT)
	return syscall.Kill(1, syscall.SIGQUIT)
}
