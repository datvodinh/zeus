package workplace

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"pgregory.net/rapid"

	"example.com/app/shared/common/ids"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/checkpoint"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/harness/procgroup"
	"example.com/app/worker/daemon/link"
	"example.com/app/worker/daemon/link/linktest"
)

// makeFolderVar has the test binary be a daemon that makes one thread's folder, for a test that stops it.
const makeFolderVar = "WORKPLACE_TEST_MAKE_FOLDER"

type folderJob struct {
	Broker, Work, Checkout string
	Assigned               json.RawMessage
}

// makeFolder makes a thread's folder, as the start of its agent does.
func makeFolder(ctx context.Context, job folderJob) (*Place, error) {
	a := &pb.RunAssigned{}
	if err := protojson.Unmarshal(job.Assigned, a); err != nil {
		return nil, err
	}
	l := link.New(job.Broker, func() (*tls.Config, error) { return nil, nil })
	d := New(Config{WorkDir: job.Work, Repos: fixed(map[string]string{"web": job.Checkout})}, slog.New(slog.DiscardHandler), nil, nil, l)
	p := d.Open(a, Stream{})
	if err := p.folder(ctx); err != nil {
		return nil, err
	}
	own, err := doors.Open(ctx, p.Doors(ids.New("t")))
	if err != nil {
		return nil, err
	}
	defer own.Close()
	err = p.FromBase(ctx, own)
	return p, err
}

// makeFolderFor does it for the test that started this process, and says when it begins.
func makeFolderFor(spec string) int {
	var job folderJob
	if err := json.Unmarshal([]byte(spec), &job); err != nil {
		return 2
	}
	fmt.Println("begin")
	if _, err := makeFolder(context.Background(), job); err != nil {
		fmt.Println(err)
		return 1
	}
	return 0
}

// Bug: a thread whose computer stopped while git made its folder went on without most files, or without its saved work.
// Property: whenever and however often the computer stops while a folder is made, alone or with its git, the next run
// has every file on the thread's branch, with the saved work if any, and a later run keeps the folder.
func TestAFolderLeftHalfMadeIsMadeAgain(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("there nothing waits for a git that goes on after its daemon, and what is begun beside it fails")
	}
	if f := flag.Lookup("rapid.checks"); f != nil && f.Value.String() == f.DefValue {
		_ = f.Value.Set("25") // each case makes a folder of 3,000 files two to four times
		defer func() { _ = f.Value.Set(f.DefValue) }()
	}
	origin := gitRepo(t)
	for i := range 3000 {
		write(t, filepath.Join(origin, fmt.Sprintf("d%02d", i%40), fmt.Sprintf("f%04d.txt", i)), "a line\n")
	}
	commit(t, origin, "many")
	checkout, first := filepath.Join(t.TempDir(), "checkout"), filepath.Join(t.TempDir(), "first")
	git(t, origin, "clone", "-q", origin, checkout)
	git(t, origin, "clone", "-q", origin, first)
	start := git(t, origin, "rev-parse", "HEAD")
	git(t, origin, "checkout", "-q", "-b", "integration")
	for i := range 1500 {
		write(t, filepath.Join(origin, fmt.Sprintf("d%02d", i%40), fmt.Sprintf("f%04d.txt", i)), "another line\n")
	}
	integration := commit(t, origin, "merged")
	git(t, origin, "checkout", "-q", "main")

	// The work of a thread that was on another computer: a commit, a change and a new file.
	write(t, filepath.Join(first, "done.txt"), "done")
	commit(t, first, "done")
	write(t, filepath.Join(first, "README.md"), "changed")
	write(t, checkpoint.BaseFile(first), start)
	var one sync.Mutex // a request goes on when whoever made it was stopped
	saved := func(thread string) []byte {
		one.Lock()
		defer one.Unlock()
		var out bytes.Buffer
		if _, err := checkpoint.Save(first, thread, "web", 0, checkpoint.Scanner{}, &out); err != nil {
			t.Fatal(err)
		}
		return out.Bytes()
	}
	b := &linktest.Broker{}
	b.HTTP = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(saved("th_" + filepath.Base(r.URL.Path)))
	})
	newPlaces(t, b, Config{})
	work := filepath.Join(t.TempDir(), "work")
	n := 0
	job := func(moved bool) (folderJob, *pb.RunAssigned) {
		n++
		a := assigned(fmt.Sprintf("r%d", n), "codex")
		a.Thread.Needs = &pb.Needs{Repo: "web"}
		a.BaseBranch = "integration"
		if moved {
			a.Checkpoint = &pb.Checkpoint{Id: "ck_" + a.Run.Id}
		}
		raw, err := protojson.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}
		return folderJob{Broker: b.URL, Work: work, Checkout: checkout, Assigned: raw}, a
	}
	probe, _ := job(false)
	from := time.Now()
	if _, err := makeFolder(t.Context(), probe); err != nil {
		t.Fatal(err)
	}
	whole := time.Since(from)

	left := shortDir(t) // whatever one that is stopped had in its hands
	rapid.Check(t, func(rt *rapid.T) {
		moved := rapid.Bool().Draw(rt, "with saved work")
		job, a := job(moved)
		spec, _ := json.Marshal(job)
		goesOn := false
		for i := range rapid.IntRange(1, 3).Draw(rt, "stops") {
			// The first part of the way is the shortest: what an earlier one left goes away in it.
			after := whole * time.Duration(rapid.OneOf(rapid.IntRange(0, 110), rapid.IntRange(0, 20)).Draw(rt, "after, % of the way")) / 100
			alone := rapid.Bool().Draw(rt, "its git goes on")
			cmd := exec.Command(os.Args[0])
			cmd.Env = append(os.Environ(), makeFolderVar+"="+string(spec), "TMPDIR="+left)
			procgroup.Own(cmd)
			out, err := cmd.StdoutPipe()
			if err != nil {
				rt.Fatal(err)
			}
			if err := cmd.Start(); err != nil {
				rt.Fatal(err)
			}
			if line, err := bufio.NewReader(out).ReadString('\n'); err != nil || line != "begin\n" {
				rt.Fatalf("stop %d: %q, %v", i, line, err)
			}
			time.Sleep(after)
			if alone {
				goesOn = true
				_ = cmd.Process.Kill()
			} else {
				_ = procgroup.Kill(cmd)
			}
			_ = cmd.Wait()
		}
		// Git takes these locks for moments, and a stop in one of them leaves it. One that a git which goes on has is its own.
		if lock := rapid.SampledFrom([]string{"", "refs/heads/thread/" + a.Thread.Id, "config", "packed-refs"}).Draw(rt, "a lock left behind"); lock != "" {
			lock = filepath.Join(checkout, ".git", lock+".lock")
			_ = os.MkdirAll(filepath.Dir(lock), 0o755)
			if f, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL, 0o600); err == nil {
				_ = f.Close()
				long := time.Now().Add(-2 * time.Minute)
				_ = os.Chtimes(lock, long, long)
			}
		}

		// A stop between opening a file and writing it leaves it empty.
		if cut := rapid.SampledFrom([]string{"", "HEAD", "commondir", "gitdir", "locked"}).Draw(rt, "a file left empty"); !goesOn && exists(filepath.Join(work, a.Thread.Id)+".making") {
			_ = os.Truncate(filepath.Join(checkout, ".git", "worktrees", a.Thread.Id, cut), 0)
		}

		p, err := makeFolder(t.Context(), job)
		if err != nil {
			rt.Fatalf("the folder could not be made again: %v", err)
		}
		if p.restoreErr != "" {
			rt.Fatalf("the saved work did not come back: %s", p.restoreErr)
		}
		at, want := git(t, p.cwd, "log", "-1", "--format=%H %s"), integration+" merged"
		changes, wantChanges := git(t, p.cwd, "status", "--porcelain"), ""
		if moved {
			want, wantChanges = git(t, first, "rev-parse", "HEAD")+" done", "M README.md"
		}
		if at != want || changes != wantChanges {
			rt.Fatalf("the folder is at %q with %d changes (%.200q), want %q with %q", at, strings.Count(changes, "\n")+1, changes, want, wantChanges)
		}
		if branch := git(t, p.cwd, "symbolic-ref", "--short", "HEAD"); branch != "thread/"+a.Thread.Id {
			rt.Fatalf("the folder is on %q", branch)
		}

		write(t, filepath.Join(p.cwd, "since.txt"), "what the agent did since")
		if again, err := makeFolder(t.Context(), job); err != nil || again.cwd != p.cwd || read(t, filepath.Join(p.cwd, "since.txt")) != "what the agent did since" {
			rt.Fatalf("a later run did not go on in the folder: %v", err)
		}
		checkpoint.Discard(p.cwd) // a long run of this test fills the disk otherwise
	})
}
