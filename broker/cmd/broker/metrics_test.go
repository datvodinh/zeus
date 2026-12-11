package main

import (
	"testing"

	"example.com/app/broker/internal/server"
)

func TestMetricsNeedAListenerOfTheirOwn(t *testing.T) {
	t.Parallel()
	base := server.Config{HTTPAddr: "127.0.0.1:8080", DaemonAddr: "127.0.0.1:8443"}
	for addr, ok := range map[string]bool{
		"":               true,
		"127.0.0.1:9090": true,
		":9090":          true,
		"127.0.0.1:8080": false,
		"0.0.0.0:8443":   false,
		":8080":          false,
		"9090":           false,
		"localhost":      false,
	} {
		cfg := base
		cfg.MetricsAddr = addr
		if err := metricsApart(&cfg); (err == nil) != ok {
			t.Errorf("-metrics %q: %v, want allowed %v", addr, err, ok)
		}
	}
	tls := base
	tls.TLS = server.TLS{On: true, HTTPSAddr: ":443", ACMEAddr: ":80"}
	tls.MetricsAddr = "127.0.0.1:443"
	if metricsApart(&tls) == nil {
		t.Error("-metrics on the HTTPS port was allowed")
	}
}
