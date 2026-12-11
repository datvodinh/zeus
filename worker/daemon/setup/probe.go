package setup

import (
	"errors"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
)

// Probe reads Env on this computer. harnesses are the agent CLIs the daemon found.
func Probe(harnesses []string, installURL string) Env {
	return Env{
		OS: runtime.GOOS, Service: os.Getenv("DAEMON_SERVICE"), User: account(), Harnesses: harnesses, InstallURL: installURL,
		Linger: func() (bool, bool) { return linger("/run/systemd/system", "/var/lib/systemd/linger", account()) }, AutoLogin: autoLogin,
	}
}

func account() string {
	if u, err := user.Current(); err == nil {
		name := u.Username
		if i := strings.LastIndex(name, `\`); i >= 0 {
			name = name[i+1:]
		}
		return name
	}
	return os.Getenv("USER")
}

// linger is whether logind keeps name's services after logout: the file it keeps for that, on a computer booted
// with systemd. Without systemd it cannot be told, and it does not matter.
func linger(booted, dir, name string) (on, known bool) {
	if st, err := os.Stat(booted); err != nil || !st.IsDir() || name == "" {
		return false, false
	}
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil, true
}

func autoLogin() (on, known bool) {
	switch runtime.GOOS {
	case "darwin":
		return exitSays(exec.Command("defaults", "read", "/Library/Preferences/com.apple.loginwindow", "autoLoginUser"), func(string) bool { return true })
	case "windows":
		return exitSays(exec.Command("reg", "query", `HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon`, "/v", "AutoAdminLogon"),
			func(out string) bool { f := strings.Fields(out); return len(f) > 0 && f[len(f)-1] == "1" })
	}
	return false, false
}

// exitSays reads a setting with a command: a run that ends with an exit code says the setting is absent (off), one
// that cannot run says nothing.
func exitSays(cmd *exec.Cmd, on func(out string) bool) (bool, bool) {
	out, err := cmd.Output()
	var ee *exec.ExitError
	switch {
	case err == nil:
		return on(strings.TrimSpace(string(out))), true
	case errors.As(err, &ee):
		return false, true
	}
	return false, false
}
