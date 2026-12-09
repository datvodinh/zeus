package vault

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestTransitSealsAndOpensThroughOpenBao(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tr := newFakeBao(t).transit()
	for _, plain := range [][]byte{[]byte("value"), {}, {0, 255, 10, 13}, bytes.Repeat([]byte("x"), 100_000)} {
		sealed, err := tr.seal(ctx, "secret/a/dev", plain)
		if err != nil {
			t.Fatal(err)
		}
		if !isTransit(sealed) {
			t.Fatalf("a sealed value does not start with %q: %.20q", transitPrefix, sealed)
		}
		got, err := tr.open(ctx, "secret/a/dev", sealed)
		if err != nil || !bytes.Equal(got, plain) {
			t.Fatalf("a %d byte value opened as %d bytes, err %v", len(plain), len(got), err)
		}
	}
}

func TestTransitBindsAValueToItsRowName(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tr := newFakeBao(t).transit()
	sealed, err := tr.seal(ctx, "secret/a/dev", []byte("value"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := tr.open(ctx, "secret/b/dev", sealed); err == nil {
		t.Fatalf("a value sealed for one row opened for another as %q", got)
	}
}

func TestIsTransitTellsOpenBaoValuesFromFileKeyOnes(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]bool{
		"vault:v1:abc": true, "vault:v12:abc": true, "vault:v": true,
		"": false, "vault:": false, "VAULT:v1:abc": false, "\tvault:v1:abc": false, "\x00\x01vault:v1:": false,
	} {
		if got := isTransit([]byte(in)); got != want {
			t.Errorf("isTransit(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestTransitReadsTheTokenOnEveryCall(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bao := newFakeBao(t)
	tr := bao.transit()
	if err := tr.check(ctx); err != nil {
		t.Fatal(err)
	}
	bao.set(func(f *fakeBao) { f.token = "s.renewed" })
	if err := tr.check(ctx); err == nil {
		t.Fatal("a token OpenBao no longer takes was accepted")
	}
	if err := os.WriteFile(tr.TokenFile, []byte(" s.renewed\n\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := tr.check(ctx); err != nil {
		t.Fatalf("the renewed token in the file was not picked up: %v", err)
	}
}

func TestTransitRefusals(t *testing.T) {
	t.Parallel()
	on := func(op string, write func(w http.ResponseWriter)) func(f *fakeBao) {
		return func(f *fakeBao) {
			f.override = func(w http.ResponseWriter, r *http.Request) bool {
				if !strings.Contains(r.URL.Path, "/"+op+"/") {
					return false
				}
				write(w)
				return true
			}
		}
	}
	body := func(s string) func(w http.ResponseWriter) {
		return func(w http.ResponseWriter) { _, _ = w.Write([]byte(s)) }
	}
	cases := []struct {
		name  string
		setup func(f *fakeBao)
		// file changes where the client looks for its token.
		file func(tr *Transit)
		want string
	}{
		{"the token file is missing", nil, func(tr *Transit) { tr.TokenFile += ".gone" }, "openbao token"},
		{"the token is refused", func(f *fakeBao) { f.token = "another" }, nil, "openbao encrypt: 403 Forbidden: permission denied"},
		{"OpenBao is not there", func(f *fakeBao) { f.srv.Close() }, nil, "openbao encrypt"},
		{"the mount is wrong", nil, func(tr *Transit) { tr.Mount = "elsewhere" }, "openbao encrypt: 404 Not Found: unsupported path"},
		{"encrypt answers without a ciphertext", on("encrypt", body(`{"data":{}}`)), nil, "no ciphertext in the answer"},
		{"encrypt answers with a ciphertext that is not Transit's", on("encrypt", body(`{"data":{"ciphertext":"abc"}}`)), nil, "no ciphertext in the answer"},
		{"encrypt answers with a ciphertext that is not a string", on("encrypt", body(`{"data":{"ciphertext":7}}`)), nil, "no ciphertext in the answer"},
		{"encrypt answers with something that is not JSON", on("encrypt", body(`<html>`)), nil, "no ciphertext in the answer"},
		{"encrypt answers with JSON cut short", on("encrypt", body(`{"data":{"ciphertext":"vault:v1:ab`)), nil, "no ciphertext in the answer"},
		{"encrypt fails with no reason", on("encrypt", func(w http.ResponseWriter) { w.WriteHeader(http.StatusBadGateway) }), nil, "openbao encrypt: 502 Bad Gateway"},
		{"decrypt is refused", on("decrypt", func(w http.ResponseWriter) { refuse(w, http.StatusForbidden, "policy") }), nil, "openbao decrypt: 403 Forbidden: policy"},
		{"decrypt answers with a plaintext that is not base64", on("decrypt", body(`{"data":{"plaintext":"!!!"}}`)), nil, "illegal base64"},
		{"decrypt answers with another value", on("decrypt", body(`{"data":{"plaintext":"bm8="}}`)), nil, "opened another value than it sealed"},
		{"decrypt answers with no plaintext", on("decrypt", body(`{"data":{}}`)), nil, "opened another value than it sealed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			bao := newFakeBao(t)
			tr := bao.transit()
			if c.setup != nil {
				bao.set(c.setup)
			}
			if c.file != nil {
				c.file(tr)
			}
			err := tr.check(context.Background())
			if err == nil {
				t.Fatal("the check passed")
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %q does not say %q", err, c.want)
			}
		})
	}
}

func TestTransitErrorNeverCarriesTheValue(t *testing.T) {
	t.Parallel()
	bao := newFakeBao(t)
	tr := bao.transit()
	bao.set(func(f *fakeBao) { f.srv.Close() })
	_, err := tr.seal(context.Background(), "secret/a/dev", []byte("hunter2-hunter2"))
	if err == nil {
		t.Fatal("sealed with OpenBao down")
	}
	for _, leak := range []string{"hunter2", b64([]byte("hunter2-hunter2"))} {
		if strings.Contains(err.Error(), leak) {
			t.Fatalf("the error carries the value: %v", err)
		}
	}
}

func TestTransitStopsReadingAnOversizedAnswer(t *testing.T) {
	t.Parallel()
	bao := newFakeBao(t)
	bao.set(func(f *fakeBao) {
		f.override = func(w http.ResponseWriter, _ *http.Request) bool {
			_, _ = w.Write([]byte(`{"data":{"ciphertext":"vault:v1:`))
			_, _ = w.Write(bytes.Repeat([]byte("A"), 5<<20))
			_, _ = w.Write([]byte(`"}}`))
			return true
		}
	})
	if _, err := bao.transit().seal(context.Background(), "n", []byte("v")); err == nil {
		t.Fatal("an answer over the size limit was taken as a ciphertext")
	}
}
