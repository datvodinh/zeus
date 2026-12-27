"""What the last trial left open: a pull request's page on the Mac that hears of its checks and of the merge, that fails and is
tried again, in full screen, in a window of its own and after a start. Only a Mac that GitHub lends has a mouse to press."""

import json
import time

from app import App, parts
from broker import Broker, call, text
from flows.bars import COMMAND, CONTROL, FULL
from flows.films import Point, graphics, key
from tool import HOSTED, OUT, Skip, ad, look, note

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
        starts(broker, (("Live", lambda app: live(app, broker)), ("Missing", lambda app: missing(app, broker))))
        starts(broker, (("Full", full),), E2E_KEEP_CACHE="1")
        starts(broker, (("Own", own),), E2E_KEEP_CACHE="1")
        look[0] = "light"
        starts(broker, (("Start", at_once),), E2E_KEEP_CACHE="1")
    finally:
        broker.stop()


def starts(broker, steps, **extra):
    with App(broker, **extra) as app:
        app.click("project-row", "Billing web", 60)
        app.see("composer", 40)
        time.sleep(5)
        for name, step in steps:
            tries(app, name, step)


def at_once(app):
    closes(app)
    words(app, 139)
    shown(app, "changeStart")


def seeded():
    broker = Broker()
    broker.onboarded()
    pull(broker, 139, merged=True)
    pull(broker, 142)
    broker.project("Docs site")
    project = broker.project("Billing web", repository="acme/web")
    start = {"mcp": "start_thread", "args": {"title": "{{env.text}}", "goal": "{{env.text}}", "needs": {"kind": "code", "repo": "acme/web"}}}
    posts = [{"mcp": "post_message", "args": {"text": f"[#{n}](pr:acme/web#{n}) is one of them, and [a page](https://example.com/{n})."}} for n in (139, 142, 78)]
    broker.coordinator(json.dumps({"rules": [
        {"match": ["chat.message", "start:"], "steps": [start]}, {"match": ["chat.message", "show"], "steps": posts},
        {"match": ["New event"], "steps": [{"sleep_ms": 1}]}]}))
    broker.machine("linux-01", text("worker", "Git/GitStack.swift"), ["acme/web"])
    broker.say(project, "start: fix the rounding")
    time.sleep(15)
    pull(broker, 1)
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


def from_the_thread(app):
    lists(app)
    app.click("thread-card", "fix the rounding")
    app.see("pull-row")
    time.sleep(1.5)
    pressed(app, "pull-row")
    shown(app, "changeThread")


def live(app, broker):
    """A pull request that a thread opened hears of its checks and of the merge while its page is open."""
    from_the_thread(app)
    for name, more, wanted in (("fails", {"runs": [check("lint", "success"), check("e2e", "failure", "2 tests failed")]}, "1 check failed"),
                               ("passes", {}, "2 checks passed"), ("merged", {"merged": True}, "Merged")):
        pull(broker, 1, **more)
        began = time.time()
        app.until(f"the page to say {wanted}", 20, lambda wanted=wanted: wanted in state(app))
        note(f"changeLive: {name} after {time.time() - began:.1f} s: {state(app)}")
    app.shot("changeLive")


def missing(app, broker):
    """One that the code host does not have, tried again in vain, until it has it."""
    closes(app)
    words(app, 78)
    app.see("try-again", 40)
    shown(app, "changeMissing")
    pressed(app, "try-again")
    time.sleep(2)
    app.see("try-again", 40)
    note(f"changeMissing: tried again, { {id: len(app.matches(id)) for id in SAYS} }")
    pull(broker, 78)
    began = time.time()
    app.until("the page to have the lines", 40, lambda: app.matches("diff-line"))
    note(f"changeMissing: its lines {time.time() - began:.1f} s after it is there")
    shown(app, "changeMissingThen")


def full(app):
    """In full screen, which the green button of the window opens."""
    at = app.windows()[0]["bounds"]
    press(Point(at["x"] + 71, at["y"] + 30))
    time.sleep(5)
    if app.windows()[0]["bounds"]["height"] == at["height"]:
        note("the green button did not open the full screen")
        key(FULL, CONTROL | COMMAND)
        free()
        time.sleep(5)
    note(f"full screen: {app.windows()[0]['bounds']}")
    closes(app)
    words(app, 139)
    shown(app, "changeFull")
    lists(app)
    words(app, 142)
    shown(app, "changeFullLists")


def own(app):
    lists(app)
    words(app, 142)
    app.see("diff-line")
    app.click("expand")
    page = app.held("page-window")
    app.shot("changeOwn", 3, page)
    note(f"changeOwn: { {id: len(app.matches(id, page)) for id in SAYS} }")


def closes(app):
    if app.matches("pane"):
        app.click("open-threads")
        app.until("the right side to close", 10, lambda: not app.matches("pane"))
    time.sleep(1.2)


def lists(app):
    """The right side with the project's lists."""
    if not app.matches("pane"):
        app.click("open-threads")
        app.see("pane")
        time.sleep(1)
    for _ in range(5):
        if app.matches("overview"):
            break
        app.click("pane-back")
        time.sleep(1)
    app.see("overview")
    time.sleep(1)


def everything(app, name):
    """All the window offers, what cannot be pressed too."""
    env = ad("snapshot", *app.scope(app.windows()[0]), "--max-depth", "100", "--include-bounds", "--timeout-ms", "20000", check=False)
    (OUT / f"{name}-all.json").write_text(json.dumps(env, indent=1))
    return env


def says(part):
    return str(part.get("name") or part.get("value") or "").strip()


def state(app):
    return " / ".join(says(m) for id in ("change-state", "checks-row") for m in app.matches(id))


def free():
    """Lets go of Control and Command: a press of the mouse while the system thinks that they are held opens a menu."""
    cg = graphics()
    for code in (59, 55):
        event = cg.CGEventCreateKeyboardEvent(None, code, False)
        cg.CGEventSetFlags(event, 0)
        cg.CGEventPost(0, event)
        time.sleep(0.05)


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
