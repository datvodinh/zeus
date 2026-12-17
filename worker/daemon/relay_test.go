package daemon

import (
	"crypto/ed25519"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/relaytoken"
	pb "example.com/app/shared/gen/protocolv1"
)

// noRecords is a records database that refuses at once, so a test never starts a Postgres of its own.
const noRecords = "postgres://127.0.0.1:1/none?connect_timeout=1"

// relayHost is a paired daemon and the CA whose tokens it takes.
func relayHost(t *testing.T) (*Daemon, *authority) {
	t.Helper()
	a := newAuthority(t)
	d, err := New(pairedState(t, a), Config{RecordsURL: noRecords}, quiet)
	if err != nil {
		t.Fatal(err)
	}
	return d, a
}

func hostInfoCall(t *testing.T, project string) []byte {
	t.Helper()
	b, err := proto.Marshal(&pb.RelayCall{Project: project, Call: &pb.RelayCall_HostInfo{HostInfo: &pb.HostInfoGet{}}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// token signs claims for call with key; change edits what a good token would say.
func token(t *testing.T, key ed25519.PrivateKey, id string, call []byte, change func(*relaytoken.Claims)) string {
	t.Helper()
	c := relaytoken.Claims{ID: id, User: "usr_1", Machine: "mac_test", Project: "prj_1", Sum: relaytoken.Sum(call), ExpMs: time.Now().Add(time.Minute).UnixMilli()}
	if change != nil {
		change(&c)
	}
	tok, err := relaytoken.Sign(key, c)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func TestOnceForgetsATokenWhenItRunsOut(t *testing.T) {
	t.Parallel()
	var r relayed
	now := time.UnixMilli(1_800_000_000_000)
	c := relaytoken.Claims{ID: "tok_1", ExpMs: now.Add(time.Minute).UnixMilli()}
	if !r.once(c, now) || r.once(c, now) || r.once(c, now.Add(59*time.Second)) {
		t.Fatal("a token is answered once while it lasts")
	}
	if !r.once(relaytoken.Claims{ID: "tok_2", ExpMs: now.Add(3 * time.Minute).UnixMilli()}, now.Add(2*time.Minute)) {
		t.Fatal("another token was refused")
	}
	if len(r.seen) != 1 {
		t.Fatalf("%d tokens remembered, want the one that still lasts", len(r.seen))
	}
}

func TestARelayedCallIsRefused(t *testing.T) {
	t.Parallel()
	d, a := relayHost(t)
	marshal := func(c *pb.RelayCall) []byte {
		b, err := proto.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	cases := []struct {
		name string
		call []byte
		want string
	}{
		{"bytes that are no call", []byte{0xff, 0xff, 0xff}, "bad_request: the call does not parse"},
		{"a call for another project", hostInfoCall(t, "prj_2"), "the relay token is for another project"},
		{"a call of no kind", marshal(&pb.RelayCall{Project: "prj_1"}), "bad_request: this computer does not know that call"},
		{"a request that is no request", marshal(&pb.RelayCall{Project: "prj_1", Call: &pb.RelayCall_Request{Request: []byte{0xff, 0xff}}}), "bad_request: the request does not parse"},
	}
	for i, c := range cases {
		tok := token(t, a.key, "tok_"+string(rune('a'+i)), c.call, nil)
		if res, err := d.relayCall(t.Context(), &pb.RelayRequest{Token: tok, Call: c.call}); err == nil || err.Error() != c.want || res != nil {
			t.Errorf("%s: %v, %v, want %q", c.name, res, err, c.want)
		}
	}
	if res, err := d.relayCall(t.Context(), &pb.RelayRequest{Token: "junk", Call: hostInfoCall(t, "prj_1")}); err == nil || res != nil {
		t.Errorf("a call with no good token was answered: %v", res)
	}
}
