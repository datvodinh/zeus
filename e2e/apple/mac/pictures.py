#!/usr/bin/env python3
"""Pictures of the Mac app's windows for design review, without taking the Mac from its owner.

The app is started in the background (`open -g`) against brokers from the e2e/go web stack, driven only through the
accessibility tree with `agent-desktop` ref actions, and its windows are captured where they sit. Nothing here brings
the app forward, moves the pointer or sends a key: no `--headed`, no `--activate`, no `press`. Only on a Mac that GitHub
lends for the run a menu and a browser are opened, `--headed` (flows/runner.py), and the screen is filmed
(flows/films.py). XCUITest is never used on this Mac (docs/engineering/ci.md, The Mac app's pictures).

Every board is taken in dark, then in light (`M<board>-light.png`).

Environment: E2E_WEB_STACK (the stack's control address), MAC_APP (the built App.app), MAC_PICTURES_OUT (a folder for
the PNGs and notes), MAC_PICTURES_ONLY (the flows to run, all when empty). On a Mac that belongs to someone only
pictures of this app's own windows are written, no recordings of the screen. `--check` only reads whether agent-desktop
may read and capture (it never prompts) and opens nothing.
"""

import os
import subprocess
import sys

from broker import Broker, world
from flows.bars import bars
from flows.change import change
from flows.chats import chats
from flows.desk import desk
from flows.films import films
from flows.folds import folds
from flows.first import first
from flows.machines import machines
from flows.menubar import menubar
from flows.places import places
from flows.runner import runner
from flows.settings import settings
from flows.windows import windows
from screen import screen
from tool import APP, OUT, STACK, board, look, note, notes, permitted

FLOWS = {"desk": desk, "places": places, "machines": machines, "windows": windows, "settings": settings, "menubar": menubar,
         "runner": runner, "films": films, "folds": folds, "chats": chats, "bars": bars}


def walk(asked):
    broker = Broker()
    try:
        world(broker)
        for look[0] in ("dark", "light"):
            for name, flow in FLOWS.items():
                if name in asked:
                    board(f"{name} ({look[0]})", lambda flow=flow: flow(broker))
    finally:
        broker.stop()


def main():
    if not permitted():
        print("Accessibility or Screen Recording is not granted to this process: nothing was opened.")
        return 3
    if "--check" in sys.argv:
        return 0
    OUT.mkdir(parents=True, exist_ok=True)
    try:
        # What the system draws depends on these: the macOS version and the Reduce Transparency setting (read only).
        for what in (["sw_vers", "-productVersion"], ["defaults", "read", "com.apple.universalaccess", "reduceTransparency"]):
            got = subprocess.run(what, capture_output=True, text=True, check=False)
            note(f"{' '.join(what[:2])}: {(got.stdout or got.stderr).strip()[:120]}")
        note(screen())
        if not STACK or not APP.is_dir():
            sys.exit("E2E_WEB_STACK and MAC_APP are required")
        # A leftover instance of this same test build, never another app.
        subprocess.run(["pkill", "-f", f"{APP}/Contents/MacOS/"], check=False)
        asked = os.environ.get("MAC_PICTURES_ONLY", "").split() or ["first", *FLOWS]
        if set(asked) & set(FLOWS):
            board("the workspace", lambda: walk(asked))
        if "change" in asked:
            board("change", change)
        if "first" in asked:
            for look[0] in ("dark", "light"):
                board(f"first ({look[0]})", first)
        return 0 if any(OUT.glob("M*.png")) or any(OUT.glob("F*.mov")) else 1
    finally:
        (OUT / "notes.txt").write_text("\n".join(notes) + "\n")


if __name__ == "__main__":
    sys.exit(main())
