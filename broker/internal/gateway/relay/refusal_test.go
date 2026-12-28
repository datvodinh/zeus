package relay

import (
	"strings"
	"testing"

	"example.com/app/shared/common"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestARefusalKeepsEverythingTheComputerSaid(t *testing.T) {
	t.Parallel()
	d := computers.NewMachine("m_1", "Mini", nil)
	d.Version = "1.14.1"
	err := refusal(d, &pb.RelayReply{ErrorCode: "conflict", ErrorMessage: "too many threads", ErrorReason: "per_thread", ErrorCounts: map[string]int32{"open": 8}})
	we, ok := err.(*wire.Error) //nolint:errorlint // refusal returns the error itself
	if !ok || we.Code != "conflict" || we.Message != "too many threads" || we.Reason != "per_thread" || we.Counts["open"] != 8 {
		t.Fatalf("err = %#v", err)
	}
}

func TestARequestAnOlderDaemonCallsBadNamesBothVersions(t *testing.T) {
	t.Parallel()
	d := computers.NewMachine("m_1", "Mini", nil)
	d.Version = "1.14.1"
	got := refusal(d, &pb.RelayReply{ErrorCode: "bad_request", ErrorMessage: "unknown project avatar cap.green"}).Error()
	want := "bad_request: unknown project avatar cap.green. Mini runs version 1.14.1 and this server is " + common.Version + ": update the machine and try again"
	if got != want {
		t.Errorf("err = %q, want %q", got, want)
	}
}

func TestOnlyWhatADaemonDoesNotKnowIsBlamedOnItsVersion(t *testing.T) {
	t.Parallel()
	for said, want := range map[string]bool{
		"unknown project look cap.green.none":    true,
		"this computer does not know that call":  true,
		"this computer does not know \"thing\"":  true,
		"editor.trees is not about a project":    true,
		"a schedule needs a name":                false,
		"name is the file's name":                false,
		"the coordinator's model is not a model": false,
	} {
		d := computers.NewMachine("m_1", "Mini", nil)
		d.Version = "1.14.1"
		got := refusal(d, &pb.RelayReply{ErrorCode: "bad_request", ErrorMessage: said}).Error()
		if strings.Contains(got, "update the machine") != want || !strings.HasPrefix(got, "bad_request: "+said) {
			t.Errorf("%q became %q", said, got)
		}
	}
}

func TestBehind(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		daemon, broker string
		want           bool
	}{
		{"1.14.1", "1.31.0", true},
		{"1.9.0", "1.10.0", true},
		{"v1.31.0", "1.31.1", true},
		{"1.31.0", "1.31.0", false},
		{"1.32.0", "1.31.9", false},
		{"1.31.0", "dev", true},
		{"dev", "1.31.0", false},
		{"", "1.31.0", false},
	} {
		if got := behind(c.daemon, c.broker); got != c.want {
			t.Errorf("behind(%q, %q) = %v", c.daemon, c.broker, got)
		}
	}
}
