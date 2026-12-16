package stack

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

// Control asks the broker's control side a question as a computer that holds projects would (a "control.call" frame
// on the daemon socket; body is the question as JSON) and returns the reply frame: its body, or its error.
func (d *RawDaemon) Control(body []byte) *pb.HostFrame {
	d.t.t.Helper()
	raw := make([]byte, 8)
	_, _ = rand.Read(raw)
	id := hex.EncodeToString(raw)
	if _, err := d.Try(&pb.Request_HostFrame{HostFrame: &pb.HostFrame{Kind: "control.call", Id: id, Body: body}}); err != nil {
		d.t.t.Fatalf("control call: %v", err)
	}
	for {
		select {
		case f := <-d.Frames:
			if f.Id == id {
				return f
			}
		case <-time.After(15 * time.Second):
			d.t.t.Fatal("control call: no reply")
		}
	}
}

// Sign signs with the machine key of the computer this socket speaks as.
func (d *RawDaemon) Sign(msg []byte) []byte { return ed25519.Sign(d.key, msg) }

// question is what a computer that holds projects asks the control side, with the grant it signs for a secret.
type question struct {
	Method string            `json:"method"`
	Args   []json.RawMessage `json:"args"`
	Grant  *grantOf          `json:"grant,omitempty"`
}

type grantOf struct {
	Machine   string `json:"machine"`
	ExpiresMs int64  `json:"expires_ms"`
	Sig       []byte `json:"sig"`
}

// Question is a question for Control, with a grant this computer signs for machine when signed.
func (d *RawDaemon) Question(method, machine string, signed bool, args ...any) []byte {
	q := question{Method: method}
	for _, a := range args {
		raw, _ := json.Marshal(a)
		q.Args = append(q.Args, raw)
	}
	if signed {
		exp := time.Now().Add(time.Minute).UnixMilli()
		h := sha256.New()
		for _, a := range q.Args {
			h.Write([]byte(strconv.Itoa(len(a)) + ":"))
			h.Write(a)
		}
		msg := "secret-grant-v1\n" + method + "\n" + machine + "\n" + strconv.FormatInt(exp, 10) + "\n" + string(h.Sum(nil))
		q.Grant = &grantOf{Machine: machine, ExpiresMs: exp, Sig: d.Sign([]byte(msg))}
	}
	body, _ := json.Marshal(q)
	return body
}
