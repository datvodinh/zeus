package egress

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestStandInKeepsOnlyTheKindPrefixOfAValue(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, value, prefix string
		length              int
	}{
		{"long key with a prefix", "sk_test_" + strings.Repeat("A", 40), "sk_test_", 48},
		{"dash prefix", "xoxb-" + strings.Repeat("9", 30), "xoxb-", 35},
		{"long key without a prefix", strings.Repeat("Z", 40), "", 40},
		{"short key is padded to 24 and keeps no prefix", "sk_live_abc", "", 24},
		{"empty value", "", "", 24},
		{"prefix is cut at 12 bytes", "abcdefghijklmnop_" + strings.Repeat("Q", 20), "", 37},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := StandIn(c.value)
			if len(got) != c.length {
				t.Fatalf("length %d, want %d (%q)", len(got), c.length, got)
			}
			if !strings.HasPrefix(got, c.prefix) {
				t.Fatalf("%q does not keep prefix %q", got, c.prefix)
			}
			rest := got[len(c.prefix):]
			if strings.Trim(rest, standAlphabet) != "" {
				t.Fatalf("%q holds characters outside the stand-in alphabet", rest)
			}
			if c.value != "" && strings.Contains(got, c.value[len(c.prefix):]) {
				t.Fatalf("stand-in %q holds the value", got)
			}
		})
	}
}

func TestStandInIsNewEachTime(t *testing.T) {
	t.Parallel()
	v := "ghp_" + strings.Repeat("x", 36)
	if a, b := StandIn(v), StandIn(v); a == b {
		t.Fatalf("two stand-ins for one value are equal: %q", a)
	}
}

func TestHostMatchesExactNamesAndWildcardSubdomainsOnly(t *testing.T) {
	t.Parallel()
	cases := []struct {
		pattern, host string
		want          bool
	}{
		{"api.example.com", "api.example.com", true},
		{"api.example.com", "example.com", false},
		{"api.example.com", "evil-api.example.com", false},
		{"*.example.com", "api.example.com", true},
		{"*.example.com", "a.b.example.com", true},
		{"*.example.com", "example.com", false},
		{"*.example.com", ".example.com", false},
		{"*.example.com", "badexample.com", false},
		{"*.example.com", "example.com.evil.net", false},
		{"", "", true},
		{"", "example.com", false},
	}
	for _, c := range cases {
		if got := hostMatches(c.pattern, c.host); got != c.want {
			t.Errorf("hostMatches(%q, %q) = %v, want %v", c.pattern, c.host, got, c.want)
		}
	}
}

func TestBindsHostIgnoresTheCaseOfAConnectorsHosts(t *testing.T) {
	t.Parallel()
	c := Connector{Hosts: []string{"API.Example.com", "*.Stripe.com"}}
	for host, want := range map[string]bool{"api.example.com": true, "files.stripe.com": true, "stripe.com": false, "other.com": false} {
		if got := bindsHost(c, host); got != want {
			t.Errorf("bindsHost(%q) = %v, want %v", host, got, want)
		}
	}
	if bindsHost(Connector{}, "api.example.com") {
		t.Error("a connector with no hosts binds a host")
	}
}

func TestReplacerSwapsEveryOccurrenceOfEveryPair(t *testing.T) {
	t.Parallel()
	r := &replacer{}
	r.add("STAND-ONE", "value-1")
	r.add("STAND-TWO", "v2")
	got := r.str("a STAND-ONE b STAND-TWO c STAND-ONE")
	if want := "a value-1 b v2 c value-1"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := (&replacer{}).str("STAND-ONE"); got != "STAND-ONE" {
		t.Fatalf("an empty replacer changed its input: %q", got)
	}
}

func TestSwapReaderWithNoPairsIsTheSourceItself(t *testing.T) {
	t.Parallel()
	src := strings.NewReader("abc")
	if got := (&replacer{}).reader(src); got != io.Reader(src) {
		t.Fatal("an empty replacer wrapped the source")
	}
}

// The stream is cut at every possible place so a stand-in split across two reads is still swapped.
func TestSwapReaderSwapsAMatchHoweverTheStreamIsCut(t *testing.T) {
	t.Parallel()
	r := &replacer{}
	r.add("STANDIN-abcdef", "secret")
	r.add("OTHER", "a-much-longer-value-than-its-stand-in")
	inputs := []string{
		"",
		"x",
		"STANDIN-abcdef",
		"STANDIN-abcde",
		"head STANDIN-abcdef tail",
		"STANDIN-abcdefSTANDIN-abcdefOTHER",
		"STANDIN-STANDIN-abcdef OTHE OTHER",
		strings.Repeat("pad ", 100) + "STANDIN-abcdef" + strings.Repeat(" pad", 100) + "OTHER",
	}
	readers := map[string]func(io.Reader) io.Reader{
		"whole":     func(r io.Reader) io.Reader { return r },
		"one byte":  iotest.OneByteReader,
		"half":      iotest.HalfReader,
		"data+eof":  iotest.DataErrReader,
		"3 a chunk": func(r io.Reader) io.Reader { return &chunkReader{r: r, n: 3} },
		"7 a chunk": func(r io.Reader) io.Reader { return &chunkReader{r: r, n: 7} },
	}
	for name, wrap := range readers {
		for _, in := range inputs {
			got, err := io.ReadAll(r.reader(wrap(strings.NewReader(in))))
			if err != nil {
				t.Fatalf("%s %q: %v", name, in, err)
			}
			if want := r.str(in); string(got) != want {
				t.Errorf("%s: %q became %q, want %q", name, in, got, want)
			}
		}
	}
}

func TestSwapReaderReadsIntoASmallBufferWithoutLosingBytes(t *testing.T) {
	t.Parallel()
	r := &replacer{}
	r.add("STAND", "value")
	in := strings.Repeat("xx STAND yy ", 50)
	sr := r.reader(strings.NewReader(in))
	var out bytes.Buffer
	b := make([]byte, 2)
	for {
		n, err := sr.Read(b)
		out.Write(b[:n])
		if err != nil {
			if err != io.EOF {
				t.Fatal(err)
			}
			break
		}
	}
	if want := r.str(in); out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestSwapReaderPassesOnTheSourcesErrorAfterItsBytes(t *testing.T) {
	t.Parallel()
	r := &replacer{}
	r.add("STAND", "value")
	src := io.MultiReader(strings.NewReader("a STAND"), iotest.ErrReader(io.ErrUnexpectedEOF))
	got, err := io.ReadAll(r.reader(src))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("error %v, want %v", err, io.ErrUnexpectedEOF)
	}
	if string(got) != "a value" {
		t.Fatalf("got %q before the error, want %q", got, "a value")
	}
}

func TestSwapsForUseOnlyTheConnectorsThatNameTheHost(t *testing.T) {
	t.Parallel()
	p := &Proxy{conns: []Connector{
		{Hosts: []string{"api.example.com"}, Values: map[string]string{"STAND-A": "long-secret-a", "STAND-S": "short"}},
		{Hosts: []string{"*.other.com"}, Values: map[string]string{"STAND-B": "long-secret-b"}},
	}}
	out, back := p.swapsFor("api.example.com")
	if got := out.str("STAND-A STAND-S STAND-B"); got != "long-secret-a short STAND-B" {
		t.Fatalf("outbound: %q", got)
	}
	if got := back.str("long-secret-a short long-secret-b"); got != "STAND-A short long-secret-b" {
		t.Fatalf("a value shorter than %d must not be put back, and another host's never: %q", minEcho, got)
	}
	out, back = p.swapsFor("unbound.example.com")
	if len(out.pairs) != 0 || len(back.pairs) != 0 {
		t.Fatal("a host no connector names got swaps")
	}
}

func TestBoundNeedsBothARunCAAndAConnectorNamingTheHost(t *testing.T) {
	t.Parallel()
	conns := []Connector{{Hosts: []string{"*.example.com"}}}
	ca, err := newRunCA()
	if err != nil {
		t.Fatal(err)
	}
	if (&Proxy{conns: conns}).bound("api.example.com") {
		t.Error("bound without a run CA")
	}
	p := &Proxy{conns: conns, ca: ca}
	if !p.bound("api.example.com") {
		t.Error("a named host is not bound")
	}
	if p.bound("example.org") {
		t.Error("an unnamed host is bound")
	}
}

// chunkReader hands out at most n bytes a read.
type chunkReader struct {
	r io.Reader
	n int
}

func (c *chunkReader) Read(p []byte) (int, error) {
	if len(p) > c.n {
		p = p[:c.n]
	}
	return c.r.Read(p)
}
