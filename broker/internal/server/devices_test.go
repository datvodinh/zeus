package server

import (
	"strings"
	"testing"
	"time"

	"example.com/app/broker/pkg/auth"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestTopicOKTakesOnlyTheBundleIDOfAnAppTheBrokerServes(t *testing.T) {
	t.Parallel()
	s := &Server{cfg: Config{AppIDs: []string{"TEAM1.com.example.app", "TEAM2.com.example.mac", "nodot", ".leading"}}}
	for topic, want := range map[string]bool{
		"com.example.app":       true,
		"com.example.mac":       true,
		"TEAM1.com.example.app": false,
		"com.example.other":     false,
		"example.app":           false,
		"":                      false,
		"nodot":                 false,
		"leading":               false,
	} {
		if got := s.topicOK(topic); got != want {
			t.Errorf("topicOK(%q) = %v, want %v", topic, got, want)
		}
	}
}

func TestRegisterDeviceRefusesABadTokenPlatformOrApp(t *testing.T) {
	t.Parallel()
	s := &Server{cfg: Config{AppIDs: []string{"TEAM.com.example.app"}}}
	for name, c := range map[string]struct {
		d    *pb.DeviceRegister
		want string
	}{
		"no token":           {&pb.DeviceRegister{Token: "", Platform: "ios", Topic: "com.example.app"}, "that device token is not valid"},
		"a blank token":      {&pb.DeviceRegister{Token: "  \n", Platform: "ios", Topic: "com.example.app"}, "that device token is not valid"},
		"an oversized token": {&pb.DeviceRegister{Token: strings.Repeat("a", 201), Platform: "ios", Topic: "com.example.app"}, "that device token is not valid"},
		"another platform":   {&pb.DeviceRegister{Token: "tok", Platform: "android", Topic: "com.example.app"}, "platform is ios or macos"},
		"no platform":        {&pb.DeviceRegister{Token: "tok", Topic: "com.example.app"}, "platform is ios or macos"},
		"another app":        {&pb.DeviceRegister{Token: "tok", Platform: "macos", Topic: "com.evil.app"}, "this broker doesn't serve that app"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := s.registerDevice(t.Context(), auth.Identity{UserID: "u1"}, c.d)
			if err == nil || err.Error() != c.want {
				t.Fatalf("error = %v, want %q", err, c.want)
			}
		})
	}
}

func TestQuickActionIsNeverOfferedForCredentialsSchedulesMachinesOrNodes(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		ap   *pb.Approval
		want bool
	}{
		"a shell command":            {&pb.Approval{Action: "shell"}, true},
		"a file write":               {&pb.Approval{Action: "file_write"}, true},
		"a push":                     {&pb.Approval{Action: "push"}, true},
		"a capability of the broker": {&pb.Approval{Action: "capability"}, true},
		"a capability of a node":     {&pb.Approval{Action: "capability", NodeName: "printer"}, false},
		"a schedule":                 {&pb.Approval{Action: "schedule"}, false},
		"a new machine":              {&pb.Approval{Action: "pair"}, false},
		"a credential":               {&pb.Approval{Action: "secret"}, false},
		"a branch push":              {&pb.Approval{Action: "push_branch"}, false},
		"a sign-in":                  {&pb.Approval{Action: "login"}, false},
		"a message between agents":   {&pb.Approval{Action: "peer_message"}, false},
	} {
		if got := quickAction(c.ap); got != c.want {
			t.Errorf("%s: quickAction = %v, want %v", name, got, c.want)
		}
	}
}

func TestInQuietReadsTheHoursInTheOwnersTimeZone(t *testing.T) {
	t.Parallel()
	at := func(h, m int) time.Time { return time.Date(2026, 3, 10, h, m, 0, 0, time.UTC) }
	for name, c := range map[string]struct {
		hours, zone string
		now         time.Time
		want        bool
	}{
		"no hours set":                    {"", "", at(23, 0), false},
		"not a range":                     {"22:00", "", at(23, 0), false},
		"inside a night range, evening":   {"22:00-07:00", "", at(23, 30), true},
		"inside a night range, morning":   {"22:00-07:00", "", at(6, 59), true},
		"the minute a night range ends":   {"22:00-07:00", "", at(7, 0), false},
		"the minute a night range starts": {"22:00-07:00", "", at(22, 0), true},
		"outside a night range":           {"22:00-07:00", "", at(12, 0), false},
		"inside a day range":              {"09:00-17:30", "", at(17, 29), true},
		"the minute a day range ends":     {"09:00-17:30", "", at(17, 30), false},
		"before a day range":              {"09:00-17:30", "", at(8, 59), false},
		"spaces around the times":         {" 09:00 - 17:30 ", "", at(10, 0), true},
		"an empty range is never quiet":   {"08:00-08:00", "", at(8, 0), false},
		"in the owner's zone":             {"22:00-07:00", "Asia/Ho_Chi_Minh", at(16, 0), true},
		"awake in the owner's zone":       {"22:00-07:00", "Asia/Ho_Chi_Minh", at(1, 0), false},
		"an unknown zone reads as UTC":    {"22:00-07:00", "Mars/Olympus", at(23, 0), true},
	} {
		if got := inQuiet(&pb.Settings{QuietHours: c.hours, TimeZone: c.zone}, c.now); got != c.want {
			t.Errorf("%s: inQuiet = %v, want %v", name, got, c.want)
		}
	}
}

// A computer action that sends, buys or deletes says so on the phone's lock screen, not "Approval".
func TestAComputerClassHasItsOwnPushWord(t *testing.T) {
	t.Parallel()
	for action, want := range map[string]string{
		"cu_action": "Act on the screen", "cu_action:send": "Send on a screen", "cu_action:buy": "Buy on a screen",
		"cu_action:delete": "Delete on a screen",
	} {
		if got := actionWord[action]; got != want {
			t.Errorf("%s reads %q, want %q", action, got, want)
		}
	}
}
