package tunnel

// HTTP through the tunnel: a request the broker took for records a computer holds (a file, a cover, a checkpoint).
// The broker opens it, sends the body in pieces, asks for the head of the answer and reads its body in pieces. Each
// step is a call, so the pieces arrive in order and no faster than the other end takes them.
const (
	// KindHTTPOpen starts a request: body is an HTTPOpen as JSON, the answer names it.
	KindHTTPOpen = "http.open"
	// KindHTTPWrite is the next piece of the request's body (stream names the request). The answer is "done" when
	// the handler has answered already and wants no more.
	KindHTTPWrite = "http.write"
	// KindHTTPHead ends the request's body and waits for the answer's status and headers (an HTTPHead as JSON).
	KindHTTPHead = "http.head"
	// KindHTTPRead asks for the next piece of the answer's body; an empty one is its end.
	KindHTTPRead = "http.read"
	// KindHTTPDrop gives the request up. Nothing answers it.
	KindHTTPDrop = "http.drop"
)

// HTTPPiece is the most one piece of a body holds.
const HTTPPiece = 512 << 10

// HTTPOpen is a request as the broker took it. Machine is the computer whose certificate the broker checked, empty
// for a request from an app the broker signed in.
type HTTPOpen struct {
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	Query   string            `json:"query,omitempty"`
	Header  map[string]string `json:"header,omitempty"`
	Length  int64             `json:"length"`
	Machine string            `json:"machine,omitempty"`
}

// HTTPHead is the start of the answer.
type HTTPHead struct {
	Status int               `json:"status"`
	Header map[string]string `json:"header,omitempty"`
}
