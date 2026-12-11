// Package userservice is what the install scripts write to run the daemon as the person's own service: a LaunchAgent,
// a systemd --user unit, a logon scheduled task; never root or admin. The paths and PATH are only known on the
// computer, so the scripts check them there before they write a file.
package userservice

import "strings"

// Label is the LaunchAgent's label; tools/rename gives it the product's bundle prefix.
const Label = "io.app.daemon"

// Unit is the systemd --user unit's name; Task the scheduled task's.
const (
	Unit = "daemon.service"
	Task = "daemon"
)

// Refused is what a script says when a value would break the file it writes.
const Refused = "The path of the daemon, PATH or the home folder holds a character a service file cannot hold"

// sh needs $os (darwin or linux). svc_stop stops a service only where its file is there, so a test's own home never
// reaches the person's launchd or systemd; svc_install fails when a value is refused or the manager will not start.
const sh = `svc_label={{LABEL}}
svc_plist="$HOME/Library/LaunchAgents/$svc_label.plist"
svc_unit="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user/{{UNIT}}"
svc_nl='
'
svc_ok() {
  case "$1" in *"$svc_nl"*|*'"'*|*'\'*|*'<'*|*'>'*|*'&'*|*'%'*|*'$'*) return 1 ;; esac
}
svc_kind() {
  if [ "${INSTALL_SERVICE:-}" = none ]; then echo none; return; fi
  if [ "$os" = darwin ] && command -v launchctl >/dev/null 2>&1; then echo launchd; return; fi
  if [ "$os" = linux ] && command -v systemctl >/dev/null 2>&1 && systemctl --user show-environment >/dev/null 2>&1; then echo systemd; return; fi
  echo none
}
svc_stop() {
  if [ -f "$svc_plist" ] && command -v launchctl >/dev/null 2>&1; then launchctl bootout "gui/$(id -u)/$svc_label" >/dev/null 2>&1 || true; fi
  if [ -f "$svc_unit" ] && command -v systemctl >/dev/null 2>&1; then systemctl --user stop {{UNIT}} >/dev/null 2>&1 || true; fi
  if command -v pkill >/dev/null 2>&1; then
    pkill -f "^$1 run" >/dev/null 2>&1 || true
    svc_i=0
    while [ "$svc_i" -lt 20 ] && pgrep -f "^$1 run" >/dev/null 2>&1; do sleep 0.5; svc_i=$((svc_i + 1)); done
  fi
}
svc_env() {
  for svc_v in XDG_CONFIG_HOME DAEMON_STATE_DIR; do
    eval "svc_x=\${$svc_v:-}"
    if [ -n "$svc_x" ]; then printf "$1" "$svc_v" "$svc_x"; fi
  done
}
svc_install() {
  for svc_x in "$2" "$PATH" "$HOME" "${XDG_CONFIG_HOME:-}" "${DAEMON_STATE_DIR:-}"; do
    if ! svc_ok "$svc_x"; then echo "{{REFUSED}}; it was not installed as a service" >&2; return 1; fi
  done
  case "$1" in
    launchd)
      mkdir -p "$HOME/Library/LaunchAgents" "$HOME/Library/Logs"
      cat >"$svc_plist" <<SVC
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>$svc_label</string>
  <key>ProgramArguments</key><array><string>$2</string><string>run</string></array>
  <key>EnvironmentVariables</key>
  <dict>
    <key>PATH</key><string>$PATH</string>
    <key>DAEMON_SERVICE</key><string>launchd</string>
$(svc_env '    <key>%s</key><string>%s</string>\n')  </dict>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>ThrottleInterval</key><integer>5</integer>
  <key>StandardOutPath</key><string>$HOME/Library/Logs/daemon.log</string>
  <key>StandardErrorPath</key><string>$HOME/Library/Logs/daemon.log</string>
</dict>
</plist>
SVC
      launchctl bootstrap "gui/$(id -u)" "$svc_plist"
      ;;
    systemd)
      mkdir -p "$(dirname "$svc_unit")"
      cat >"$svc_unit" <<SVC
[Unit]
Description=daemon

[Service]
ExecStart="$2" run
Restart=always
RestartSec=5
Environment="PATH=$PATH"
Environment=DAEMON_SERVICE=systemd
$(svc_env 'Environment="%s=%s"\n')
[Install]
WantedBy=default.target
SVC
      systemctl --user daemon-reload && systemctl --user enable {{UNIT}} >/dev/null 2>&1 && systemctl --user restart {{UNIT}}
      ;;
    *) return 1 ;;
  esac
}
svc_linger() {
  command -v loginctl >/dev/null 2>&1 && loginctl enable-linger "$(id -un)" >/dev/null 2>&1 || true
}
`

// Sh is the sh fragment with this broker's names in it.
func Sh() string {
	return strings.NewReplacer("{{LABEL}}", Label, "{{UNIT}}", Unit, "{{REFUSED}}", Refused).Replace(sh)
}
