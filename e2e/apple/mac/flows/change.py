"""A pull request opened in every way there is on the Mac, with a real press of the mouse: from the words of the chat while
the right side is closed, while it shows the lists and while a thread is open in it, from the thread, from the project's
files, and first thing after a start. Only a Mac that GitHub lends has a mouse to press."""

import json
import time

from app import App, parts
from broker import Broker, call, text
from flows.films import Point, film, graphics, mouse
from tool import HOSTED, OUT, Skip, ad, look, note

PATCH = "\n".join((
    "@@ -44,7 +44,8 @@ refundTotal(invoice)", "   const lines = invoice.lines", "   let total = 0", "-  for (const l of lines) {",
    "-    total += round(l.amount * l.rate)", "-  }", "+  for (const l of lines) {", "+    total += l.amount * l.rate", "+  }",
    "+  total = round(total, invoice.currency)", "   return total", " }"))
PULL = {"title": "Refund in the invoice currency", "head": "fix-rounding", "base": "main",
        "files": [{"filename": "src/billing/refunds.ts", "status": "modified", "additions": 4, "deletions": 3, "changes": 7, "patch": PATCH}],
        "runs": [{"name": "e2e", "status": "completed", "conclusion": "success", "html_url": "https://ci.example.com/e2e", "output": {"title": ""}}]}
PULLS = {139: {"merged": True}, 142: {}, 137: {"closed": True}, 143: {"draft": True}}
SAYS = ("change", "change-title", "change-state", "diff-line", "skeleton", "empty", "try-again", "pane", "overview", "thread-feed")


def change():
    look[0] = "dark"
    if not HOSTED:
        note("no mouse is pressed on a Mac that belongs to someone")
        return
    broker = seeded()
    try:
        with App(broker) as app:
            app.click("project-row", "Billing web", 60)
            time.sleep(5)
            everything(app, "changeChat")
            app.shot("changeChat")
            for number in PULLS:
                closes(app)
                words(app, number)
                shown(app, f"changeClosed{number}")
            closes(app)
            film(app, "changeClosed", 7, lambda: words(app, 139))
            closes(app)
            app.click("open-threads")
            app.see("overview")
            time.sleep(1)
            words(app, 139)
            shown(app, "changeLists")
            tries(app, "changeThread", lambda: thread(app))
            tries(app, "changeFiles", lambda: files(app))
        for size in ("1280x800", "900x700"):
            with App(broker, E2E_KEEP_CACHE="1", E2E_WINDOW=size) as app:
                app.see("composer", 40)
                closes(app)
                words(app, 139)
                shown(app, f"changeStart{size[:4].strip('x')}")
    finally:
        broker.stop()


def seeded():
    broker = Broker()
    broker.onboarded()
    for number, more in PULLS.items():
        call(f"/broker/{broker.id}/pull", {"id": f"acme/web#{number}", "pull": {**PULL, "sha": f"s{number}", **more}})
    project = broker.project("Billing web", repository="acme/web")
    start = {"mcp": "start_thread", "args": {"title": "{{env.text}}", "goal": "{{env.text}}", "needs": {"kind": "code", "repo": "acme/web"}}}
    posts = [{"mcp": "post_message", "args": {"text": f"[#{n}](pr:acme/web#{n}) is one of them."}} for n in PULLS]
    broker.coordinator(json.dumps({"rules": [
        {"match": ["chat.message", "start:"], "steps": [start]}, {"match": ["chat.message", "show"], "steps": posts},
        {"match": ["New event"], "steps": [{"sleep_ms": 1}]}]}))
    broker.machine("linux-01", text("worker", "Git/GitStack.swift"), ["acme/web"])
    broker.say(project, "start: fix the rounding")
    time.sleep(15)
    broker.say(project, "show them")
    time.sleep(8)
    note(f"threads {[(t.get('title'), t.get('state')) for t in broker.threads(project)]}")
    return broker


def tries(app, name, step):
    try:
        closes(app)
        step()
        shown(app, name)
    except Skip as e:
        note(f"{name}: {e}")
        app.shot(f"{name}Not")
        everything(app, f"{name}Not")


def thread(app):
    app.click("open-threads")
    app.click("thread-card", "fix the rounding")
    app.see("pull-row")
    time.sleep(1.5)
    app.shot("changeThreadBefore")
    mouse(app, "pull-row")


def files(app):
    app.click("open-threads")
    app.see("overview-files", other="pane-back")
    while app.matches("pane-back"):
        app.click("pane-back")
        time.sleep(1)
    app.click("overview-files")
    app.see("library-tile")
    time.sleep(1.5)
    app.shot("changeFilesBefore")
    mouse(app, "library-tile")


def closes(app):
    if app.matches("pane"):
        app.click("open-threads")
        app.until("the right side to close", 10, lambda: not app.matches("pane"))
    time.sleep(1.2)


def everything(app, name):
    """All the window offers, what cannot be pressed too."""
    env = ad("snapshot", *app.scope(app.windows()[0]), "--max-depth", "100", "--include-bounds", "--timeout-ms", "20000", check=False)
    (OUT / f"{name}-all.json").write_text(json.dumps(env, indent=1))
    return env


def says(part):
    return str(part.get("name") or part.get("value") or "").strip()


def words(app, number):
    """A press of the mouse on a pull request's number in a message."""
    env = everything(app, "changeWords")
    links = parts(env, lambda x: says(x) == f"#{number}" and x.get("bounds"))
    lines = parts(env, lambda x: says(x).startswith(f"#{number} is one") and x.get("bounds"))
    note(f"#{number}: links {[(x['role'], x['bounds'], x.get('states')) for x in links]} lines {[(x['role'], x['bounds']) for x in lines]}")
    if links:
        at = links[0]["bounds"]
        point = Point(at["x"] + at["width"] / 2, at["y"] + at["height"] / 2)
    elif lines:
        at = lines[-1]["bounds"]
        point = Point(at["x"] + 20, at["y"] + min(at["height"] / 2, 10))
    else:
        raise Skip(f"#{number} is not in the window")
    cg = graphics()
    for kind, rest in ((5, 0.5), (1, 0.08), (2, 0)):
        cg.CGEventPost(0, cg.CGEventCreateMouseEvent(None, kind, point, 0))
        time.sleep(rest)


def shown(app, name):
    for step, wait in enumerate((0.3, 1, 3)):
        app.shot(f"{name}s{step}", wait)
    note(f"{name}: { {id: len(app.matches(id)) for id in SAYS} }")
    everything(app, name)
