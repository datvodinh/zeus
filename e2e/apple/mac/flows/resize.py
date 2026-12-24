"""Throwaway: the window goes from narrow to wide and back with the pane open, both columns move, and the pane slides.
Every start says the most constraint passes of one turn; the app must never end by itself."""

import subprocess
import time

from app import App
from tool import OUT, Skip, note

WIDTHS = (800, 900, 1000, 1100, 1280, 1500)


def resize(broker):
    ends = 0
    for name, steps, more in (
        ("thread", thread, {}),
        ("machine", machine, {}),
        ("schedule", schedule, {}),
        ("file", file, {}),
        ("inbox", inbox, {}),
        ("narrow", narrow, {"E2E_WINDOW": "800x520"}),
        ("films", films, {}),
    ):
        ends += start(broker, name, steps, **more)
    note(f"RESIZE ended by itself {ends} times")
    icon()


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


def drive(app, ask, seconds=40):
    before = said(app, ask)
    app.click(f"drive-{ask}")
    app.until(f"the window to do {ask}", seconds, lambda: said(app, ask) > before)
    app.window = app.windows()[0]


def said(app, ask):
    return app.words.read_text(errors="replace").count(f"DRIVE did {ask},") if app.words.exists() else 0


def widths(app, board, all_=WIDTHS):
    for wide in all_:
        drive(app, f"w{wide}")
        app.shot(f"R{board}-{wide}", 1)


def stress(app):
    for ask in ("w1280", "sweep", "tall", "divider", "w1280", "pane", "side", "both"):
        drive(app, ask)
    app.see("mac-window")


def thread(app):
    app.click("project-row", "Billing web", 60)
    app.see("question", 40)
    drive(app, "w800")
    app.shot("Rchat-800", 1)
    drive(app, "w1280")
    app.click("open-threads")
    app.see("overview")
    app.click("thread-card", "Prepare refunds")
    app.see("thread-feed")
    stress(app)
    widths(app, "thread")


def machine(app):
    app.click("side-machines", seconds=60)
    app.click("machines-tab-machines")
    app.see("machine-card")
    drive(app, "w800")
    app.shot("Rmachines-800", 1)
    drive(app, "w1280")
    app.click("machine-card", "mac-studio")
    app.see("machine-detail")
    stress(app)
    widths(app, "machine", (800, 1000, 1280))


def schedule(app):
    app.click("side-schedules", seconds=60)
    app.click("agenda-row", "Nightly backup")
    app.see("schedule-detail")
    stress(app)
    widths(app, "schedule", (800, 1000, 1280))


def file(app):
    app.click("project-row", "Billing web", 60)
    app.see("question", 40)
    app.click("open-threads")
    app.see("overview")
    app.click("overview-files")
    app.click("file-row", "refund-plan")
    app.see("file-viewer")
    stress(app)
    widths(app, "file", (800, 1000, 1280, 1500))


def inbox(app):
    app.click("side-inbox", seconds=60)
    app.see("inbox-list")
    for ask in ("w1280", "sweep", "tall", "divider", "side"):
        drive(app, ask)
    widths(app, "inbox", (800, 1000, 1280))


def narrow(app):
    """A window that opens narrow, as one restored from last time, and then opens its pane."""
    app.click("project-row", "Billing web", 60)
    app.see("question", 40)
    app.shot("Rsmall", 1)
    app.click("open-threads")
    app.see("overview")
    app.shot("RsmallPane", 2)
    app.click("thread-card", "Check the checkout screen")
    app.see("thread-feed")
    app.shot("RsmallThread", 2)
    for ask in ("sweep", "pane", "both"):
        drive(app, ask)


def films(app):
    app.click("project-row", "Billing web", 60)
    app.see("question", 40)
    drive(app, "w1280")
    film(app, "open", lambda: once(app), lambda: once(app), lambda: once(app))
    app.click("open-threads")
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


def icon():
    """The app's icon as this Mac draws it, from the system."""
    from tool import APP
    script = f"""
    ObjC.import('AppKit');
    const icon = $.NSWorkspace.sharedWorkspace.iconForFile('{APP}');
    icon.setSize($.NSMakeSize(256, 256));
    const rep = $.NSBitmapImageRep.imageRepWithData(icon.TIFFRepresentation);
    rep.representationUsingTypeProperties($.NSBitmapImageFileTypePNG, $()).writeToFileAtomically('{OUT / "Ricon.png"}', true);
    """
    run = subprocess.run(["osascript", "-l", "JavaScript", "-e", script], capture_output=True, text=True, check=False)
    note(f"icon: {(run.stdout + run.stderr).strip()[:200]}")
