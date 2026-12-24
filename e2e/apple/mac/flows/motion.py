"""Throwaway, on GitHub's Mac only: the panel, its pages and the sidebar on film, in slow motion and at their own
speed; the window in front, as a person has it; and a real pointer, which nothing else here has."""

import subprocess
import time

from app import App, boards
from flows import desk, machines, places
from tool import OUT, Skip, ad, note


def motion(broker):
    for kind in (5, 6, 7, 9):
        start(broker, f"k{kind}", lambda app, kind=kind: opening(app, kind), E2E_SLOW="6", E2E_PANE=str(kind))
    for kind in (5, 6, 7, 9):
        start(broker, f"long{kind}", lambda app, kind=kind: longer(app, kind), E2E_PANE=str(kind))
    for kind in (5, 7, 9):
        start(broker, f"wide{kind}", lambda app, kind=kind: slow(app, kind), E2E_SLOW="6", E2E_PANE=str(kind))
    model(broker)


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


def slow(app, kind):
    desk.billing(app)
    if not app.matches("overview"):
        app.click("open-threads")
    app.see("overview")
    app.click("overview-files")
    app.see("file-row")
    film(app, f"wide{kind}", lambda: app.click("file-row", "refund-plan"), lambda: app.click("pane-back"), wait=4, seconds=13)


def longer(app, kind):
    desk.billing(app)
    once = lambda: app.click("drive-once")
    film(app, f"long{kind}", once, once, once, wait=6, seconds=22)


def model(broker):
    with App(broker) as app:
        front(app)
        desk.billing(app)
        app.click("question-fold")
        mouse("click", *point(app, "model-capsule"))
        app.held("model-list")
        app.shot("modelMouse", 2)


def opening(app, kind):
    desk.billing(app)
    once = lambda: app.click("drive-once")
    film(app, f"k{kind}", once, once, wait=3.4, seconds=11)


def real(app, kind):
    desk.billing(app)
    film(app, f"real{kind}", *[lambda: app.click("drive-once")] * 5, wait=1.4, seconds=14)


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


def front(app):
    ask = f'tell application "System Events" to set frontmost of (first process whose unix id is {app.pid}) to true'
    run = subprocess.run(["osascript", "-e", ask], capture_output=True, text=True, check=False)
    note(f"in front: {run.returncode} {(run.stdout + run.stderr).strip()[:200]}")
    time.sleep(1)
    app.window = app.windows()[0]
    shot = app.shot
    app.shot = lambda board, settle=1.5, window=None: shot(f"{board}-front", settle, window)


def active(broker):
    def begin(app):
        front(app)
        desk.billing(app)

    boards(broker, begin, (("chat", desk.chat), ("threads", desk.threads), ("thread", desk.thread), ("plan", desk.plan), ("files", desk.files),
                           ("file", desk.file), ("projectSchedules", desk.schedules), ("change", desk.change), ("artifact", desk.artifact),
                           ("newThread", desk.new_thread)))
    boards(broker, front, (("inbox", places.inbox), ("agenda", places.agenda), ("schedule", places.schedule),
                           ("machines", lambda app: (app.click("side-machines"), machines.grid(app))), ("machine", machines.machine),
                           ("agents", machines.agents)))
    for name, step in (("palette", desk.palette), ("projectSettings", desk.project_settings), ("model", desk.model), ("newProject", desk.new_project)):
        boards(broker, begin, ((name, step),))


def tool():
    if not (OUT / "pointer").exists():
        subprocess.run(["swiftc", "-O", "-o", str(OUT / "pointer"), "e2e/apple/mac/pointer.swift"], check=True)
    return str(OUT / "pointer")


def places_of(app, id, words=""):
    env = ad("snapshot", *app.scope(app.window), "-i", "--compact", "--include-bounds", "--timeout-ms", "20000", check=False)
    found = []

    def walk(x):
        if isinstance(x, dict):
            if (x.get("native_id") or {}).get("value") == id and x.get("bounds") and words in (x.get("name") or ""):
                found.append(x["bounds"])
            for v in x.values():
                walk(v)
        elif isinstance(x, list):
            for v in x:
                walk(v)

    walk(env.get("data"))
    return found


def point(app, id, words=""):
    b = app.wait(f"{id} to press", 15, lambda: places_of(app, id, words))[0]
    return b["x"] + b["width"] / 2, b["y"] + b["height"] / 2


def mouse(what, *at):
    run = subprocess.run([tool(), what, *[str(round(a, 1)) for a in at]], capture_output=True, text=True, check=False)
    if run.returncode:
        note(f"pointer {what} {at}: {run.returncode} {run.stderr.strip()[:200]}")


STEPS = (("open-threads", "", "overview"), ("overview-files", "", "files-list"), ("overview-schedules", "", "schedule-row"), ("overview-threads", "", "thread-card"),
         ("new-thread", "", "new-thread-page"), ("pane-back", "", "overview"), ("new-thread", "", "new-thread-page"), ("pane-back", "", "overview"),
         ("overview-files", "", "files-list"), ("overview-threads", "", "thread-card"), ("thread-card", "Prepare refunds", "thread-feed"),
         ("pane-back", "", "overview"), ("overview-files", "", "files-list"), ("file-row", "refund-plan", "file-viewer"), ("pane-back", "", "files-list"),
         ("overview-schedules", "", "schedule-row"), ("overview-threads", "", "thread-card"), ("new-thread", "", "new-thread-page"), ("pane-back", "", "overview"))


def pointer(broker):
    with App(broker) as app:
        front(app)
        desk.billing(app)
        for id, words, wants in STEPS:
            try:
                mouse("click", *point(app, id, words))
                app.until(wants, 6, lambda wants=wants: app.matches(wants))
                note(f"mouse {id} {words}: WORKS")
            except Skip as e:
                note(f"mouse {id} {words}: NOTHING ({e})")
        for name, step in (("hoverThread", hover_thread), ("hoverProject", hover_project), ("menuThread", menu_thread), ("edge", edge), ("divider", divider)):
            try:
                step(app)
            except Skip as e:
                note(f"mouse {name}: {e}")
    with App(broker) as app:
        front(app)
        desk.billing(app)
        app.click("question-fold")
        mouse("click", *point(app, "model-capsule"))
        app.held("model-list")
        app.shot("modelMouse", 2)


def hover_thread(app):
    mouse("move", *point(app, "thread-card", "Prepare refunds"))
    app.shot("hoverThread", 1)


def hover_project(app):
    mouse("move", *point(app, "project-row", "Payments"))
    app.shot("hoverProject", 1)


def menu_thread(app):
    mouse("right", *point(app, "thread-card", "Prepare refunds"))
    time.sleep(1.5)
    screen_shot("menuThread")
    x, y = point(app, "overview-threads")
    mouse("click", x, y + 400)


def screen_shot(name):
    subprocess.run(["screencapture", "-x", str(OUT / f"S{name}.png")], check=False)


def pane(app):
    b = app.wait("the panel", 15, lambda: places_of(app, "overview-threads"))[0]
    w = app.window["bounds"]
    x = b["x"] - 10
    return x, w["x"] + w["width"] - x, w["y"] + 500


def edge(app):
    x, wide, y = pane(app)
    note(f"panel at {x} wide {wide}")
    mouse("drag", x, y, x - 100, y)
    time.sleep(1)
    note(f"panel after 100 to the left: {pane(app)}")
    app.shot("paneDragged", 1)
    x, _, y = pane(app)
    mouse("click", x, y, 2)
    time.sleep(1)
    note(f"panel after a double click: {pane(app)}")
    x, _, y = pane(app)
    mouse("drag", x, y, x + 300, y)
    time.sleep(1)
    note(f"panel after 300 to the right: {pane(app)}")
    x, _, y = pane(app)
    mouse("click", x, y, 2)
    time.sleep(1)
    note(f"panel after a double click: {pane(app)}")


def divider(app):
    b = app.window["bounds"]
    row = lambda: places_of(app, "side-search")[0]["width"]
    note(f"sidebar's search is {row()} wide")
    mouse("drag", b["x"] + 240, b["y"] + 500, b["x"] + 300, b["y"] + 500)
    time.sleep(1)
    note(f"sidebar's search after 60 to the right: {row()}")
    app.shot("sideDragged", 1)
