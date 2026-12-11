package side

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
)

func TestSettingsDefaults(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	st := s.Settings(context.Background())
	if len(st.CoordinatorHosts) != 1 || st.CoordinatorHosts[0].Harness != "claude-code" {
		t.Errorf("hosts: %v", st.CoordinatorHosts)
	}
	if st.MaxParallelPerSubscription != 3 || st.DailySpendCapUsd != 20 || st.TimeZone != "UTC" || st.QuietHours != "22:00-07:00" {
		t.Errorf("limits: %v", st)
	}
	if !st.ApprovalsOnPhone {
		t.Errorf("switches: %v", st)
	}
	if st.AgentMode != "auto" {
		t.Errorf("mode: %q, want auto", st.AgentMode)
	}
	if b, _ := protojson.Marshal(st); strings.Contains(string(b), "switch") {
		t.Errorf("the defaults still carry a failover switch: %s", b)
	}
	// A row saved before v1.67 still holds the switches; it reads, and they are gone.
	old, _ := unitSide(fakeDB{setting: []byte(`{"timeZone":"Europe/Paris","switchOnLimit":false,"switchBackAfterReset":true}`)})
	got := old.Settings(context.Background())
	if got.TimeZone != "Europe/Paris" || got.AgentMode != "auto" || len(got.ProtoReflect().GetUnknown()) != 0 {
		t.Errorf("an old row reads as %v", got)
	}
}

func TestSettingsStoredOverTheDefaults(t *testing.T) {
	t.Parallel()
	stored := `{"timeZone":"Asia/Ho_Chi_Minh","coordinatorHosts":[{"harness":"codex","model":"m"},{"harness":"claude-code"}],
		"agentMode":"ask_installs","someFieldFromTheFuture":1}`
	s, _ := unitSide(fakeDB{setting: []byte(stored)})
	st := s.Settings(context.Background())
	if st.TimeZone != "Asia/Ho_Chi_Minh" {
		t.Errorf("time zone %q", st.TimeZone)
	}
	if got := HostHarnesses(st); !reflect.DeepEqual(got, []string{"codex", "claude-code"}) {
		t.Errorf("hosts %v", got)
	}
	if st.AgentMode != "ask_installs" {
		t.Errorf("mode: %q, want the stored one", st.AgentMode)
	}
	unknown, _ := unitSide(fakeDB{setting: []byte(`{"agentMode":"yolo"}`)})
	if got := unknown.Settings(context.Background()).AgentMode; got != "auto" {
		t.Errorf("an unknown mode reads as %q, want auto", got)
	}
}

func TestSettingsThatCannotBeReadStillNameAMode(t *testing.T) {
	t.Parallel()
	for _, stored := range []string{"{", "not json", `{"timeZone":`, `[1,2]`, "\x00", `{"agentMode":7}`, strings.Repeat("{", 100000)} {
		s, _ := unitSide(fakeDB{setting: []byte(stored)})
		st := s.Settings(context.Background())
		if st.AgentMode != "auto" {
			t.Errorf("stored %.20q: %v", stored, st)
		}
		if got := s.workspaceTZ(context.Background()); got == nil {
			t.Errorf("stored %.20q: no time zone", stored)
		}
	}
}

func TestWorkspaceTimeZoneFallsBackToUTC(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		`{"timeZone":"Asia/Ho_Chi_Minh"}`: "Asia/Ho_Chi_Minh",
		`{"timeZone":"Mars/Olympus"}`:     "UTC",
		`{"timeZone":"../../etc/passwd"}`: "UTC",
		`{}`:                              "UTC",
	}
	for stored, want := range cases {
		s, _ := unitSide(fakeDB{setting: []byte(stored)})
		if got := s.workspaceTZ(context.Background()); got.String() != want {
			t.Errorf("%s: got %s, want %s", stored, got, want)
		}
		if got := (memoryHost{s}).TimeZone(context.Background()); got.String() != want {
			t.Errorf("%s: memory reads %s, want %s", stored, got, want)
		}
		if got := (filesHost{s}).TimeZone(context.Background()); got.String() != want {
			t.Errorf("%s: files read %s, want %s", stored, got, want)
		}
	}
	s, _ := unitSide(fakeDB{})
	if got := s.workspaceTZ(context.Background()); got != time.UTC {
		t.Errorf("no settings: %s", got)
	}
	if got := (scheduleHost{s}).TimeZone(context.Background()); got != "UTC" {
		t.Errorf("schedules read %q", got)
	}
}

func TestEnvelopeIsJSONWithEveryField(t *testing.T) {
	t.Parallel()
	text := "line one\n\"quoted\" </script>   é"
	env := Envelope("chat.message", "m1", "human", "principal", `Ada "the" Lovelace`, text)
	var got map[string]string
	if err := json.Unmarshal([]byte(env), &got); err != nil {
		t.Fatalf("not JSON: %v: %s", err, env)
	}
	want := map[string]string{"kind": "chat.message", "id": "m1", "from": "human", "trust": "principal", "name": `Ada "the" Lovelace`, "text": text}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := (hubHost{}).Envelope("k", "i", "f", "t", "n", "x"); got != Envelope("k", "i", "f", "t", "n", "x") {
		t.Errorf("the hub's envelope differs: %s", got)
	}
}

func TestOutputListPassesOnAStoreFailure(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	if out, err := s.OutputList(context.Background(), "p1"); err == nil || out != nil {
		t.Fatalf("got %v, %v; want the store's error", out, err)
	}
}
