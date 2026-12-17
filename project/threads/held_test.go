package threads

import (
	"strings"
	"testing"
	"unicode/utf8"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestCheckQuoteRefusesAQuoteWithoutAFileAndLines(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		q    *pb.Quote
	}{
		{"no path", &pb.Quote{StartLine: 1, EndLine: 1}},
		{"blank path", &pb.Quote{Path: "  \t", StartLine: 1, EndLine: 1}},
		{"path over two lines", &pb.Quote{Path: "a.go\nb.go", StartLine: 1, EndLine: 1}},
		{"path with a carriage return", &pb.Quote{Path: "a.go\rb", StartLine: 1, EndLine: 1}},
		{"line zero", &pb.Quote{Path: "a.go", StartLine: 0, EndLine: 3}},
		{"negative line", &pb.Quote{Path: "a.go", StartLine: -2, EndLine: 3}},
		{"end before start", &pb.Quote{Path: "a.go", StartLine: 5, EndLine: 4}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			q, err := checkQuote(c.q)
			if err == nil {
				t.Fatalf("checkQuote(%v) = %v, want a refusal", c.q, q)
			}
			if code := codeOf(t, err); code != "bad_request" {
				t.Fatalf("code = %q, want bad_request", code)
			}
		})
	}
}

func TestCheckQuoteKeepsTheQuoteCleaned(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   *pb.Quote
		want *pb.Quote
	}{
		{
			"path is trimmed and side defaults to new",
			&pb.Quote{Path: "  a.go ", StartLine: 2, EndLine: 2, Text: "x := 1\n\n"},
			&pb.Quote{Path: "a.go", StartLine: 2, EndLine: 2, Side: "new", Text: "x := 1"},
		},
		{
			"old side is kept",
			&pb.Quote{Path: "a.go", StartLine: 2, EndLine: 9, Side: "old"},
			&pb.Quote{Path: "a.go", StartLine: 2, EndLine: 9, Side: "old"},
		},
		{
			"an unknown side reads as new",
			&pb.Quote{Path: "a.go", StartLine: 1, EndLine: 1, Side: "left"},
			&pb.Quote{Path: "a.go", StartLine: 1, EndLine: 1, Side: "new"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, err := checkQuote(c.in)
			if err != nil {
				t.Fatal(err)
			}
			if !proto.Equal(got, c.want) {
				t.Fatalf("checkQuote = %v, want %v", got, c.want)
			}
		})
	}
}

func TestCheckQuoteCutsOversizedTextToValidUTF8(t *testing.T) {
	t.Parallel()
	// A three-byte rune straddles the cut, so a plain byte cut would leave half of it.
	text := strings.Repeat("a", maxQuote-1) + "€" + strings.Repeat("b", 100)
	got, err := checkQuote(&pb.Quote{Path: "a.go", StartLine: 1, EndLine: 1, Text: text})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Text) > maxQuote {
		t.Fatalf("kept %d bytes, the limit is %d", len(got.Text), maxQuote)
	}
	if !utf8.ValidString(got.Text) {
		t.Fatal("the cut text is not valid UTF-8")
	}
	if got.Text != strings.Repeat("a", maxQuote-1) {
		t.Fatalf("kept %d bytes ending %q", len(got.Text), got.Text[len(got.Text)-4:])
	}
}

func TestQuotedIsTheQuoteAsTheAgentReadsIt(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		q    *pb.Quote
		want string
	}{
		{"no quote", nil, ""},
		{"one line", &pb.Quote{Path: "a.go", StartLine: 4, EndLine: 4, Side: "new"}, "(About a.go, line 4)\n"},
		{"several lines", &pb.Quote{Path: "a.go", StartLine: 4, EndLine: 6, Side: "new"}, "(About a.go, lines 4-6)\n"},
		{"the old side", &pb.Quote{Path: "a.go", StartLine: 4, EndLine: 4, Side: "old"}, "(About a.go, line 4 before your change)\n"},
		{"with text", &pb.Quote{Path: "a.go", StartLine: 1, EndLine: 2, Side: "new", Text: "x\ny"}, "(About a.go, lines 1-2)\n> x\n> y\n\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := quoted(c.q); got != c.want {
				t.Fatalf("quoted = %q, want %q", got, c.want)
			}
		})
	}
}

func TestHeldPromptListsHeldMessagesInOrder(t *testing.T) {
	t.Parallel()
	if got := heldPrompt(nil); got != "" {
		t.Fatalf("heldPrompt(nil) = %q", got)
	}
	got := heldPrompt([]input{{text: "first"}, {text: "second"}})
	if want := "\n\nNew message: first\n\nNew message: second"; got != want {
		t.Fatalf("heldPrompt = %q, want %q", got, want)
	}
}
