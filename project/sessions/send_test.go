package sessions

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"example.com/app/shared/db/gen/store"
)

func TestSendRefusesAMessageItCannotRead(t *testing.T) {
	t.Parallel()
	from := store.Thread{ID: "th_1", ProjectID: "p_1", Title: "Sender"}
	cases := []struct {
		name string
		args map[string]any
		code string
		says string
	}{
		{"an unknown mode", map[string]any{"to": "coordinator", "text": "hi", "mode": "shout"}, "bad_request", "mode is"},
		{"no text", map[string]any{"to": "coordinator"}, "bad_request", "text is empty"},
		{"blank text", map[string]any{"to": "coordinator", "text": " \n "}, "bad_request", "text is empty"},
		{"text that is not a string", map[string]any{"to": "coordinator", "text": 5.0}, "bad_request", "text is empty"},
		{"steering the coordinator", map[string]any{"to": "coordinator", "text": "stop", "mode": "steer"}, "forbidden", "steer"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			host := &fakeHost{}
			out, err := newTestService(host).Tool(context.Background(), store.Run{}, from, "sessions_send", c.args)
			if err == nil || out != "" {
				t.Fatalf("send = %q, %v, want a refusal", out, err)
			}
			if code := codeOf(t, err); code != c.code {
				t.Fatalf("code = %q, want %q", code, c.code)
			}
			if !strings.Contains(err.Error(), c.says) {
				t.Fatalf("error %q does not say %q", err, c.says)
			}
			if len(host.wakes) != 0 {
				t.Fatal("a refused message woke the coordinator")
			}
		})
	}
}

func TestSendToTheCoordinatorWakesItWithThePeerMessage(t *testing.T) {
	t.Parallel()
	from := store.Thread{ID: "th_1", ProjectID: "p_1", Title: "Sender"}
	for _, mode := range []string{"", "notify", "ask"} {
		t.Run("mode "+mode, func(t *testing.T) {
			t.Parallel()
			host := &fakeHost{}
			out, err := newTestService(host).Tool(context.Background(), store.Run{}, from, "sessions_send",
				map[string]any{"to": " coordinator ", "text": "  the build is red ", "mode": mode})
			if err != nil {
				t.Fatal(err)
			}
			var res map[string]string
			if err := json.Unmarshal([]byte(out), &res); err != nil {
				t.Fatalf("result %q is not JSON: %v", out, err)
			}
			if res["status"] != "delivered" || !strings.HasPrefix(res["msg_id"], "pm") {
				t.Fatalf("result = %v", res)
			}
			want := woken{"p_1", "thread.message", "thread.message|th_1|thread|peer|Sender|the build is red"}
			if len(host.wakes) != 1 || host.wakes[0] != want {
				t.Fatalf("wakes = %v, want %v", host.wakes, want)
			}
		})
	}
}
