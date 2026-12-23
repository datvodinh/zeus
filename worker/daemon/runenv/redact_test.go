package runenv

import "testing"

// A lease is renewed again and again for as long as a program works, mostly with what it had.
func TestAValueThatIsGivenAgainIsThereOnce(t *testing.T) {
	t.Parallel()
	r := NewRedactor(nil)
	for range 100 {
		r = r.And(map[string]string{"TOKEN": "tok-0123456789"})
	}
	if len(r.all) != 1 {
		t.Fatalf("it looks for %d values", len(r.all))
	}
}
