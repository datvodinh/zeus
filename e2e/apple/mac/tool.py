"""The Mac pictures' tools: agent-desktop calls that never take the Mac from its owner, waiting, and the run's notes."""

import json
import os
import pathlib
import shutil
import subprocess
import sys
import time

from screen import screen

ROOT = pathlib.Path(__file__).resolve().parents[3]
STACK = os.environ.get("E2E_WEB_STACK", "")
APP = pathlib.Path(os.environ.get("MAC_APP", ""))
OUT = pathlib.Path(os.environ.get("MAC_PICTURES_OUT", "mac-pictures"))
# The only agent-desktop commands this run may use: reads, semantic ref actions and the window capture.
ALLOWED = {"version", "permissions", "list-windows", "find", "snapshot", "click", "set-value", "screenshot"}
# A Mac that GitHub lends for one run. Nobody sits at it, so a menu may stand in front there and keys may be typed.
HOSTED = os.environ.get("RUNNER_ENVIRONMENT") == "github-hosted"
ALLOWED |= {"type"} if HOSTED else set()
BARRED = {"--activate", "--request", "--guide"} | (set() if HOSTED else {"--headed"})
START = time.time()
notes = []
found = {}
look = ["dark"]


class Skip(Exception):
    """A board that could not be reached; the run goes on to the next one."""


def picture(board, i=0):
    """The picture's file name in the look being taken: dark keeps the plain name."""
    return f"M{board}{'' if look[0] == 'dark' else '-' + look[0]}{f'-{i + 1}' if i else ''}.png"


def note(line):
    line = f"{int(time.time() - START):4d}s {line}"
    print(line, flush=True)
    notes.append(line)


def desktop():
    if "path" not in found:
        found["path"] = shutil.which("agent-desktop") or next((str(s) for s in spots() if s.exists()), None)
    return found["path"] or sys.exit("agent-desktop is not installed on this Mac (npm install -g agent-desktop)")


def spots():
    home = pathlib.Path.home()
    folders = [pathlib.Path("/opt/homebrew/bin"), pathlib.Path("/usr/local/bin"), home / ".npm-global/bin", home / ".local/bin"]
    folders += sorted((home / ".local/share/mise/installs/node").glob("*/bin"), reverse=True)
    folders += sorted((home / ".nvm/versions/node").glob("*/bin"), reverse=True)
    return [f / "agent-desktop" for f in folders]


def ad(*args, check=True, timeout=120):
    """One agent-desktop call; returns its JSON envelope."""
    if args[0] not in ALLOWED or BARRED & set(args):
        raise RuntimeError(f"not allowed here: agent-desktop {' '.join(args)}")
    try:
        run = subprocess.run([desktop(), *args], capture_output=True, text=True, timeout=timeout)
        env = json.loads(run.stdout)
    except (ValueError, subprocess.TimeoutExpired) as e:
        env = {"ok": False, "error": {"code": "NO_ANSWER", "message": str(e)[:300]}}
    if check and not env.get("ok"):
        raise Skip(f"agent-desktop {' '.join(args[:4])}: {json.dumps(env.get('error'))[:500]}")
    return env


def permitted():
    """Accessibility and Screen Recording, read without prompting. Missing either, nothing is opened."""
    env = ad("permissions", check=False)
    data = env.get("data") or {}
    states = {k: (data.get(k) or {}).get("state") if isinstance(data.get(k), dict) else data.get(k) for k in ("accessibility", "screen_recording")}
    note(f"agent-desktop {(ad('version', check=False).get('data') or {}).get('version')}: {json.dumps(data or env.get('error'))[:400]}")
    return all(s == "granted" for s in states.values())


def until(what, seconds, check):
    end = time.time() + seconds
    while time.time() < end:
        got = check()
        if got:
            return got
        time.sleep(0.4)
    raise Skip(f"waited {seconds} s for {what}")


def board(name, step):
    """One board's steps: what cannot be reached is noted, and the others go on."""
    try:
        step()
    except Skip as e:
        note(f"skipped {name}: {e} ({screen()})")
    except Exception as e:  # noqa: BLE001 - one board's failure must not lose the others
        body = e.read()[:300] if hasattr(e, "read") else ""
        note(f"failed {name}: {type(e).__name__}: {e} {body}")
