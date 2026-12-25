package threads

import (
	"fmt"
	"strings"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// Message is something said to a thread.
type Message struct {
	Thread, Text string
	// Trust is who said it: human | coordinator | peer.
	Trust, Name string
	// Steer stops the running turn first.
	Steer   bool
	ReplyTo string
	// Quote is the lines of a diff it is about.
	Quote *pb.Quote
}

// maxQuote is the longest quoted text an agent is given.
const maxQuote = 8 << 10

// checkQuote is the quote as it is kept, nil when there is none.
func checkQuote(q *pb.Quote) (*pb.Quote, error) {
	if q == nil {
		return nil, nil
	}
	path := strings.TrimSpace(q.Path)
	if path == "" || strings.ContainsAny(path, "\r\n") || q.StartLine <= 0 || q.EndLine < q.StartLine {
		return nil, bad("a quote names a file and its lines")
	}
	side := q.Side
	if side != "old" {
		side = "new"
	}
	text := strings.TrimRight(q.Text, "\n")
	if len(text) > maxQuote {
		text = strings.ToValidUTF8(text[:maxQuote], "")
	}
	return &pb.Quote{Path: path, StartLine: q.StartLine, EndLine: q.EndLine, Side: side, Text: text}, nil
}

// quoted is the quote as the agent reads it, before the message.
func quoted(q *pb.Quote) string {
	if q == nil {
		return ""
	}
	lines := fmt.Sprintf("line %d", q.StartLine)
	if q.EndLine > q.StartLine {
		lines = fmt.Sprintf("lines %d-%d", q.StartLine, q.EndLine)
	}
	when := ""
	if q.Side == "old" {
		when = " before your change"
	}
	out := fmt.Sprintf("(About %s, %s%s)\n", q.Path, lines, when)
	if q.Text != "" {
		out += "> " + strings.ReplaceAll(q.Text, "\n", "\n> ") + "\n\n"
	}
	return out
}

// asSaid is a message as its agent reads it.
func asSaid(m *pb.UserMessage) string {
	out := quoted(m.Quote) + m.Text
	if r := m.GetMarks().GetReply(); r != nil {
		out = "(Replying to your message: \"" + r.Excerpt + "\") " + out
	}
	return out
}

// input is one message for an agent: yours, the coordinator's, another thread's or the system's.
type input struct {
	text, trust string
	steer       bool
	id          string                     // what it is known by, if it has a name already
	also        func(*store.Queries) error // what is stored with it
}
