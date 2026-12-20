package media

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

// Main runs the media process (`media`, or `broker media` in the stack's image), or one of its checks: `health`
// and `probe` ask the running process over its internal API, for the container's health check and for doctor.
func Main(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("media", flag.ContinueOnError)
	dataDir := fs.String("data", env("MEDIA_DATA_DIR", "./data"), "the broker's data folder, read for each workspace's CA and this process's certificate")
	publicIP := fs.String("public-ip", env("MEDIA_PUBLIC_IP", ""), "a fixed address apps and computers reach, in every offer; none to follow -public-host")
	publicHost := fs.String("public-host", env("MEDIA_PUBLIC_HOST", ""), "the broker's host name, looked up each minute for the address apps and computers reach")
	computers := fs.String("computers", env("MEDIA_COMPUTERS_ADDR", ":4443"), "UDP address for computers' QUIC links")
	webrtc := fs.String("webrtc", env("MEDIA_WEBRTC_ADDR", ":4444"), "UDP address for viewers' WebRTC")
	turnAddr := fs.String("turn", env("MEDIA_TURN_ADDR", ":3478"), "UDP address for TURN")
	apiAddr := fs.String("api", env("MEDIA_API_ADDR", "127.0.0.1:8090"), "the broker's internal API, on the stack's network only")
	if err := fs.Parse(args); err != nil {
		return err
	}
	token := os.Getenv("MEDIA_API_TOKEN")
	if token == "" {
		return errors.New("MEDIA_API_TOKEN is not set: the internal API answers only the broker")
	}
	switch fs.Arg(0) {
	case "health":
		return ask(*apiAddr, token, "/v1/health", nil)
	case "probe":
		var p Probe
		if err := ask(*apiAddr, token, "/v1/probe", &p); err != nil {
			return err
		}
		report(out, p)
		if !p.OK() {
			return errors.New("a port did not answer")
		}
		return nil
	case "":
	default:
		return fmt.Errorf("no command %q: health or probe, or none to serve", fs.Arg(0))
	}
	ctx, cancel := context.WithTimeout(context.Background(), probeWait)
	ip, err := startAddress(ctx, *publicIP, *publicHost, lookup4)
	cancel()
	if err != nil {
		return err
	}
	follow := *publicHost
	if *publicIP != "" {
		follow = ""
	}
	return serve(Config{DataDir: *dataDir, PublicIP: ip, Log: slog.New(slog.NewJSONHandler(os.Stderr, nil))},
		[3]string{*computers, *webrtc, *turnAddr}, *apiAddr, token, follow)
}

// serve runs the media process until it is stopped, following host's address when host is set.
func serve(cfg Config, addrs [3]string, apiAddr, token, host string) error {
	var conns [3]net.PacketConn
	defer func() {
		for _, c := range conns {
			if c != nil {
				_ = c.Close()
			}
		}
	}()
	for i, a := range addrs {
		c, err := net.ListenPacket("udp4", a)
		if err != nil {
			return err
		}
		conns[i] = c
	}
	m, err := New(cfg, Listeners{Computers: conns[0], WebRTC: conns[1], TURN: conns[2]})
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	api := &http.Server{Addr: apiAddr, Handler: m.Handler(token), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := api.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			cfg.Log.Error("media: the internal API", "err", err)
			stop()
		}
	}()
	if host != "" {
		go m.Follow(ctx, host, lookEvery, lookup4)
	}
	cfg.Log.Info("media: serving", "computers", addrs[0], "webrtc", addrs[1], "turn", addrs[2], "api", apiAddr,
		"public", m.PublicIP().String(), "host", host)
	err = m.Serve(ctx)
	sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = api.Shutdown(sctx)
	return err
}

// ask calls the running media process's internal API on this host.
func ask(apiAddr, token, path string, v any) error {
	host, port, err := net.SplitHostPort(apiAddr)
	if err != nil {
		return err
	}
	if host == "" || host == "0.0.0.0" {
		host = "127.0.0.1"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*probeWait)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+net.JoinHostPort(host, port)+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("%s: %s %s", path, resp.Status, b)
	}
	if v == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

func report(out io.Writer, p Probe) {
	for _, r := range []struct{ name, err string }{
		{"the computers' port (QUIC)", p.Computers}, {"the TURN port", p.TURN}, {"the WebRTC port", p.WebRTC},
	} {
		if r.err == "" {
			_, _ = fmt.Fprintf(out, "ok %s answers at the public address\n", r.name)
		} else {
			_, _ = fmt.Fprintf(out, "FAIL %s: %s\n", r.name, r.err)
		}
	}
}
