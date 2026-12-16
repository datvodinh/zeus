package pushgate

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

const (
	oldID = "1111111111111111111111111111111111111111"
	newID = "2222222222222222222222222222222222222222"
)

// body is a receive-pack request: its commands, the first with caps, then a flush and pack.
func body(caps string, lines []string, pack string) []byte {
	var b bytes.Buffer
	for i, l := range lines {
		if i == 0 && caps != "" {
			l += "\x00" + caps
		}
		b.Write(line(l + "\n"))
	}
	b.WriteString("0000")
	b.WriteString(pack)
	return b.Bytes()
}

func TestReadCommandsStopsAtTheFlushAndKeepsWhatItRead(t *testing.T) {
	t.Parallel()
	in := body("report-status side-band-64k agent=git/2", []string{
		"shallow " + oldID,
		oldID + " " + newID + " refs/heads/thread/t1",
		newID + " " + zeroID + " refs/heads/old",
	}, "PACKdata")
	r := bufio.NewReader(bytes.NewReader(in))
	cmds, caps, read, err := readCommands(r)
	if err != nil {
		t.Fatal(err)
	}
	if len(cmds) != 2 || cmds[0].Ref != "refs/heads/thread/t1" || cmds[1].New != zeroID {
		t.Fatalf("commands %+v", cmds)
	}
	if strings.Join(caps, " ") != "report-status side-band-64k agent=git/2" {
		t.Fatalf("caps %v", caps)
	}
	rest := new(bytes.Buffer)
	_, _ = rest.ReadFrom(r)
	if string(read)+rest.String() != string(in) || rest.String() != "PACKdata" {
		t.Fatalf("read %q then %q", read, rest)
	}
}

func TestReadCommandsRefusesWhatIsNoPush(t *testing.T) {
	t.Parallel()
	cases := map[string][]byte{
		"signed":       body("report-status", []string{"push-cert", "certificate version 0.1"}, ""),
		"not a ref":    body("", []string{oldID + " " + newID + " main"}, ""),
		"short":        body("", []string{oldID + " " + newID}, ""),
		"ids differ":   body("", []string{oldID + " 22 refs/heads/a"}, ""),
		"not hex":      []byte("zzzz"),
		"too short":    []byte("0003"),
		"cut":          []byte("0040" + oldID),
		"no flush":     line(oldID + " " + newID + " refs/heads/a\n"),
		"empty stream": nil,
	}
	for name, in := range cases {
		if _, _, _, err := readCommands(bufio.NewReader(bytes.NewReader(in))); err == nil {
			t.Errorf("%s: read as a push", name)
		} else if name == "signed" && !errors.Is(err, errSigned) {
			t.Errorf("signed: %v", err)
		}
	}
}

// unband is what side-band 1 of a result carries.
func unband(t *testing.T, b []byte) []byte {
	t.Helper()
	var out, read bytes.Buffer
	r := bufio.NewReader(bytes.NewReader(b))
	for {
		payload, flush, err := pkt(r, &read)
		if err != nil {
			t.Fatal(err)
		}
		if flush {
			return out.Bytes()
		}
		if payload[0] != 1 {
			t.Fatalf("band %d", payload[0])
		}
		out.Write(payload[1:])
	}
}

func TestReportRefusesEveryCommandInTheFormAskedFor(t *testing.T) {
	t.Parallel()
	cmds := []command{{oldID, newID, "refs/heads/main"}, {oldID, newID, "refs/heads/thread/t1"}}
	why := func(c command) string { return "no " + c.Ref }
	plain := report([]string{"report-status"}, cmds, why)
	want := string(line("unpack ok\n")) + string(line("ng refs/heads/main no refs/heads/main\n")) +
		string(line("ng refs/heads/thread/t1 no refs/heads/thread/t1\n")) + "0000"
	if string(plain) != want {
		t.Fatalf("report-status %q, want %q", plain, want)
	}
	if got := unband(t, report([]string{"report-status", "side-band-64k"}, cmds, why)); string(got) != want {
		t.Fatalf("side band carries %q, want %q", got, want)
	}
}

func TestTheOlderSideBandKeepsEachPacketUnderAThousandBytes(t *testing.T) {
	t.Parallel()
	var cmds []command
	for i := range 40 {
		cmds = append(cmds, command{oldID, newID, fmt.Sprintf("refs/heads/thread/a-long-branch-name-%03d", i)})
	}
	why := func(command) string { return "pushes go only to thread/t1" }
	out := report([]string{"report-status", "side-band"}, cmds, why)
	r := bufio.NewReader(bytes.NewReader(out))
	var read bytes.Buffer
	for {
		payload, flush, err := pkt(r, &read)
		if err != nil {
			t.Fatal(err)
		}
		if flush {
			break
		}
		if len(payload)+4 > 1000 {
			t.Fatalf("a side-band packet of %d bytes", len(payload)+4)
		}
	}
	if got, want := unband(t, out), report([]string{"report-status"}, cmds, why); !bytes.Equal(got, want) {
		t.Fatalf("side band carries %q, want %q", got, want)
	}
}
