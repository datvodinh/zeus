package githubapp

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRunRefusesBadNames(t *testing.T) {
	for _, c := range [][2]string{{"-acme", ""}, {"ac/me", ""}, {"", "<script>"}, {"", strings.Repeat("a", 35)}} {
		if err := Run(context.Background(), Config{DataDir: t.TempDir()}, c[0], c[1], &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
			t.Fatalf("%q %q accepted", c[0], c[1])
		}
	}
}

func TestConvertRefusals(t *testing.T) {
	for name, body := range map[string]string{
		"no key":       `{"id":1,"slug":"a","pem":"nope"}`,
		"no id":        `{"slug":"a","pem":""}`,
		"bad slug":     `{"id":1,"slug":"../x","pem":""}`,
		"not json key": `{"id":1,"slug":"a","pem":"-----BEGIN RSA PRIVATE KEY-----` + "\n",
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(body))
		}))
		_, err := convert(context.Background(), srv.URL, "c")
		srv.Close()
		if err == nil || strings.Contains(err.Error(), "PRIVATE KEY") {
			t.Fatalf("%s: %v", name, err)
		}
	}
}

func TestDefaultName(t *testing.T) {
	for in, want := range map[string]string{
		"https://zeus.acme.com":                     "broker zeus-acme-com",
		"http://localhost:8080":                     "broker localhost",
		"https://a.very-long-host-name.example.com": "broker a-very-long-host-name-examp",
	} {
		if got := defaultName("broker", in); got != want || !nameRE.MatchString(got) {
			t.Fatalf("%s: %q", in, got)
		}
	}
}
