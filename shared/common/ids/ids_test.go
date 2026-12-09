package ids

import (
	"regexp"
	"strings"
	"testing"
)

func TestNewIsThePrefixAndSixteenCrockfordCharacters(t *testing.T) {
	t.Parallel()
	shape := regexp.MustCompile(`^th_[0-9a-hjkmnp-tv-z]{16}$`)
	for range 100 {
		if id := New("th"); !shape.MatchString(id) {
			t.Fatalf("New(th) = %q", id)
		}
	}
}

func TestNewDoesNotRepeat(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for range 5000 {
		id := New("r")
		if seen[id] {
			t.Fatalf("id %q came twice", id)
		}
		seen[id] = true
	}
}

func TestNewStartsWithTheTimeSoLaterIdsSortLater(t *testing.T) {
	t.Parallel()
	a := New("m")
	// The first 9 characters after the prefix hold only time bits (45 of 48), so they never go backwards.
	for range 1000 {
		b := New("m")
		if strings.Compare(b[:11], a[:11]) < 0 {
			t.Fatalf("%q sorts before the earlier %q", b, a)
		}
		a = b
	}
}

func TestTokenLengthGrowsWithItsBytesAndDoesNotRepeat(t *testing.T) {
	t.Parallel()
	shape := regexp.MustCompile(`^[0-9a-hjkmnp-tv-z]*$`)
	for n, want := range map[int]int{0: 0, 1: 2, 5: 8, 10: 16, 32: 52} {
		tok := Token(n)
		if len(tok) != want || !shape.MatchString(tok) {
			t.Errorf("Token(%d) = %q, want %d characters", n, tok, want)
		}
	}
	if a, b := Token(16), Token(16); a == b {
		t.Fatal("two tokens are the same")
	}
}
