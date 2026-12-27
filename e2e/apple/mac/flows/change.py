"""A pull request with 120 files on the Mac, from a code host that needs eight seconds for every 50 of them, and one whose last
files do not come. Only a Mac that GitHub lends has a mouse to press."""

import json
import time

from app import App, parts
from broker import Broker, call, text
from flows.films import Point, graphics, wheel
from tool import HOSTED, OUT, Skip, ad, look, note

EDIT = "\n".join(("@@ -1,3 +1,4 @@", " keep", "-old line", "+new line", "+one more", " tail"))
MANY = [{"filename": f"src/billing/part{n:03}.ts", "status": "modified", "additions": 2, "deletions": 1, "changes": 3, "patch": EDIT} for n in range(1, 121)]
PATCH = "\n".join((
    "@@ -44,7 +44,8 @@ refundTotal(invoice)", "   const lines = invoice.lines", "   let total = 0", "-  for (const l of lines) {",
    "-    total += round(l.amount * l.rate)", "-  }", "+  for (const l of lines) {", "+    total += l.amount * l.rate", "+  }",
    "+  total = round(total, invoice.currency)", "   return total", " }"))
SAYS = ("change", "change-title", "change-state", "checks-row", "check", "diff-line", "file-head", "change-failed", "empty", "try-again", "pane")


def check(name, conclusion, title=""):
    return {"name": name, "status": "completed", "conclusion": conclusion, "html_url": f"https://ci.example.com/{name}", "output": {"title": title}}


def pull(broker, number, **over):
    base = {"title": "Refund in the invoice currency", "head": "fix-rounding", "base": "main", "sha": f"s{number}",
            "files": [{"filename": "src/billing/refunds.ts", "status": "modified", "additions": 4, "deletions": 3, "changes": 7, "patch": PATCH}],
            "runs": [check("e2e", "success"), check("lint", "success")]}
    call(f"/broker/{broker.id}/pull", {"id": f"acme/web#{number}", "pull": {**base, **over}})


def change():
    look[0] = "dark"
    if not HOSTED:
        note("no mouse is pressed on a Mac that belongs to someone")
        return
    broker = seeded()
    try:
        starts(broker, (("Big", big), ("Other", lambda app: other(app, broker))))
    finally:
        broker.stop()


def starts(broker, steps, **extra):
    with App(broker, **extra) as app:
        app.click("project-row", "Billing web", 60)
        app.see("composer", 40)
        time.sleep(5)
        for name, step in steps:
            tries(app, name, step)


def seeded():
    broker = Broker()
    broker.onboarded()
    pull(broker, 200, files=MANY, slowMs=8000)
    pull(broker, 201, files=MANY, slowMs=300, noPage=3)
    broker.project("Docs site")
    project = broker.project("Billing web", repository="acme/web")
    start = {"mcp": "start_thread", "args": {"title": "{{env.text}}", "goal": "{{env.text}}", "needs": {"kind": "code", "repo": "acme/web"}}}
    posts = [{"mcp": "post_message", "args": {"text": f"[#{n}](pr:acme/web#{n}) is one of them, and [a page](https://example.com/{n})."}} for n in (200, 201)]
    broker.coordinator(json.dumps({"rules": [
        {"match": ["chat.message", "start:"], "steps": [start]}, {"match": ["chat.message", "show"], "steps": posts},
        {"match": ["New event"], "steps": [{"sleep_ms": 1}]}]}))
    broker.machine("linux-01", text("worker", "Git/GitStack.swift"), ["acme/web"])
    broker.say(project, "show them")
    time.sleep(8)
    note(f"threads {[(t.get('title'), t.get('state')) for t in broker.threads(project)]}")
    return broker


def tries(app, name, step):
    try:
        step(app)
    except Exception as e:  # noqa: BLE001 - one way in must not lose the others
        note(f"{name}: {type(e).__name__} {e}")
        app.shot(f"change{name}Not")
        everything(app, f"change{name}Not")


def big(app):
    closes(app)
    words(app, 200)
    began = time.time()
    for at, name in ((2, "Waits"), (9, "First"), (10.5, "Bars"), (17.5, "More"), (25.5, "All")):
        time.sleep(max(0, began + at - time.time()))
        if name in ("Bars", "All"):
            wheel(app, 20, -60000, 0.8)
        app.shot(f"changeBig{name}", 0)
        counts(app, f"changeBig{name} at {time.time() - began:.1f} s")


def other(app, broker):
    """The third page of its files fails, until the code host is well again."""
    words(app, 201)
    time.sleep(4)
    app.shot("changeOtherFirst", 0)
    wheel(app, 20, -60000, 0.8)
    app.shot("changeOtherNot", 0)
    counts(app, "changeOtherNot")
    pull(broker, 201, files=MANY, slowMs=300)
    pressed(app, "try-again")
    time.sleep(3)
    app.shot("changeOtherThen", 0)
    counts(app, "changeOtherThen")
    wheel(app, 20, -60000, 0.8)
    app.shot("changeOtherEnd", 0)
    counts(app, "changeOtherEnd")


def counts(app, what):
    """The files in view, the wait after them, and what the title and the head say."""
    seen = {id: [says(m) for m in app.matches(id)] for id in ("file-head", "skeleton", "try-again", "title", "change-counts")}
    note(f"{what}: {seen}")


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


def state(app):
    return " / ".join(says(m) for id in ("change-state", "checks-row") for m in app.matches(id))


def press(point):
    cg = graphics()
    for kind, rest in ((5, 0.5), (1, 0.08), (2, 0)):
        event = cg.CGEventCreateMouseEvent(None, kind, point, 0)
        cg.CGEventSetFlags(event, 0)
        cg.CGEventPost(0, event)
        time.sleep(rest)


def middle(part):
    at = part["bounds"]
    return Point(at["x"] + at["width"] / 2, at["y"] + at["height"] / 2)


def pressed(app, id):
    """A press of the mouse on what has this id."""
    env = everything(app, "changePressed")
    spots = parts(env, lambda x: (x.get("native_id") or {}).get("value") == id and x.get("bounds"))
    if not spots:
        raise Skip(f"no {id} to click on")
    press(middle(spots[0]))


def words(app, number):
    """A press of the mouse on a pull request's number in a message."""
    env = everything(app, "changeWords")
    links = parts(env, lambda x: says(x) == f"#{number}" and x.get("bounds"))
    if not links:
        raise Skip(f"#{number} is not in the window")
    press(middle(links[0]))


def shown(app, name):
    for step, wait in enumerate((0.3, 3)):
        app.shot(f"{name}{step}", wait)
    note(f"{name}: { {id: len(app.matches(id)) for id in SAYS} } {state(app)}")
