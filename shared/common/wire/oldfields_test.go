package wire

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/coder/websocket"
	"google.golang.org/protobuf/proto"

	pb "example.com/app/shared/gen/protocolv1"
)

// An app built before v1.67 still sends idem, Subscribe.detail, the failover switches and askEachTime. The broker
// takes each request and drops the fields, so an old app keeps working against a new broker.
func TestOldFieldsAreDropped(t *testing.T) {
	t.Parallel()
	old := map[string]string{
		"chat": `{"req":{"id":"q1","method":"chat.send","idem":"m-1","chatSend":{"project":"p1","text":"hi"}}}`,
		"sub":  `{"req":{"id":"q2","method":"subscribe","subscribe":{"streams":[{"stream":"chat:p1"}],"detail":"full"}}}`,
		"set": `{"req":{"id":"q3","method":"settings.set","settingsSet":{"timeZone":"UTC",` +
			`"switchOnLimit":true,"switchBackAfterReset":true}}}`,
		"cred": `{"req":{"id":"q4","method":"credential.set","credentialSet":{"kind":"secret","name":"db","askEachTime":true}}}`,
	}
	want := map[string]*pb.Request{
		"q1": {Id: "q1", Method: "chat.send", Params: &pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: "p1", Text: "hi"}}},
		"q2": {Id: "q2", Method: "subscribe", Params: &pb.Request_Subscribe{Subscribe: &pb.Subscribe{
			Streams: []*pb.StreamCursor{{Stream: "chat:p1"}},
		}}},
		"q3": {Id: "q3", Method: "settings.set", Params: &pb.Request_SettingsSet{SettingsSet: &pb.Settings{TimeZone: "UTC"}}},
		"q4": {Id: "q4", Method: "credential.set", Params: &pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{
			Kind: "secret", Name: "db",
		}}},
	}
	got := make(chan *pb.Request, len(old))
	client, server := sockets(t)
	b := New(server)
	b.OnRequest = func(_ context.Context, req *pb.Request) (*pb.Response, error) {
		got <- req
		return nil, nil
	}
	go func() { _ = b.Serve(context.Background()) }()
	t.Cleanup(func() { b.Close("test over") })
	// Closed first, so b's closing handshake does not wait for an end that no longer reads.
	t.Cleanup(func() { _ = client.CloseNow() })
	for _, f := range old {
		if err := client.Write(ctx5(t), websocket.MessageText, []byte(f)); err != nil {
			t.Fatal(err)
		}
	}
	answered := map[string]bool{}
	for range old {
		_, raw, err := client.Read(ctx5(t))
		if err != nil {
			t.Fatal(err)
		}
		var res struct {
			Res struct {
				ID string `json:"id"`
				Ok bool   `json:"ok"`
			} `json:"res"`
		}
		if err := json.Unmarshal(raw, &res); err != nil || !res.Res.Ok {
			t.Fatalf("answer %s, err %v", raw, err)
		}
		answered[res.Res.ID] = true
	}
	for range old {
		req := <-got
		if !proto.Equal(req, want[req.Id]) || len(req.ProtoReflect().GetUnknown()) != 0 {
			t.Fatalf("request %s = %v, want %v", req.Id, req, want[req.Id])
		}
	}
	if len(answered) != len(old) {
		t.Fatalf("answered %v", answered)
	}
}
