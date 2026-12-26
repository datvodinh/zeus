package doors

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"maps"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
	"pgregory.net/rapid"

	"example.com/app/shared/common/ids"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/runenv"
)

func privateKey(t *testing.T) string {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(block))
}

// served is the names of the keys that an SSH agent at sock has.
func served(t *testing.T, sock string) []string {
	t.Helper()
	c, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	keys, err := agent.NewClient(c).List()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, k := range keys {
		names = append(names, k.Comment)
	}
	return names
}

func TestAPrivateKeyIsServedAndNeverGivenAsAValue(t *testing.T) {
	t.Parallel()
	first, later := privateKey(t), privateKey(t)
	given := Given{Values: map[string]string{"DEPLOY_KEY": first, "DEPLOY_HOST": "shop.example"}}
	if values, keys := given.Names(); !slices.Equal(values, []string{"DEPLOY_HOST"}) || !slices.Equal(keys, []string{"DEPLOY_KEY"}) {
		t.Errorf("Names = %v, %v", values, keys)
	}
	for _, file := range []bool{true, false} {
		d := open(t, Config{Behind: &behind{}, File: file, Given: given})
		env := d.Env()
		if _, has := env["DEPLOY_KEY"]; has || (env["DEPLOY_HOST"] == "") != file {
			t.Errorf("with a file (%v) the environment is %v", file, env)
		}
		if got := served(t, env["SSH_AUTH_SOCK"]); !slices.Equal(got, []string{"DEPLOY_KEY"}) {
			t.Errorf("the agent has %v", got)
		}
	}

	// A program that started without a key has no agent in its environment: what it runs finds it in the file.
	d := open(t, Config{Behind: &behind{}, File: true, Given: Given{Values: map[string]string{"DEPLOY_HOST": "shop.example"}}})
	if err := d.Let(Given{Values: map[string]string{"DEPLOY_HOST": "shop.example", "LATER_KEY": later}}); err != nil {
		t.Fatal(err)
	}
	file, err := runenv.ReadFile(d.File())
	if err != nil || !slices.Equal(slices.Sorted(maps.Keys(file)), []string{"DEPLOY_HOST", "SSH_AUTH_SOCK"}) {
		t.Fatalf("the file has %v (%v)", file, err)
	}
	if got := served(t, file["SSH_AUTH_SOCK"]); !slices.Equal(got, []string{"LATER_KEY"}) {
		t.Errorf("the agent has %v", got)
	}
}

func TestHideReachesEveryTextOfAMessage(t *testing.T) {
	t.Parallel()
	d := open(t, Config{Behind: &behind{}, File: true, Given: Given{Values: map[string]string{"TOKEN": "tok-0123456789", "SHORT": "abc"}}})
	ev := &pb.StreamEvent{Id: "e1", Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{
		Status: "completed", Tool: &pb.ToolInfo{Title: "curl -H tok-0123456789", Native: "Bash abc"},
	}}}
	d.Hide(ev)
	if s := ev.String(); strings.Contains(s, "tok-0123456789") || ev.GetToolCall().GetTool().GetTitle() != "curl -H [redacted TOKEN]" || ev.GetToolCall().GetTool().GetNative() != "Bash abc" {
		t.Errorf("hidden: %s", s)
	}
	if err := d.Let(Given{Values: map[string]string{"TOKEN": "tok-9876543210"}}); err != nil {
		t.Fatal(err)
	}
	if got := d.Hidden("a tok-0123456789 b tok-9876543210"); got != "a [redacted TOKEN] b [redacted TOKEN]" {
		t.Errorf("Hidden = %q", got)
	}
}

// Bug: the file of values went when a run's first lease ended, also when a later one had been given since. Property:
// whatever leases come, and when, the file has the last one's values until that one ends, and nobody finds it after.
func TestTheFileLastsAsLongAsTheLastLease(t *testing.T) {
	t.Parallel()
	type lease struct{ after, lasts, reads int }
	rapid.Check(t, func(rt *rapid.T) {
		leases := rapid.SliceOfN(rapid.Custom(func(t *rapid.T) lease {
			return lease{
				rapid.IntRange(0, 40).Draw(t, "seconds after the one before"), rapid.IntRange(0, 40).Draw(t, "seconds it lasts"),
				rapid.IntRange(0, 200).Draw(t, "milliseconds that a command reads the file as it ends"),
			}
		}), 1, 6).Draw(rt, "leases")
		wrong := ""
		synctest.Test(t, func(*testing.T) {
			d := &Doors{c: Config{ID: ids.New("t"), File: true}}
			defer d.Close()
			want, ends := "", time.Now()
			pass := func(seconds int) {
				for range seconds {
					time.Sleep(500 * time.Millisecond)
					if file, err := runenv.ReadFile(d.File()); wrong == "" && (err != nil || file["LEASE"] != want && time.Now().Before(ends) || len(file) > 0 && !time.Now().Before(ends)) {
						wrong = fmt.Sprintf("the file has %v, the last lease is %q and ends in %v (%v)", file, want, time.Until(ends), err)
					}
					time.Sleep(500 * time.Millisecond)
				}
			}
			for i, l := range leases {
				pass(l.after)
				want, ends = strconv.Itoa(i), time.Now().Add(time.Duration(l.lasts)*time.Second+250*time.Millisecond)
				if err := d.Let(Given{Values: map[string]string{"LEASE": want}, Until: ends}); err != nil {
					wrong = err.Error()
				}
				time.AfterFunc(time.Until(ends)-time.Millisecond, func() {
					if f, err := os.Open(d.File()); err == nil {
						time.Sleep(time.Duration(l.reads) * time.Millisecond)
						_ = f.Close()
					}
				})
			}
			pass(50)
		})
		if wrong != "" {
			rt.Fatal(wrong)
		}
	})
}
