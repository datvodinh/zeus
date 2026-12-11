// Package setup is a computer's Finish setup list: what keeps its daemon from coming back after a reboot or a
// logout, or from running a coordinator, each in words a person reads and, where one exists, the command that fixes
// it. The daemon sends it to the broker; `daemon setup` prints it at the end of the install script.
package setup

import (
	"fmt"
	"io"
	"strings"

	pb "example.com/app/shared/gen/protocolv1"
)

// Env is what the list is worked out from. A probe that cannot tell leaves its item out.
type Env struct {
	// OS is darwin, linux or windows.
	OS string
	// Service is DAEMON_SERVICE: the manager that runs the daemon, or empty.
	Service string
	// User is the account the daemon runs as.
	User string
	// Linger and AutoLogin say whether it is on and whether that could be read.
	Linger, AutoLogin func() (on, known bool)
	// Harnesses are the agent CLIs found for this account.
	Harnesses []string
	// InstallURL is the broker's public address, for the service command; without it the broker fills the command in.
	InstallURL string
}

// List is what is left to finish, in the order a person would do it; empty when nothing is.
func List(e Env) []*pb.SetupItem {
	var out []*pb.SetupItem
	if e.Service == "" {
		how := "start it with your login"
		if e.OS == "linux" {
			how = "start it as a user service"
		}
		out = append(out, &pb.SetupItem{
			Key: "service", Title: "It won't come back after a reboot",
			Text: "Run this once on this computer to " + how + ":", Command: ServiceCommand(e.OS, e.InstallURL),
		})
	}
	if e.OS == "linux" && e.Linger != nil {
		if on, known := e.Linger(); known && !on {
			out = append(out, &pb.SetupItem{
				Key: "linger", Title: "It stops when you log out", Text: "Run this once on this computer; it needs sudo:",
				Command: "sudo loginctl enable-linger " + e.User,
			})
		}
	}
	if (e.OS == "darwin" || e.OS == "windows") && e.AutoLogin != nil {
		if on, known := e.AutoLogin(); known && !on {
			text := "Turn on automatic login: System Settings > Users & Groups > Automatically log in as. This needs an administrator, once."
			if e.OS == "windows" {
				text = "Turn on automatic sign-in for this account: Settings > Accounts > Sign-in options, or netplwiz. This needs an administrator, once."
			}
			out = append(out, &pb.SetupItem{Key: "autologin", Title: "It waits for a login after a reboot", Text: text})
		}
	}
	if len(e.Harnesses) == 0 {
		out = append(out, &pb.SetupItem{
			Key: "harness", Title: "It can't run a coordinator yet",
			Text: "Install Claude Code, Codex or another harness CLI for the account " + e.User + ".",
		})
	}
	return out
}

// ServiceCommand runs the install script again for the service alone; "" without the broker's address.
func ServiceCommand(osName, installURL string) string {
	u := strings.TrimRight(installURL, "/")
	switch {
	case u == "":
		return ""
	case osName == "windows":
		return "$env:INSTALL_SERVICE_ONLY=1; irm " + u + "/v1/install.ps1 | iex"
	default:
		return "curl -fsSL " + u + "/v1/install.sh | sh -s -- --service"
	}
}

// Print writes the list as the install script ends with it; nothing when it is empty.
func Print(w io.Writer, items []*pb.SetupItem) {
	if len(items) == 0 {
		return
	}
	_, _ = fmt.Fprintln(w, "\nFinish setup:")
	for _, it := range items {
		lines := wrap(it.Title+". "+it.Text, 64)
		_, _ = fmt.Fprintln(w, "  - "+lines[0])
		for _, l := range lines[1:] {
			_, _ = fmt.Fprintln(w, "    "+l)
		}
		if it.Command != "" {
			_, _ = fmt.Fprintln(w, "      "+it.Command)
		}
	}
}

// wrap breaks text into lines of at most width characters, at spaces.
func wrap(text string, width int) []string {
	var lines []string
	line := ""
	for word := range strings.FieldsSeq(text) {
		if line != "" && len(line)+1+len(word) > width {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += word
	}
	return append(lines, line)
}
