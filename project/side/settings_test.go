package side

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestSettingsOfANewWorkspaceAreTheDefaults(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	st := s.Settings(context.Background())
	if len(st.CoordinatorHosts) != 1 || st.CoordinatorHosts[0].Harness != "claude-code" {
		t.Errorf("hosts: %v", st.CoordinatorHosts)
	}
	if st.MaxParallelPerSubscription != 3 || st.DailySpendCapUsd != 20 || st.TimeZone != "UTC" || st.QuietHours != "22:00-07:00" {
		t.Errorf("limits: %v", st)
	}
	if !st.SwitchOnLimit || !st.SwitchBackAfterReset || !st.ApprovalsOnPhone || st.ApproveProdWith != "hold_passkey" {
		t.Errorf("switches: %v", st)
	}
	want := map[string]string{"dev": "auto", "staging": "auto", "prod": "auto"}
	if !reflect.DeepEqual(st.EnvDefaults, want) {
		t.Errorf("modes: %v, want %v", st.EnvDefaults, want)
	}
}

func TestSettingsStoredOverTheDefaults(t *testing.T) {
	t.Parallel()
	stored := `{"timeZone":"Asia/Ho_Chi_Minh","coordinatorHosts":[{"harness":"codex","model":"m"},{"harness":"claude-code"}],
		"envDefaults":{"prod":"ask_every","staging":"ask_installs","dev":"yolo","moon":"ask_every"},"someFieldFromTheFuture":1}`
	s, _ := unitSide(fakeDB{setting: []byte(stored)})
	st := s.Settings(context.Background())
	if st.TimeZone != "Asia/Ho_Chi_Minh" {
		t.Errorf("time zone %q", st.TimeZone)
	}
	if got := HostHarnesses(st); !reflect.DeepEqual(got, []string{"codex", "claude-code"}) {
		t.Errorf("hosts %v", got)
	}
	want := map[string]string{"dev": "auto", "staging": "ask_installs", "prod": "ask_every"}
	if !reflect.DeepEqual(st.EnvDefaults, want) {
		t.Errorf("modes: %v, want %v (an unknown mode is auto, an unknown environment is dropped)", st.EnvDefaults, want)
	}
}

func TestSettingsThatCannotBeReadStillNameAModeForEveryEnvironment(t *testing.T) {
	t.Parallel()
	for _, stored := range []string{"{", "not json", `{"timeZone":`, `[1,2]`, "\x00", `{"envDefaults":"x"}`, strings.Repeat("{", 100000)} {
		s, _ := unitSide(fakeDB{setting: []byte(stored)})
		st := s.Settings(context.Background())
		if st.EnvDefaults["prod"] != "auto" || st.EnvDefaults["dev"] != "auto" || len(st.EnvDefaults) != 3 {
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
