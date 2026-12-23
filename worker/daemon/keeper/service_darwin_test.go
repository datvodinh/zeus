package keeper

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"example.com/app/shared/common/ids"
)

// launchd ends what is in the process group of a service that it stops. The keeper has a session of its own.
func TestItOutlivesTheService(t *testing.T) {
	t.Parallel()
	root, dir, label := shortDir(t), traced(t), "app-test-"+ids.New("u")
	plist := filepath.Join(t.TempDir(), label+".plist")
	if err := os.WriteFile(plist, fmt.Appendf(nil, `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>%s</string>
  <key>ProgramArguments</key><array><string>%s</string><string>daemon</string><string>%s</string><string>%s</string></array>
  <key>RunAtLoad</key><true/>
</dict>
</plist>`, label, os.Args[0], root, dir), 0o600); err != nil {
		t.Fatal(err)
	}
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	if out, err := exec.Command("launchctl", "bootstrap", domain, plist).CombinedOutput(); err != nil {
		t.Skipf("nobody is signed in here: %v %s", err, out)
	}
	stop := func() ([]byte, error) {
		return exec.Command("launchctl", "bootout", domain+"/"+label).CombinedOutput()
	}
	t.Cleanup(func() { _, _ = stop() })
	soon(t, "the call of the program", func() bool { return stat(dir, "called") == nil })
	if out, err := stop(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	goesOn(t, root, dir)
}
