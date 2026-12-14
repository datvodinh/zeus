// Command media is the media process: computers' QUIC links in, their video and sound out to viewers over WebRTC,
// with an embedded TURN server, driven by the broker over an internal API on the stack's network.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/app/broker/pkg/media"
)

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "media:", err)
		os.Exit(1)
	}
}

func run() error {
	dataDir := flag.String("data", env("MEDIA_DATA_DIR", "./data"), "the broker's data folder, read for each workspace's CA and this process's certificate")
	publicIP := flag.String("public-ip", env("MEDIA_PUBLIC_IP", ""), "the address apps reach, in every offer and as the TURN relay's")
	computers := flag.String("computers", env("MEDIA_COMPUTERS_ADDR", ":4443"), "UDP address for computers' QUIC links")
	webrtc := flag.String("webrtc", env("MEDIA_WEBRTC_ADDR", ":4444"), "UDP address for viewers' WebRTC")
	turnAddr := flag.String("turn", env("MEDIA_TURN_ADDR", ":3478"), "UDP address for TURN")
	apiAddr := flag.String("api", env("MEDIA_API_ADDR", "127.0.0.1:8090"), "the broker's internal API, on the stack's network only")
	flag.Parse()
	token := os.Getenv("MEDIA_API_TOKEN")
	if token == "" {
		return errors.New("MEDIA_API_TOKEN is not set: the internal API answers only the broker")
	}
	ip := net.ParseIP(*publicIP)
	if ip == nil || ip.To4() == nil {
		return fmt.Errorf("public IP %q is not an IPv4 address", *publicIP)
	}
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	var ln media.Listeners
	for _, l := range []struct {
		addr string
		to   *net.PacketConn
	}{{*computers, &ln.Computers}, {*webrtc, &ln.WebRTC}, {*turnAddr, &ln.TURN}} {
		c, err := net.ListenPacket("udp4", l.addr)
		if err != nil {
			return err
		}
		*l.to = c
	}
	defer func() {
		for _, c := range []net.PacketConn{ln.Computers, ln.WebRTC, ln.TURN} {
			if c != nil {
				_ = c.Close()
			}
		}
	}()
	m, err := media.New(media.Config{DataDir: *dataDir, PublicIP: ip, Log: log}, ln)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	api := &http.Server{Addr: *apiAddr, Handler: m.Handler(token), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := api.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("media: the internal API", "err", err)
			stop()
		}
	}()
	log.Info("media: serving", "computers", *computers, "webrtc", *webrtc, "turn", *turnAddr, "api", *apiAddr)
	err = m.Serve(ctx)
	sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = api.Shutdown(sctx)
	return err
}
