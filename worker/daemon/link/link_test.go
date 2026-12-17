package link

import (
	"crypto/tls"
	"errors"
	"testing"
)

func TestHTTPClientFailsWhenTheMachineCertificateCannotBeLoaded(t *testing.T) {
	t.Parallel()
	want := errors.New("no certificate")
	c, base, err := New("https://broker.example", func() (*tls.Config, error) { return nil, want }).HTTPClient()
	if !errors.Is(err, want) || c != nil || base != "" {
		t.Fatalf("HTTPClient = %v, %q, %v", c, base, err)
	}
}
