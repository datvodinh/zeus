package web

import (
	"testing"
)

func TestProxyRefusesAnAddressThatIsNotAWebServer(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{"", "web:8080", "ftp://web", "http://", "http://web:8080/app", "http://web:8080?x=1", "://"} {
		if _, err := Proxy(raw); err == nil {
			t.Errorf("Proxy(%q) made a proxy", raw)
		}
	}
	for _, raw := range []string{"http://web:8080", "http://web:8080/", "https://web.internal"} {
		if _, err := Proxy(raw); err != nil {
			t.Errorf("Proxy(%q): %v", raw, err)
		}
	}
}
