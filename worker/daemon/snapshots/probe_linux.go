package snapshots

import (
	"context"
	"io"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/screensaver"
	"github.com/jezek/xgb/xproto"
)

// Quiet the X library from logging to stderr at each reading, which it does when there is no Xauthority.
var _ = func() bool { xgb.Logger = log.New(io.Discard, "", 0); return true }()

// envWhy is what the environment alone says against taking pictures: no X display, or a Wayland session, whose
// X11 root window shows only the windows of X11 programs and would be a misleading picture.
func envWhy(getenv func(string) string) string {
	wayland := getenv("XDG_SESSION_TYPE") == "wayland" || getenv("WAYLAND_DISPLAY") != ""
	switch {
	case wayland:
		return "wayland"
	case getenv("DISPLAY") == "":
		return "display"
	}
	return ""
}

// Support is why this computer cannot take pictures, as the daemon sees it at start, empty when it can.
func Support() string { return Can() }

// Can is Support now: the display must answer and have the screen saver extension, which says when someone last
// used it. Without that there is no telling an idle screen, so there are no pictures.
func Can() string {
	if why := envWhy(os.Getenv); why != "" {
		return why
	}
	c, err := xgb.NewConn()
	if err != nil {
		return "display"
	}
	defer c.Close()
	if screensaver.Init(c) != nil {
		return "platform"
	}
	return ""
}

// Read asks the X server how long ago the last input was and whether a screen saver or the session's lock is up.
func Read() (Reading, error) {
	c, err := xgb.NewConn()
	if err != nil {
		return Reading{}, err
	}
	defer c.Close()
	if err := screensaver.Init(c); err != nil {
		return Reading{}, err
	}
	root := xproto.Setup(c).DefaultScreen(c).Root
	info, err := screensaver.QueryInfo(c, xproto.Drawable(root)).Reply()
	if err != nil {
		return Reading{}, err
	}
	return Reading{
		SinceInput: time.Duration(info.MsSinceUserInput) * time.Millisecond,
		Locked:     info.State == screensaver.StateOn || sessionLocked(os.Getenv("XDG_SESSION_ID")),
	}, nil
}

// sessionLocked asks systemd-logind, which GNOME, KDE and the other desktops tell when they lock the screen. A daemon
// run as a service has no session id, so it asks for the user's graphical session. A computer without loginctl has
// only the screen saver's word.
func sessionLocked(id string) bool {
	if id == "" {
		id = loginctl("show-user", strconv.Itoa(os.Getuid()), "-p", "Display", "--value")
	}
	return id != "" && loginctl("show-session", id, "-p", "LockedHint", "--value") == "yes"
}

// loginctl is one answer of systemd-logind, empty when it gives none.
func loginctl(args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "loginctl", args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
