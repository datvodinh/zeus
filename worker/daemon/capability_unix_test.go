//go:build !windows

package daemon

import (
	"context"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common/capability"
	pb "example.com/app/shared/gen/protocolv1"
)

// These run /bin/sh, which a Windows computer does not have.

func shell(script string, more ...string) []string {
	return append([]string{"/bin/sh", "-c", script, "sh"}, more...)
}

func TestACommandsRowsAreItsLinesWithTheArgumentsFilledIn(t *testing.T) {
	t.Parallel()
	d := &Daemon{log: quiet, cfg: Config{Commands: []Command{{
		Name: "greet", Run: shell(`echo "hello $1"; echo "n=$2"; pwd; echo "tz=$TZ"`, "{{who}}", "{{n}}"),
		Args: []Arg{{Name: "who", Type: "string", Pattern: "[a-z ;$()]+"}, {Name: "n", Type: "int"}},
	}}}}
	res := d.runCommand(t.Context(), &pb.CapabilityRun{Command: "greet", Args: map[string]string{"who": "ada; $(id)", "n": "7"}})
	if res.Exit != 0 || res.Error != "" || res.Truncated || len(res.Rows) != 4 {
		t.Fatalf("result %v", res)
	}
	// An argument is one word of the program's arguments: nothing in it is run.
	if res.Rows[0] != "hello ada; $(id)" || res.Rows[1] != "n=7" || res.Rows[3] != "tz=UTC" {
		t.Fatalf("rows %q", res.Rows)
	}
}

func TestACommandSeesOnlyItsOwnSecretsAndTheyAreRedactedFromWhatItSays(t *testing.T) {
	t.Setenv("CAPABILITY_TEST_TOKEN", "tok-12345")
	t.Setenv("CAPABILITY_TEST_OTHER", "other-67890")
	t.Setenv("CAPABILITY_TEST_PIN", "abc")
	d := &Daemon{log: quiet, cfg: Config{Commands: []Command{
		{Name: "leak", Run: shell(`echo "token=$CAPABILITY_TEST_TOKEN other=[$CAPABILITY_TEST_OTHER] pin=$CAPABILITY_TEST_PIN"; echo "failed with $CAPABILITY_TEST_TOKEN" >&2; exit 3`), Secrets: []string{"CAPABILITY_TEST_TOKEN", "CAPABILITY_TEST_PIN"}},
	}}}
	res := d.runCommand(t.Context(), &pb.CapabilityRun{Command: "leak"})
	// A secret shorter than four characters is too short to tell from ordinary text, so it is left as it is.
	if len(res.Rows) != 1 || res.Rows[0] != "token=[redacted] other=[] pin=abc" {
		t.Fatalf("rows %q", res.Rows)
	}
	if res.Exit != 3 || res.Error != "failed with [redacted]" {
		t.Fatalf("exit %d, error %q", res.Exit, res.Error)
	}
}

func TestAFailedCommandAnswersWithItsExitCodeAndTheLastLineItSaid(t *testing.T) {
	t.Parallel()
	d := &Daemon{log: quiet, cfg: Config{Commands: []Command{
		{Name: "loud", Run: shell(`echo row; echo "first" >&2; echo "the database is away" >&2; exit 2`)},
		{Name: "silent", Run: shell(`exit 4`)},
	}}}
	res := d.runCommand(t.Context(), &pb.CapabilityRun{Command: "loud"})
	if res.Exit != 2 || res.Error != "the database is away" || len(res.Rows) != 1 {
		t.Fatalf("result %v", res)
	}
	res = d.runCommand(t.Context(), &pb.CapabilityRun{Command: "silent"})
	if res.Exit != 4 || res.Error != "silent ended with exit code 4" {
		t.Fatalf("result %v", res)
	}
}

func TestACommandsRowsStopAtItsMostAndAtTheMostOutput(t *testing.T) {
	t.Parallel()
	d := &Daemon{log: quiet, cfg: Config{Commands: []Command{
		{Name: "many", Run: shell(`i=0; while [ $i -lt 50 ]; do echo "row $i"; i=$((i+1)); done`), MaxRows: 3},
		{Name: "exact", Run: shell(`echo a; echo b; echo c`), MaxRows: 3},
		{Name: "wide", Run: shell(`head -c 300000 /dev/zero | tr '\0' 'x'; echo`), MaxRows: 1000},
		{Name: "long", Run: shell(`i=0; while [ $i -lt 400 ]; do head -c 999 /dev/zero | tr '\0' 'y'; echo; i=$((i+1)); done`), MaxRows: 1000},
	}}}
	res := d.runCommand(t.Context(), &pb.CapabilityRun{Command: "many"})
	if !res.Truncated || len(res.Rows) != 3 || res.Rows[2] != "row 2" || res.Exit != 0 {
		t.Fatalf("many: %d rows, truncated %v, exit %d %q", len(res.Rows), res.Truncated, res.Exit, res.Error)
	}
	if res := d.runCommand(t.Context(), &pb.CapabilityRun{Command: "exact"}); res.Truncated || len(res.Rows) != 3 {
		t.Fatalf("exact: %d rows, truncated %v", len(res.Rows), res.Truncated)
	}
	if res := d.runCommand(t.Context(), &pb.CapabilityRun{Command: "wide"}); !res.Truncated || len(res.Rows) != 0 {
		t.Fatalf("wide: %d rows, truncated %v", len(res.Rows), res.Truncated)
	}
	res = d.runCommand(t.Context(), &pb.CapabilityRun{Command: "long"})
	size := 0
	for _, r := range res.Rows {
		size += len(r) + 1
	}
	if !res.Truncated || size > capability.MaxOutput || len(res.Rows) < 200 {
		t.Fatalf("long: %d rows of %d bytes, truncated %v", len(res.Rows), size, res.Truncated)
	}
}

func TestACommandThatTakesTooLongIsStoppedWithEverythingItStarted(t *testing.T) {
	t.Parallel()
	d := &Daemon{log: quiet, cfg: Config{Commands: []Command{{Name: "slow", Run: shell(`echo started; sleep 60 & wait`), TimeoutS: 1}}}}
	began := time.Now()
	res := d.runCommand(t.Context(), &pb.CapabilityRun{Command: "slow"})
	if res.Exit != -1 || !strings.Contains(res.Error, "slow took longer than 1s") {
		t.Fatalf("result %v", res)
	}
	if took := time.Since(began); took > 20*time.Second {
		t.Fatalf("the call came back after %s", took)
	}
}

func TestACallWhoseCallerGaveUpIsStoppedToo(t *testing.T) {
	t.Parallel()
	d := &Daemon{log: quiet, cfg: Config{Commands: []Command{{Name: "slow", Run: shell(`sleep 60`)}}}}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan *pb.CapabilityResult, 1)
	go func() { done <- d.runCommand(ctx, &pb.CapabilityRun{Command: "slow"}) }()
	cancel()
	res := within(t, done, "answer after the caller gave up")
	if strings.Contains(res.Error, "took longer") {
		t.Fatalf("a call that was given up says it timed out: %q", res.Error)
	}
}

func TestACallsAnswerGoesBackToTheBrokerUnderTheCallsID(t *testing.T) {
	t.Parallel()
	got := make(chan *pb.CapabilityResult, 1)
	d := paired(t, Config{Commands: []Command{{Name: "one", Run: shell(`echo 1`)}}})
	d.Connected(socket(t, func(_ context.Context, req *pb.Request) (*pb.Response, error) {
		got <- req.GetCapabilityResult()
		return nil, nil
	}))
	d.capabilityRun(t.Context(), &pb.CapabilityRun{Call: "call_9", Command: "one"})
	if res := within(t, got, "capability result"); res.Call != "call_9" || len(res.Rows) != 1 || res.Rows[0] != "1" {
		t.Fatalf("result %v", res)
	}
}
