package rpc

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

type note struct {
	method string
	params string
}

func TestReadHandsNotificationsOverInTheOrderTheyCame(t *testing.T) {
	t.Parallel()
	c := New(io.Discard, true)
	var got []note
	c.OnNote = func(method string, params json.RawMessage) { got = append(got, note{method, string(params)}) }
	c.Read(strings.NewReader(`{"jsonrpc":"2.0","method":"session/update","params":{"n":1}}
{"jsonrpc":"2.0","method":"session/update","params":{"n":2}}
{"method":"turn/completed"}
`))
	want := []note{{"session/update", `{"n":1}`}, {"session/update", `{"n":2}`}, {"turn/completed", ""}}
	if len(got) != len(want) {
		t.Fatalf("notes = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("note %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestReadHandsARequestToItsHandlerWithItsID(t *testing.T) {
	t.Parallel()
	c := New(io.Discard, true)
	type req struct{ id, method, params string }
	got := make(chan req, 1)
	c.OnRequest = func(id json.RawMessage, method string, params json.RawMessage) {
		got <- req{string(id), method, string(params)}
	}
	c.Read(strings.NewReader(`{"id":"p-1","method":"session/request_permission","params":{"a":1}}` + "\n"))
	select {
	case r := <-got:
		if r != (req{`"p-1"`, "session/request_permission", `{"a":1}`}) {
			t.Errorf("request = %+v", r)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the request handler never ran")
	}
}

func TestReadRefusesARequestNobodyHandles(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	c := New(&out, true)
	c.Read(strings.NewReader(`{"id":5,"method":"fs/read_text_file","params":{}}` + "\n"))
	var m struct {
		ID    int `json:"id"`
		Error struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(out.String()), &m); err != nil {
		t.Fatalf("answer %q: %v", out.String(), err)
	}
	if m.ID != 5 || m.Error.Code != -32601 || m.Error.Message != "not supported" {
		t.Errorf("answer = %s", out.String())
	}
}

func TestReadSkipsLinesItCannotUseAndKeepsGoing(t *testing.T) {
	t.Parallel()
	c := New(io.Discard, false)
	var got []string
	c.OnNote = func(method string, _ json.RawMessage) { got = append(got, method) }
	c.Read(strings.NewReader(strings.Join([]string{
		`not json at all`,
		`{"method":"first"}`,
		`{"method":`,
		``,
		`[1,2,3]`,
		`"just a string"`,
		`{"method":42}`,
		`{"id":"not-a-number","result":{}}`,
		`{"id":999,"result":{}}`,
		`{"id":{"deep":true},"result":{}}`,
		`{}`,
		"\x00\xff\xfe",
		`{"method":"second"}`,
		`{"method":"cut off in the middle of the li`,
	}, "\n")))
	if strings.Join(got, ",") != "first,second" {
		t.Errorf("notes = %v, want first and second only", got)
	}
}

func TestReadWithNoHandlersDropsNotificationsWithoutPanic(t *testing.T) {
	t.Parallel()
	c := New(io.Discard, false)
	c.Read(strings.NewReader(`{"method":"anything","params":[1]}` + "\n"))
}

// endless yields one byte forever, never a newline: a line no buffer can hold.
type endless struct{ left int }

func (e *endless) Read(b []byte) (int, error) {
	if e.left <= 0 {
		return 0, io.EOF
	}
	n := min(len(b), e.left)
	for i := range n {
		b[i] = 'x'
	}
	e.left -= n
	return n, nil
}

func TestReadEndsOnALineLongerThanItsLimitAndFailsWhatWaits(t *testing.T) {
	if testing.Short() {
		t.Skip("reads 65 MiB")
	}
	t.Parallel()
	p := newPeer(t, false)
	errc := make(chan error, 1)
	go func() { errc <- p.c.Call(ctx10(t), "m", nil, nil) }()
	p.next()
	done := make(chan struct{})
	var notes int
	p.c.OnNote = func(string, json.RawMessage) { notes++ }
	go func() {
		p.c.Read(io.MultiReader(&endless{left: 65 << 20}, strings.NewReader("\n"+`{"method":"after"}`+"\n")))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(60 * time.Second):
		t.Fatal("Read did not end on an oversized line")
	}
	if err := <-errc; !errors.Is(err, ErrClosed) {
		t.Errorf("the waiting call got %v, want ErrClosed", err)
	}
	if notes != 0 {
		t.Errorf("Read went on after the oversized line: %d notes", notes)
	}
}

func TestReadTakesALineOfSeveralMegabytes(t *testing.T) {
	t.Parallel()
	c := New(io.Discard, false)
	var size int
	c.OnNote = func(_ string, params json.RawMessage) { size = len(params) }
	big := `"` + strings.Repeat("a", 4<<20) + `"`
	c.Read(strings.NewReader(`{"method":"big","params":` + big + "}\n"))
	if size != len(big) {
		t.Errorf("params of %d bytes arrived as %d", len(big), size)
	}
}

func TestAReplyIsDeliveredOnceEvenWhenItComesTwice(t *testing.T) {
	t.Parallel()
	p := newPeer(t, false)
	p.start()
	errc := make(chan error, 1)
	var out struct {
		V int `json:"v"`
	}
	go func() { errc <- p.c.Call(ctx10(t), "m", nil, &out) }()
	p.next()
	p.say(`{"id":1,"result":{"v":1}}`)
	p.say(`{"id":1,"result":{"v":2}}`)
	p.say(`{"id":1,"error":{"code":1,"message":"late"}}`)
	if err := <-errc; err != nil || out.V != 1 {
		t.Fatalf("Call = %v, v = %d; want the first reply", err, out.V)
	}
}
