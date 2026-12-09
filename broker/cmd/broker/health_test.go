package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serving(t *testing.T, status int) (port string, paths *[]string) {
	t.Helper()
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+" "+r.URL.Path)
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	return port, &got
}

func TestHealthAsksTheBrokerOnThisComputerWhateverAddressItListensOn(t *testing.T) {
	t.Parallel()
	for name, host := range map[string]string{"loopback": "127.0.0.1", "every address": "0.0.0.0", "no host": ""} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			port, paths := serving(t, http.StatusOK)
			if err := health(net.JoinHostPort(host, port)); err != nil {
				t.Fatalf("health: %v", err)
			}
			if len(*paths) != 1 || (*paths)[0] != "GET /v1/health" {
				t.Fatalf("asked %v, want GET /v1/health once", *paths)
			}
		})
	}
}

func TestHealthFailsWhenTheBrokerAnswersAnythingBut200(t *testing.T) {
	t.Parallel()
	port, _ := serving(t, http.StatusServiceUnavailable)
	err := health("127.0.0.1:" + port)
	if err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("error = %v, want the 503 status", err)
	}
}

func TestHealthFailsForAnAddressWithNoPortAndWhenNothingListens(t *testing.T) {
	t.Parallel()
	if err := health("localhost"); err == nil {
		t.Fatal("an address with no port was accepted")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	if err := health(addr); err == nil {
		t.Fatal("health succeeded with nothing listening")
	}
}
