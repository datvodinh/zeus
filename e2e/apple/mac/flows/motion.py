"""Throwaway: the pane, the pages in it and the sidebar, filmed in slow motion with the springs on (GitHub's Macs have
Reduce Motion), and real mouse clicks on the pane's bar after a page in it was closed."""

import subprocess
import time

from app import App
from tool import OUT, Skip, note


def motion(broker):
    start(broker, "hits", hits)
    start(broker, "asis", asis, E2E_SLOW="6")
    start(broker, "slow", slow, E2E_SLOW="6", E2E_ROW="1")
    start(broker, "real", real, E2E_ROW="1")


def start(broker, name, steps, **more):
    app = None
    try:
        with App(broker, E2E_DRIVE="1", **more) as app:
            keep = app.words
            try:
                steps(app)
            finally:
                said = keep.read_text(errors="replace") if keep.exists() else ""
                kept = [x for x in said.splitlines() if x.startswith("DRIVE") or "error" in x.lower()]
                (OUT / f"motion-{name}.txt").write_text("\n".join(kept)[:300000])
    except Skip as e:
        note(f"motion {name}: {e}")
    if app is not None:
        note(f"motion {name}: ended by itself {app.words.exists()}")


def said(app, ask):
    return app.words.read_text(errors="replace").count(f"DRIVE did {ask},") if app.words.exists() else 0


def drive(app, ask, seconds=60):
    before = said(app, ask)
    app.click(f"drive-{ask}")
    app.until(f"the window to do {ask}", seconds, lambda: said(app, ask) > before)
    app.window = app.windows()[0]


def billing(app):
    app.click("project-row", "Billing web", 60)
    app.see("question", 40)
    drive(app, "w1280")


def hits(app):
    billing(app)
    drive(app, "hit-open-threads")
    time.sleep(1)
    for id in ("overview-files", "overview-schedules", "overview-threads", "new-thread", "pane-back", "new-thread", "pane-back",
               "thread-card", "pane-back", "overview-files", "file-row", "pane-back", "overview-schedules", "overview-threads", "new-thread",
               "pane-back", "open-threads"):
        try:
            drive(app, f"hit-{id}")
        except Skip as e:
            note(f"hit {id}: {e}")
    app.shot("hits", 1)


def asis(app):
    billing(app)
    film(app, "asis-open", lambda: app.click("drive-once"), lambda: app.click("drive-once"), wait=3.4, seconds=12)


def slow(app):
    billing(app)
    film(app, "slow-open", lambda: app.click("drive-once"), lambda: app.click("drive-once"), lambda: app.click("drive-once"), wait=3.4, seconds=15)
    drive(app, "open")
    app.see("overview")
    film(app, "slow-deeper", lambda: app.click("thread-card", "Prepare refunds"), lambda: app.click("pane-back"), wait=3.4, seconds=12)
    app.click("overview-files")
    app.see("file-row")
    film(app, "slow-wide", lambda: app.click("file-row", "refund-plan"), lambda: app.click("pane-back"), wait=4, seconds=13)
    film(app, "slow-side", lambda: app.click("hide-sidebar"), lambda: app.click("show-sidebar"), wait=3.4, seconds=12)


def real(app):
    billing(app)
    film(app, "real-open", *[lambda: app.click("drive-once")] * 5, wait=1.4, seconds=14)


def film(app, name, *steps, wait, seconds):
    at = app.window.get("bounds") or {}
    where = ",".join(str(int(at.get(k, 0))) for k in ("x", "y", "width", "height"))
    path = OUT / f"film-{name}.mov"
    run = subprocess.Popen(["screencapture", "-v", f"-V{seconds}", "-x", f"-R{where}", str(path)], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    time.sleep(2.5)
    for step in steps:
        try:
            step()
        except Skip as e:
            note(f"film {name}: {e}")
        time.sleep(wait)
    try:
        out, _ = run.communicate(timeout=seconds + 20)
    except subprocess.TimeoutExpired:
        run.kill()
        out = "killed"
    note(f"film {name}: {path.stat().st_size if path.exists() else 'none'} {(out or '').strip()[:200]}")
