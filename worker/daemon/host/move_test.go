package host

import (
	"encoding/json"
	"testing"

	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestAStepOfTakingAProjectIsRefused(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		f    *pb.HostFrame
		want string
	}{
		{"a begin that is not JSON", frame(tunnel.KindMoveBegin, "p1"), "bad_request"},
		{"a begin cut short", frame(tunnel.KindMoveBegin, `{"project":"p1","sche`), "bad_request"},
		{"a begin that names no project", frame(tunnel.KindMoveBegin, `{"schema":4}`), "bad_request"},
		{"a begin with no records open", frame(tunnel.KindMoveBegin, `{"project":"p1","schema":4}`), "unavailable"},
		{"rows with no project begun", &pb.HostFrame{Kind: tunnel.KindMoveRows, Stream: "threads", Body: []byte("[]")}, "failed_precondition"},
		{"a blob with no project begun", &pb.HostFrame{Kind: tunnel.KindMoveBlob, Stream: "b1", Body: []byte("x")}, "failed_precondition"},
		{"a blob's end with no project begun", &pb.HostFrame{Kind: tunnel.KindMoveBlobEnd, Stream: "b1"}, "failed_precondition"},
		{"a commit with no project begun", frame(tunnel.KindMoveCommit, "p1"), "failed_precondition"},
		{"an abort with no records open", frame(tunnel.KindMoveAbort, "p1"), "unavailable"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s, _ := newService(t)
			_, err := s.serve(t.Context(), c.f)
			wantCode(t, err, c.want)
			if s.taking != nil {
				t.Fatal("a refused step left a project on its way in")
			}
		})
	}
}

func TestTheBrokerLettingGoOfAProjectIsTakenQuietlyWithNoProjectSide(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	if _, err := s.serve(t.Context(), frame(tunnel.KindMoveDone, "p1")); err != nil {
		t.Fatal(err)
	}
}

func TestAStepOfGivingAProjectIsRefused(t *testing.T) {
	t.Parallel()
	backup := func(b tunnel.BackupBegin) string {
		raw, _ := json.Marshal(b)
		return string(raw)
	}
	key := make([]byte, 32)
	cases := []struct {
		name string
		f    *pb.HostFrame
		want string
	}{
		{"a move out with no records open", frame(tunnel.KindMoveOutBegin, "p1"), "unavailable"},
		{"a copy out with no records open", frame(tunnel.KindCopyOutBegin, "p1"), "unavailable"},
		{"a backup with no records open", frame(tunnel.KindBackupOutBegin, backup(tunnel.BackupBegin{Project: "p1", Key: key})), "unavailable"},
		{"a backup that is not JSON", frame(tunnel.KindBackupOutBegin, "p1"), "bad_request"},
		{"a backup cut short", frame(tunnel.KindBackupOutBegin, `{"project":"p1","key":"AAAA`), "bad_request"},
		{"a backup of no project", frame(tunnel.KindBackupOutBegin, backup(tunnel.BackupBegin{Key: key})), "bad_request"},
		{"a backup for a key that is too short", frame(tunnel.KindBackupOutBegin, backup(tunnel.BackupBegin{Project: "p1", Key: key[:31]})), "bad_request"},
		{"a backup for a key that is too long", frame(tunnel.KindBackupOutBegin, backup(tunnel.BackupBegin{Project: "p1", Key: make([]byte, 33)})), "bad_request"},
		{"a backup for no key", frame(tunnel.KindBackupOutBegin, backup(tunnel.BackupBegin{Project: "p1"})), "bad_request"},
		{"the next piece of a project not being given", frame(tunnel.KindMoveOutNext, "p1"), "failed_precondition"},
		{"the end of a project not being given", frame(tunnel.KindMoveOutEnd, "p1"), "failed_precondition"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s, _ := newService(t)
			_, err := s.serve(t.Context(), c.f)
			wantCode(t, err, c.want)
			if s.giving != nil {
				t.Fatal("a refused step left a project on its way out")
			}
		})
	}
}

func TestKeepingAProjectThatIsNotBeingGivenAnswersAsIfItWere(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	if _, err := s.serve(t.Context(), frame(tunnel.KindMoveOutAbort, "p1")); err != nil {
		t.Fatal(err)
	}
}
