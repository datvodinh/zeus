package assets

import (
	"strings"
	"testing"
)

func TestRefRoundTrips(t *testing.T) {
	r := Ref{Object: "uploads/2026-12-15/photo.png", SHA256: strings.Repeat("ab", 32), Size: 1234, Type: "image/png"}
	got, err := ParseRef(r.Render())
	if err != nil || got != r {
		t.Fatalf("got %+v, %v", got, err)
	}
	if !strings.Contains(string(r.Render()), "object: uploads/2026-12-15/photo.png") {
		t.Fatalf("the file:\n%s", r.Render())
	}
	if _, err := ParseRef([]byte("object: ../x\nsha256: " + strings.Repeat("a", 64) + "\nsize: 1\n")); err == nil {
		t.Fatal("a path out of the folder was taken")
	}
	if _, err := ParseRef([]byte("object: a.png\nsize: 1\n")); err == nil {
		t.Fatal("a reference with no hash was taken")
	}
}
