package daemon

import (
	"context"
	"crypto/ed25519"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common"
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

func TestARelayTokenIsTakenOnceAndOnlyForThisComputerAndCall(t *testing.T) {
	t.Parallel()
	d, a := relayHost(t)
	call := hostInfoCall(t, "prj_1")
	good := token(t, a.key, "tok_1", call, nil)
	claims, err := d.checkToken(good, call)
	if err != nil || claims.User != "usr_1" || claims.Project != "prj_1" {
		t.Fatalf("a good token: %+v, %v", claims, err)
	}
	other := newAuthority(t)
	cases := []struct{ name, token, want string }{
		{"the same token again", good, "the relay token was used before"},
		{"a token for another computer", token(t, a.key, "tok_2", call, func(c *relaytoken.Claims) { c.Machine = "mac_other" }), "the relay token is for another computer"},
		{"a token for another call", token(t, a.key, "tok_3", []byte("other bytes"), nil), "the relay token is for another call"},
		{"a token that ran out", token(t, a.key, "tok_4", call, func(c *relaytoken.Claims) { c.ExpMs = time.Now().Add(-time.Second).UnixMilli() }), "the relay token ran out"},
		{"a token that lasts an hour", token(t, a.key, "tok_5", call, func(c *relaytoken.Claims) { c.ExpMs = time.Now().Add(time.Hour).UnixMilli() }), "the relay token lasts too long"},
		{"a token that names no user", token(t, a.key, "tok_6", call, func(c *relaytoken.Claims) { c.User = "" }), "the relay token names no one"},
		{"a token with no id", token(t, a.key, "", call, nil), "the relay token names no one"},
		{"a token another CA signed", token(t, other.key, "tok_7", call, nil), "the relay token's signature is wrong"},
		{"a token cut short", good[:len(good)/2], "not a relay token"},
		{"a token with its claims changed", "x" + good, "the relay token's signature is wrong"},
		{"no token", "", "not a relay token"},
		{"a megabyte of noise", strings.Repeat("A", 1<<20), "not a relay token"},
	}
	for _, c := range cases {
		if _, err := d.checkToken(c.token, call); err == nil || err.Error() != c.want {
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
	}
	if _, err := d.checkToken(token(t, a.key, "tok_2", call, nil), call); err != nil {
		t.Errorf("an id that was only seen on a refused token is taken as used: %v", err)
	}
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

func TestARelayedHostInfoCallSaysWhatThisComputerIs(t *testing.T) {
	t.Parallel()
	d, a := relayHost(t)
	call := hostInfoCall(t, "prj_1")
	before := time.Now().UnixMilli()
	res, err := d.relayCall(t.Context(), &pb.RelayRequest{Id: "q1", Token: token(t, a.key, "tok_1", call, nil), Call: call})
	if err != nil {
		t.Fatal(err)
	}
	info := res.GetHostInfo()
	if info.GetMachine() != "mac_test" || info.GetVersion() != common.Version || info.GetTurns() != 0 || info.GetAtMs() < before {
		t.Fatalf("host info = %v", info)
	}
	if info.GetRecords() == nil || info.GetRecords().GetManaged() {
		t.Fatalf("records = %v: a relayed call opens the records, here a database the daemon was given", info.GetRecords())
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

func TestARelayedCallIsAnsweredToTheBrokerUnderItsID(t *testing.T) {
	t.Parallel()
	d, a := relayHost(t)
	got := make(chan *pb.RelayReply, 4)
	conn := socket(t, func(_ context.Context, req *pb.Request) (*pb.Response, error) {
		got <- req.GetRelayReply()
		return nil, nil
	})
	call := hostInfoCall(t, "prj_1")
	d.relay(t.Context(), conn, &pb.RelayRequest{Id: "q1", Token: token(t, a.key, "tok_1", call, nil), Call: call})
	if rep := within(t, got, "relay reply"); rep.GetId() != "q1" || rep.GetResult().GetHostInfo().GetMachine() != "mac_test" || rep.GetErrorCode() != "" {
		t.Fatalf("reply = %v", rep)
	}
	d.relay(t.Context(), conn, &pb.RelayRequest{Id: "q2", Token: token(t, a.key, "tok_1", call, nil), Call: call})
	if rep := within(t, got, "relay reply"); rep.GetId() != "q2" || rep.GetErrorCode() != "forbidden" || rep.GetErrorMessage() != "the relay token was used before" || rep.GetResult() != nil {
		t.Fatalf("a replayed call was answered %v", rep)
	}
	bad := []byte{0xff, 0xff, 0xff}
	d.relay(t.Context(), conn, &pb.RelayRequest{Id: "q3", Token: token(t, a.key, "tok_3", bad, nil), Call: bad})
	if rep := within(t, got, "relay reply"); rep.GetErrorCode() != "bad_request" || rep.GetErrorMessage() != "the call does not parse" {
		t.Fatalf("a call that does not parse was answered %v", rep)
	}
}
