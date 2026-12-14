package media

import (
	"bytes"
	"context"
	"crypto/x509"
	"testing"
	"time"

	"example.com/app/shared/media"
)

// watched opens a session and links a computer that streams into it until the test ends.
func watched(t *testing.T, r *rig) chan media.Record {
	const session = "s1"
	t.Helper()
	if err := r.m.Open(session, "m_"+session, r.a.pin, CodecH264); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	c, err := dialComputer(ctx, r.computers, r.a.pin, r.a.issue(t, "m_"+session, x509.ExtKeyUsageClientAuth), session)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.close)
	waitFor(t, "the computer to link", func() bool { st, _ := r.m.State(session); return st.Computer })
	down := make(chan media.Record, 1024)
	go c.stream(ctx, down)
	return down
}

const nalIDR = 5

func TestViewerFirstGetsAKeyframeAndSound(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	watched(t, r)
	v := joinViewer(t, r, "v1", viewerOpts{})
	if got := nalType(v.firstVideo(t)); got != nalIDR {
		t.Fatalf("the first video is NAL type %d, want a keyframe (%d)", got, nalIDR)
	}
	waitFor(t, "sound", func() bool { return len(v.audio) > 0 })
	if p := <-v.audio; !bytes.Equal(p, opusPkt) {
		t.Fatalf("sound arrived as %x, want the Opus packet %x", p, opusPkt)
	}
}

func TestSecondViewerSharesTheStream(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	down := watched(t, r)
	v1 := joinViewer(t, r, "v1", viewerOpts{})
	v1.firstVideo(t)
	v2 := joinViewer(t, r, "v2", viewerOpts{})
	if got := nalType(v2.firstVideo(t)); got != nalIDR {
		t.Fatalf("the second viewer's first video is NAL type %d, want a keyframe", got)
	}
	if st, _ := r.m.State("s1"); st.Viewers != 2 || !st.Computer {
		t.Fatalf("state %+v, want one computer and two viewers", st)
	}
	asks := 0
	for len(down) > 0 {
		if r := <-down; r.Kind == media.KindControl && r.Control.Op == media.OpKeyframe {
			asks++
		}
	}
	if asks < 1 || asks > 3 {
		t.Fatalf("%d keyframe asks for two viewers", asks)
	}
}

func TestMovesAreUnreliableKeysAreNot(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	watched(t, r)
	v := joinViewer(t, r, "v1", viewerOpts{})
	moves, keys := v.channel(t, labelMoves), v.channel(t, labelKeys)
	if moves.Ordered() || moves.MaxRetransmits() == nil || *moves.MaxRetransmits() != 0 {
		t.Fatalf("moves are ordered %v with retransmits %v, want unordered with none", moves.Ordered(), moves.MaxRetransmits())
	}
	if !keys.Ordered() || keys.MaxRetransmits() != nil || keys.MaxPacketLifeTime() != nil {
		t.Fatal("keys are not ordered and reliable")
	}
}

func TestOnlyTheDriverSendsInput(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	down := watched(t, r)
	a := joinViewer(t, r, "a", viewerOpts{})
	b := joinViewer(t, r, "b", viewerOpts{})
	if err := r.m.Drive("s1", "a"); err != nil {
		t.Fatal(err)
	}
	b.send(t, labelKeys, media.Input{Op: media.InputKeyDown, Key: 0x04})
	b.send(t, labelMoves, media.Input{Op: media.InputMove, X: 9, Y: 9})
	a.send(t, labelKeys, media.Input{Op: media.InputKeyDown, Key: 0x05})
	a.send(t, labelMoves, media.Input{Op: media.InputKeyUp, Key: 0x05})
	a.send(t, labelKeys, media.Input{Op: media.InputKeyUp, Key: 0x05})
	var got []media.Input
	deadline := time.After(5 * time.Second)
	for len(got) < 2 {
		select {
		case rec := <-down:
			if rec.Kind == media.KindInput {
				got = append(got, rec.Input)
			}
		case <-deadline:
			t.Fatalf("the computer got %+v", got)
		}
	}
	if got[0].Key != 0x05 || got[0].Op != media.InputKeyDown || got[1].Op != media.InputKeyUp {
		t.Fatalf("the computer got %+v, want the driver's key down and up only", got)
	}
	select {
	case rec := <-down:
		if rec.Kind == media.KindInput {
			t.Fatalf("the computer also got %+v", rec.Input)
		}
	case <-time.After(300 * time.Millisecond):
	}
}

func TestViewerConnectsOverTURN(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	watched(t, r)
	v := joinViewer(t, r, "v1", viewerOpts{relayOnly: true})
	if got := nalType(v.firstVideo(t)); got != nalIDR {
		t.Fatalf("the first video over TURN is NAL type %d", got)
	}
	pair, err := v.pc.SCTP().Transport().ICETransport().GetSelectedCandidatePair()
	if err != nil || pair == nil || pair.Local.Typ.String() != "relay" {
		t.Fatalf("the viewer's candidate pair is %v (%v), want a relayed one", pair, err)
	}
}
