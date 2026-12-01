package stack

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"time"

	pb "example.com/app/services/gen/protocolv1"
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
