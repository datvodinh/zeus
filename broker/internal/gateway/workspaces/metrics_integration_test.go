//go:build integration

package workspaces

import (
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().String()
}

func fetch(t *testing.T, url string) (int, string) {
	t.Helper()
	res, err := http.Get(url) //nolint:noctx // a test's own request to its own listener
	if err != nil {
		return 0, err.Error()
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func TestMetricsServeOnTheirOwnListenerAndNotOnThePublicOne(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	cfg.HTTPAddr, cfg.DaemonAddr, cfg.MetricsAddr = freeAddr(t), freeAddr(t), freeAddr(t)
	// Run starts the workspace's loops, which the flags' defaults time.
	cfg.PullPoll, cfg.PullIdle = time.Minute, time.Minute
	h := started(t, cfg)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- h.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("Run: %v", err)
		}
	})
	app, mtr := "http://"+cfg.HTTPAddr, "http://"+cfg.MetricsAddr
	deadline := time.Now().Add(10 * time.Second)
	for {
		if code, _ := fetch(t, app+"/v1/health"); code == http.StatusOK {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the broker did not start")
		}
		time.Sleep(50 * time.Millisecond)
	}
	code, body := fetch(t, mtr+"/metrics")
	if code != http.StatusOK {
		t.Fatalf("/metrics on the metrics listener = %d %s", code, body)
	}
	for _, want := range []string{
		`broker_http_requests_total{code="2xx",group="health",listener="app"}`, "\nbroker_runs_going 0\n",
		"\nbroker_computers_online ", "\ngo_goroutines ",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the metrics have no %q", want)
		}
	}
	if strings.Contains(body, "\nbroker_backup_newest_age_seconds ") {
		t.Error("an age of the newest backup with no backup made")
	}
	if code, body := fetch(t, app+"/metrics"); code == http.StatusOK || strings.Contains(body, "broker_") {
		t.Fatalf("the public listener answers /metrics: %d", code)
	}
	if code, _ := fetch(t, mtr+"/v1/health"); code != http.StatusNotFound {
		t.Fatalf("the metrics listener serves the broker's routes: %d", code)
	}
}
