package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"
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

// The container's check ends a broker only when it took connections and answered none for the whole time: one that
// starts refuses them, and any answer, also a bad one, is a sign of life.
func TestTheContainersCheckEndsOnlyASilentBroker(t *testing.T) {
	t.Parallel()
	refused := errors.New("connection refused")
	silent := context.DeadlineExceeded
	for name, c := range map[string]struct {
		answers []error
		ended   bool
	}{
		"it answers":                      {[]error{nil}, false},
		"it starts":                       {[]error{refused}, false},
		"it answers that it is stuck":     {[]error{errors.New("503")}, false},
		"it is slow once":                 {[]error{silent, nil}, false},
		"it goes away while it is silent": {[]error{silent, silent, refused}, false},
		"it is silent":                    {[]error{silent}, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				from, n, ended := time.Now(), 0, 0
				err := endSilent(func() error {
					n++
					time.Sleep(3 * time.Second)
					return c.answers[min(n, len(c.answers))-1]
				}, time.Minute, func() error { ended++; return nil })
				if want := 0; c.ended {
					want = 1
					if took := time.Since(from); ended != want || err == nil || took < time.Minute || took > 65*time.Second {
						t.Errorf("ended %d times after %v (%v), want once after a minute", ended, took, err)
					}
				} else if ended != want {
					t.Errorf("it was ended (%v)", err)
				}
			})
		})
	}
}

// Run by hand on a server, the check must not end the server's first process.
func TestTheChecksEndIsForTheBrokersOwnContainer(t *testing.T) {
	t.Parallel()
	if err := endContainer(); err == nil {
		t.Fatal("it ended the first process of this computer")
	}
}
