"""Throwaway: every page at the two narrowest shapes of the window, with the pane open and closed, then with the
sidebar put away, then sweeps with the pane open. The app must never end by itself."""

import subprocess
import time

from app import App
from tool import OUT, Skip, note

WIDTHS = (800, 1000)


def resize(broker):
    ends = 0
    for name, steps, more in (
        ("readme", readme, {}),
        ("chat", chat, {}),
        ("places", places, {}),
        ("hidden", hidden, {}),
        ("narrow", narrow, {"E2E_WINDOW": "800x520"}),
        ("sweeps", sweeps, {}),
        ("films", films, {}),
    ):
        ends += start(broker, name, steps, **more)
    note(f"RESIZE ended by itself {ends} times")


def start(broker, name, steps, **more):
    app = None
    try:
        with App(broker, E2E_DRIVE="1", E2E_LAYOUT_PROBE="1", **more) as app:
            keep = app.words
            try:
                steps(app)
            finally:
                said = keep.read_text(errors="replace") if keep.exists() else ""
                kept = [x for x in said.splitlines() if x.startswith(("DRIVE", "PROBE", "    ", "      ")) or "error" in x.lower()]
                (OUT / f"drive-{name}.txt").write_text("\n".join(kept)[:300000])
    except Skip as e:
        note(f"resize {name}: {e}")
    if app is None:
        return 0
    path = OUT / f"drive-{name}.txt"
    said = path.read_text() if path.exists() else ""
    most = max([int(line.split()[-1]) for line in said.splitlines() if line.startswith("PROBE most ")] or [0])
    ended = app.words.exists()
    note(f"resize {name}: most passes {most}, ended by itself {ended}")
    return int(ended)


def drive(app, ask, seconds=150):
    before = said(app, ask)
    app.click(f"drive-{ask}")
    app.until(f"the window to do {ask}", seconds, lambda: said(app, ask) > before)
    app.window = app.windows()[0]


def said(app, ask):
    return app.words.read_text(errors="replace").count(f"DRIVE did {ask},") if app.words.exists() else 0


def readme(app):
    app.click("side-inbox", seconds=60)
    app.click("inbox-row", "Billing web")
    app.shot("inbox", 3)


def billing(app):
    app.click("project-row", "Billing web", 60)
    app.see("question", 40)


def chat(app):
    billing(app)
    for wide in WIDTHS:
        drive(app, f"w{wide}")
        app.shot(f"Nchat-{wide}", 1)
        drive(app, "open")
        app.see("overview")
        app.shot(f"NchatPane-{wide}", 1)
        app.click("thread-card", "Prepare refunds")
        app.see("thread-feed")
        app.shot(f"Nthread-{wide}", 2)
        app.click("pane-back")
        app.click("overview-files")
        app.click("file-row", "refund-plan")
        app.see("file-viewer")
        app.shot(f"Nfile-{wide}", 2)
        app.click("pane-back")
        app.click("overview-threads")
        drive(app, "close")
        app.shot(f"NchatAfter-{wide}", 1)


def places(app):
    app.click("side-inbox", seconds=60)
    for wide in WIDTHS:
        drive(app, f"w{wide}")
        drive(app, "inbox")
        app.see("inbox-list")
        app.shot(f"Ninbox-{wide}", 1)
        drive(app, "agenda")
        app.shot(f"Nagenda-{wide}", 1)
        app.click("agenda-row", "Nightly backup")
        app.see("schedule-detail")
        app.shot(f"Nschedule-{wide}", 1)
        drive(app, "close")
        drive(app, "machines")
        app.click("machines-tab-machines")
        app.shot(f"Nmachines-{wide}", 1)
        app.click("machine-card", "mac-studio")
        app.see("machine-detail")
        app.shot(f"Nmachine-{wide}", 1)
        drive(app, "close")
        app.click("machines-tab-agents")
        app.shot(f"Nagents-{wide}", 1)
        app.click("agent-row", "Claude")
        app.shot(f"Nagent-{wide}", 2)
        drive(app, "close")


def hidden(app):
    billing(app)
    drive(app, "hide")
    app.shot("Nhidden-chat", 1)
    drive(app, "open")
    app.shot("Nhidden-pane", 1)
    drive(app, "close")
    for place in ("inbox", "agenda", "machines"):
        drive(app, place)
        app.shot(f"Nhidden-{place}", 1)
    drive(app, "show")
    app.shot("Nhidden-back", 1)


def narrow(app):
    """A window that opens narrow, as one restored from last time, and then opens its pane."""
    billing(app)
    app.shot("Nsmall", 1)
    drive(app, "open")
    app.see("overview")
    app.shot("NsmallPane", 1)
    app.click("thread-card", "Check the checkout screen")
    app.see("thread-feed")
    app.shot("NsmallThread", 2)


def sweeps(app):
    billing(app)
    app.click("open-threads")
    app.see("overview")
    app.click("thread-card", "Prepare refunds")
    app.see("thread-feed")
    for ask in ("sweep", "tall", "divider", "w1280", "pane", "side", "both", "show", "inbox", "sweep"):
        drive(app, ask)
    app.see("mac-window")


def films(app):
    app.click("project-row", "Billing web", 60)
    app.see("question", 40)
    drive(app, "w1280")
    film(app, "open", lambda: once(app), lambda: once(app), lambda: once(app))
    drive(app, "open")
    app.see("overview")
    film(app, "deeper", lambda: app.click("thread-card", "Prepare refunds"), lambda: app.click("pane-back"),
         lambda: app.click("overview-files"), lambda: app.click("file-row", "refund-plan"), lambda: app.click("pane-back"))
    film(app, "side", lambda: app.click("hide-sidebar"), lambda: app.click("show-sidebar"), lambda: drive(app, "side"))
    film(app, "sweep", lambda: drive(app, "sweep"), seconds=16)


def once(app):
    app.click("drive-once")


def film(app, name, *steps, seconds=14):
    at = (app.window.get("bounds") or {})
    where = ",".join(str(int(at.get(k, 0))) for k in ("x", "y", "width", "height"))
    path = OUT / f"film-{name}.mov"
    run = subprocess.Popen(["screencapture", "-v", f"-V{seconds}", "-x", f"-R{where}", str(path)], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    time.sleep(2.5)
    for step in steps:
        try:
            step()
        except Skip as e:
            note(f"film {name}: {e}")
        time.sleep(1.2)
    try:
        out, _ = run.communicate(timeout=seconds + 20)
    except subprocess.TimeoutExpired:
        run.kill()
        out = "killed"
    note(f"film {name}: {path.stat().st_size if path.exists() else 'none'} {(out or '').strip()[:200]}")
