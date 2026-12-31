#!/usr/bin/env bash
# Has this computer run the daily tests (docs/engineering/ci.md, The daily run) with a systemd timer of your user, in a
# checkout of its own. install.sh [HH:MM] | --remove
set -euo pipefail
root="$(cd "$(dirname "$0")/../.." && pwd)"
units="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user"
folder="${XDG_DATA_HOME:-$HOME/.local/share}/app-daily"
if [ "${1:-}" = --remove ]; then
  systemctl --user disable --now app-daily.timer
  rm -f "$units/app-daily.service" "$units/app-daily.timer"
  systemctl --user daemon-reload
  echo "Removed. Its checkout stays: git worktree remove $folder"
  exit 0
fi
at="${1:-01:30}"
[[ "$at" =~ ^([01][0-9]|2[0-3]):[0-5][0-9]$ ]] || { echo "$at is no time of day, such as 01:30" >&2 && exit 2; }
# systemd looks for a program only where the system keeps its own.
mise="$(command -v mise)"
git -C "$root" fetch -q origin main
[ -e "$folder/.git" ] || git -C "$root" worktree add -q --detach "$folder" origin/main
mise trust -q "$folder/mise.toml"
mkdir -p "$units"
cat > "$units/app-daily.service" << UNIT
[Unit]
Description=The daily end-to-end tests of main (docs/engineering/ci.md)

[Service]
Type=oneshot
WorkingDirectory=$folder
Environment="PATH=$PATH"
ExecStartPre=git fetch -q origin main
ExecStartPre=git checkout -q --detach origin/main
ExecStartPre=$mise install -q
ExecStart=$mise run daily
TimeoutStartSec=12h
Nice=19
CPUWeight=20
IOWeight=20
UNIT
cat > "$units/app-daily.timer" << UNIT
[Unit]
Description=Every night at $at

[Timer]
OnCalendar=*-*-* $at:00

[Install]
WantedBy=timers.target
UNIT
systemctl --user daemon-reload
systemctl --user enable -q --now app-daily.timer
systemctl --user list-timers app-daily.timer --no-pager
