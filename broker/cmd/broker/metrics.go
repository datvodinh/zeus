package main

import (
	"errors"
	"net"

	"example.com/app/broker/internal/server"
)

// metricsApart refuses a metrics address that is one of the broker's other listeners: the metrics would be served
// where the apps and computers reach it, or the broker would not start.
func metricsApart(cfg *server.Config) error {
	if cfg.MetricsAddr == "" {
		return nil
	}
	if _, port, err := net.SplitHostPort(cfg.MetricsAddr); err != nil || port == "" {
		return errors.New("-metrics (BROKER_METRICS_ADDR) is host:port, such as 127.0.0.1:9090")
	}
	others := []string{cfg.HTTPAddr, cfg.DaemonAddr}
	if cfg.TLS.On {
		others = append(others, cfg.TLS.HTTPSAddr, cfg.TLS.ACMEAddr)
	}
	for _, o := range others {
		if samePort(o, cfg.MetricsAddr) {
			return errors.New("-metrics (BROKER_METRICS_ADDR) needs a listener of its own, not " + o)
		}
	}
	return nil
}

// samePort says whether two listen addresses would take the same port: an empty host or 0.0.0.0 takes every one.
func samePort(a, b string) bool {
	ah, ap, err1 := net.SplitHostPort(a)
	bh, bp, err2 := net.SplitHostPort(b)
	if err1 != nil || err2 != nil || ap != bp {
		return false
	}
	every := func(h string) bool { return h == "" || h == "0.0.0.0" || h == "::" }
	return ah == bh || every(ah) || every(bh)
}
