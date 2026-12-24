package keeper

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/doors"
)

// A value of a connection is in no record and in no file of the box, whatever the program does with it. Who carries out
// a call gets it back.
func TestNoValueIsWrittenDown(t *testing.T) {
	t.Parallel()
	b, d := boxed(t)
	r := &rig{t: t, b: b, p: b.Stay + ".p1", daemon: d}
	given := doors.Given{Values: map[string]string{"TOKEN": "tok-0123456789", "ODD": "a \"quoted\" \\ <b>&\n\tand é"}}
	later := doors.Given{Values: map[string]string{"TOKEN": "tok-9876543210", "ODD": given.Values["ODD"]}}
	all := []string{given.Values["TOKEN"], given.Values["ODD"], later.Values["TOKEN"]}
	args, err := json.Marshal(map[string]any{"token": all[0], all[1]: []string{"x " + all[1]}})
	if err != nil {
		t.Fatal(err)
	}
	cwd := t.TempDir()
	r.start(r.p, &Opening{Cwd: cwd, Given: given, File: true})
	r.send(r.p, "turn:1", say("it is "+all[0]), say(all[1]), step{Do: "call", Text: "do", Args: args}, step{Do: "step", Text: "curl -H " + all[0]})
	c := r.call()
	if fi, err := os.Stat(b.Socket); err != nil || runtime.GOOS != "windows" && fi.Mode().Perm()&0o077 != 0 {
		t.Errorf("its socket is not ours alone: %v, %v", fi.Mode(), err)
	}
	if got := given.Unveil(c.Args, c.ID); !sameJSON(t, got, args) {
		t.Errorf("the tool gets %s", got)
	}
	r.reply(c.ID, agent.Answer{Text: "with " + all[1], Failed: true})
	ask := r.until("a question", func(rec *agent.Record) bool { return rec.Ask != "" }).Ask
	for r.questions[ask] == nil {
		r.next()
	}
	if got := r.questions[ask].Step.GetDetail(); got != "curl -H "+all[0] {
		t.Errorf("who decides reads %q", got)
	}
	r.reply(ask, agent.Answer{Text: "fine, " + all[0]})
	r.ended(1)
	r.l.Let(later)
	r.send(r.p, "turn:2", step{Do: "call", Text: "again"})
	r.reply(r.until("another call", func(rec *agent.Record) bool { return rec.Call != nil && rec.Call.ID != c.ID }).Call.ID, agent.Answer{Text: strings.Join(all, " ")})
	r.ended(2)
	r.send(r.p, "turn:3", step{Do: "die", Text: "refused: " + strings.Join(all, ", ")})
	if end := r.gone(r.p); !strings.HasPrefix(end.Err, "refused: [redacted TOKEN], [redacted ODD], [redacted TOKEN]") {
		t.Errorf("its end is %q", end.Err)
	}
	b.End()

	files := 0
	err = filepath.WalkDir(b.Dir(), func(path string, e os.DirEntry, err error) error {
		if err != nil || !e.Type().IsRegular() {
			return err
		}
		if fi, err := e.Info(); err != nil || runtime.GOOS != "windows" && fi.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s is not ours alone: %v, %v", e.Name(), fi.Mode(), err)
		}
		raw, err := os.ReadFile(path)
		files++
		for _, v := range all {
			quoted, _ := json.Marshal(v)
			for _, form := range []string{v, strings.Trim(string(quoted), `"`), "0123456789", "9876543210", `quoted\"`} {
				if strings.Contains(string(raw), form) {
					t.Errorf("%s has %q", e.Name(), form)
				}
			}
		}
		return err
	})
	if err != nil || files < 3 {
		t.Fatalf("%d files, %v", files, err)
	}
	if left, _ := filepath.Glob(filepath.Join(os.TempDir(), "a?-"+r.p+"*")); len(left) > 0 {
		t.Errorf("left beside the box: %q", left)
	}
	if got := r.String(); strings.Count(got, "[redacted") < 8 {
		t.Errorf("heard\n%s", got)
	}
}

func sameJSON(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatal(err)
	}
	ja, _ := json.Marshal(x)
	jb, _ := json.Marshal(y)
	return bytes.Equal(ja, jb)
}
