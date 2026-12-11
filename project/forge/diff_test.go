package forge

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

type entry struct{ name, body string }

// archive is a checkpoint archive: a gzipped tar of these entries.
func archive(t *testing.T, entries ...entry) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		if err := tw.WriteHeader(&tar.Header{Name: e.name, Mode: 0o600, Size: int64(len(e.body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

const changesJSON = `{"files":[{"path":"a.go","status":"modified","additions":3,"deletions":1}],"unknownField":7}`

func TestReadSavedFindsTheChangesAfterTheMeta(t *testing.T) {
	t.Parallel()
	for name, b := range map[string][]byte{
		"after meta.json": archive(t, entry{"meta.json", `{}`}, entry{"changes.json", changesJSON}, entry{"work/a.go", "package a"}),
		"first":           archive(t, entry{"changes.json", changesJSON}),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			out, err := readSaved(bytes.NewReader(b))
			if err != nil {
				t.Fatal(err)
			}
			if len(out.Files) != 1 || out.Files[0].Path != "a.go" || out.Files[0].Additions != 3 || out.Files[0].Deletions != 1 {
				t.Errorf("changes = %v", out)
			}
		})
	}
}

func TestReadSavedRefusesAnArchiveWithoutChangesUpFront(t *testing.T) {
	t.Parallel()
	late := archive(t, entry{"meta.json", `{}`}, entry{"work/a.go", "x"}, entry{"changes.json", changesJSON})
	out, err := readSaved(bytes.NewReader(late))
	if err == nil {
		t.Fatalf("changes.json as the third entry was read: %v", out)
	}
	if !strings.Contains(err.Error(), "no list of changes") {
		t.Errorf("error = %v", err)
	}
}

func TestReadSavedRefusesMalformedTruncatedAndEmptyArchives(t *testing.T) {
	t.Parallel()
	good := archive(t, entry{"meta.json", `{}`}, entry{"changes.json", changesJSON})
	var plainTar bytes.Buffer
	tw := tar.NewWriter(&plainTar)
	_ = tw.WriteHeader(&tar.Header{Name: "changes.json", Size: 2})
	_, _ = tw.Write([]byte("{}"))
	_ = tw.Close()
	var notTar bytes.Buffer
	gz := gzip.NewWriter(&notTar)
	_, _ = gz.Write(bytes.Repeat([]byte("not a tar archive "), 100))
	_ = gz.Close()
	cases := map[string][]byte{
		"empty":               nil,
		"not gzip":            []byte("changes.json"),
		"a tar without gzip":  plainTar.Bytes(),
		"gzip without a tar":  notTar.Bytes(),
		"gzip header only":    good[:10],
		"cut in the middle":   good[:len(good)/2],
		"no entries":          archive(t),
		"only meta.json":      archive(t, entry{"meta.json", `{}`}),
		"changes is not JSON": archive(t, entry{"changes.json", `{"files":[`}),
		"changes is a list":   archive(t, entry{"changes.json", `[1,2,3]`}),
		"files is a string":   archive(t, entry{"changes.json", `{"files":"a.go"}`}),
	}
	for name, b := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if out, err := readSaved(bytes.NewReader(b)); err == nil {
				t.Fatalf("readSaved answered %v, want an error", out)
			}
		})
	}
}

func TestReadSavedReadsALargeListOfChanges(t *testing.T) {
	t.Parallel()
	var sb strings.Builder
	sb.WriteString(`{"files":[`)
	for i := range 5000 {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(`{"path":"dir/file.go","patch":"` + strings.Repeat("+line\\n", 20) + `"}`)
	}
	sb.WriteString(`]}`)
	out, err := readSaved(bytes.NewReader(archive(t, entry{"meta.json", `{}`}, entry{"changes.json", sb.String()})))
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Files) != 5000 {
		t.Errorf("files = %d, want 5000", len(out.Files))
	}
}

// answering makes a connected computer whose daemon answers each DiffGet with what reply returns.
func answering(s *Service, reply func(*pb.DiffGet) *pb.DiffReport) *fakeLink {
	const id = "m1"
	l := &fakeLink{}
	m := computers.NewMachine(id, id, l)
	l.onPush = func(ev *pb.Event) {
		if g := ev.GetDiffGet(); g != nil && reply != nil {
			if r := reply(g); r != nil {
				s.DiffReport(m, r)
			}
		}
	}
	s.online.Add(m)
	return l
}

func TestLiveDiffIsWhatTheMachineAnswers(t *testing.T) {
	t.Parallel()
	s, _ := bare(newGitHub(true), fakeLeases{})
	l := answering(s, func(g *pb.DiffGet) *pb.DiffReport {
		return &pb.DiffReport{Id: g.Id, Found: true, Changes: &pb.ChangedFiles{Files: []*pb.ChangedFile{{Path: "a.go"}}}}
	})
	out := s.liveDiff(context.Background(), store.Thread{ID: "t1"}, "m1", "acme/app")
	if out == nil || out.Source != "live" || out.AsOfMs == 0 || len(out.Files) != 1 {
		t.Fatalf("liveDiff = %v", out)
	}
	g := l.events[0].GetDiffGet()
	if g.GetThread() != "t1" || g.GetRepo() != "acme/app" || g.GetId() == "" {
		t.Errorf("asked %v", g)
	}
	if len(s.waiting) != 0 {
		t.Errorf("%d waiters left behind", len(s.waiting))
	}
}

func TestLiveDiffIsNothingWhenTheMachineCannotAnswer(t *testing.T) {
	t.Parallel()
	changes := &pb.ChangedFiles{Files: []*pb.ChangedFile{{Path: "a.go"}}}
	cases := map[string]func(*pb.DiffGet) *pb.DiffReport{
		"no folder for the thread": func(g *pb.DiffGet) *pb.DiffReport { return &pb.DiffReport{Id: g.Id, Found: false, Changes: changes} },
		"an error": func(g *pb.DiffGet) *pb.DiffReport {
			return &pb.DiffReport{Id: g.Id, Found: true, Error: "git failed", Changes: changes}
		},
		"no changes in the answer": func(g *pb.DiffGet) *pb.DiffReport { return &pb.DiffReport{Id: g.Id, Found: true} },
	}
	for name, reply := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, _ := bare(newGitHub(true), fakeLeases{})
			answering(s, reply)
			if out := s.liveDiff(context.Background(), store.Thread{ID: "t1"}, "m1", "acme/app"); out != nil {
				t.Errorf("liveDiff = %v, want nil", out)
			}
		})
	}
}

func TestLiveDiffAsksNoOneWithoutAMachineOrARepository(t *testing.T) {
	t.Parallel()
	s, _ := bare(newGitHub(true), fakeLeases{})
	l := answering(s, nil)
	if out := s.liveDiff(context.Background(), store.Thread{ID: "t1"}, "m2", "acme/app"); out != nil {
		t.Errorf("an offline machine answered %v", out)
	}
	if out := s.liveDiff(context.Background(), store.Thread{ID: "t1"}, "m1", ""); out != nil {
		t.Errorf("a thread without a repository answered %v", out)
	}
	if len(l.events) != 0 {
		t.Errorf("pushed %d events", len(l.events))
	}
}

func TestLiveDiffGivesUpWhenThePushFailsOrTheCallerLeaves(t *testing.T) {
	t.Parallel()
	s, _ := bare(newGitHub(true), fakeLeases{})
	l := answering(s, nil)
	l.err = errors.New("socket closed")
	if out := s.liveDiff(context.Background(), store.Thread{ID: "t1"}, "m1", "acme/app"); out != nil {
		t.Errorf("liveDiff = %v after a failed push", out)
	}
	l.err = nil
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if out := s.liveDiff(ctx, store.Thread{ID: "t1"}, "m1", "acme/app"); out != nil {
		t.Errorf("liveDiff = %v for a caller that left", out)
	}
	if len(s.waiting) != 0 {
		t.Errorf("%d waiters left behind", len(s.waiting))
	}
}

func TestDiffReportOnlyTheAskedMachineMayAnswer(t *testing.T) {
	t.Parallel()
	s, _ := bare(newGitHub(true), fakeLeases{})
	w := waiter{"m1", make(chan *pb.DiffReport, 1)}
	s.waiting["diff_1"] = w
	other, asked := computers.NewMachine("m2", "two", &fakeLink{}), computers.NewMachine("m1", "one", &fakeLink{})

	s.DiffReport(other, &pb.DiffReport{Id: "diff_1", Found: true})
	s.DiffReport(asked, &pb.DiffReport{Id: "diff_unknown", Found: true})
	if len(w.ch) != 0 {
		t.Fatalf("an answer from another machine or for another request was taken")
	}
	s.DiffReport(asked, &pb.DiffReport{Id: "diff_1", Found: true, Error: "first"})
	s.DiffReport(asked, &pb.DiffReport{Id: "diff_1", Found: true, Error: "second"})
	if got := <-w.ch; got.Error != "first" {
		t.Errorf("answer = %v, want the first", got)
	}
	if len(w.ch) != 0 {
		t.Errorf("a second answer was kept")
	}
}

func TestAMachineThatSaysNothingLeavesTheRelayTimeForTheSavedTurn(t *testing.T) {
	t.Parallel()
	// A thread's diff on a project's computer is an app call relayed by the broker: waiting out the machine must
	// still leave time to read the checkpoint and answer.
	const relayWait = 15 * time.Second // the broker's -relay-timeout
	if diffWait+5*time.Second > relayWait {
		t.Fatalf("diffWait %s leaves under 5 s of the relay's %s", diffWait, relayWait)
	}
}
