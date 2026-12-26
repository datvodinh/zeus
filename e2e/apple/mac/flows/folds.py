"""Films of a thread's steps as they unfold and fold in the pane: in one that fits there, at the end of a long one and
while a step runs. A broker of its own keeps the pictures' workspace as it is."""

import ctypes
import ctypes.util
import json
import time

from app import App
from broker import Broker
from flows.films import Point, film, wheel
from tool import HOSTED, OUT, ad, board, look, note, until

COORDINATOR = {"rules": [
    {"match": ["chat.message", "start:"],
     "steps": [{"mcp": "start_thread", "args": {"title": "{{env.text}}", "goal": "{{env.text}}", "needs": {"kind": "code"}}}]},
    {"match": ["New event"], "steps": [{"sleep_ms": 1}]}]}
PART = "Part {} of the summary says what the repository holds, how its pieces fit together and what to run first."


def steps(count):
    return [{"tool": "Bash", "input": {"command": f"echo {i}", "description": f"Check part {i}"}} if i % 2 else
            {"tool": "Read", "input": {"file_path": "README.md"}} for i in range(1, count + 1)]


WORKER = {"rules": [
    {"match": ["start: short"], "steps": [*steps(3), {"text": "Read all three."}]},
    {"match": ["start: tall"], "steps": [{"text": "\n\n".join(PART.format(i) for i in range(1, 15))}, *steps(7), {"text": "That is all of it."}]},
    {"match": ["start: run"], "steps": [
        {"text": "I look at the export first."}, *steps(5), {"tool": "Bash", "input": {"command": "sleep 900", "description": "Run every test"}}]}]}


def folds(_):
    if look[0] != "dark":
        return
    if not HOSTED:
        note("no film is taken on a Mac that belongs to someone")
        return
    broker = Broker()
    try:
        broker.onboarded()
        project = broker.project("Billing web", "cap.sky")
        broker.coordinator(json.dumps(COORDINATOR))
        broker.machine("linux-02", json.dumps(WORKER))
        for name in ("short", "tall", "run"):
            broker.say(project, f"start: {name}")
        until("the threads", 60, lambda: len(broker.threads(project)) == 3)
        time.sleep(20)
        with App(broker) as app:
            app.click("project-row", "Billing web", 60)
            line, down = ("calls-line", ""), lambda: wheel(app, 10, -900, 0.85)
            for name, presses in (("short", [line] * 3), ("tall", [line, line, line, down, line]), ("run", [("tail", "")] * 2)):
                board(f"folds {name}", lambda name=name, presses=presses: opens(app, name, presses))
            board("hover pane", lambda: pane(app, broker, project))
    finally:
        broker.stop()
    answers()


def opens(app, name, presses):
    if not app.matches("thread-card"):
        app.click("pane-back" if app.matches("pane-back") else "open-threads")
    app.click("thread-card", f"start: {name}")
    app.see(presses[0][0], 20)
    time.sleep(2)
    film(app, f"folds-{name}", 4 + 2 * len(presses), *presses)


def lines(count):
    return "\n\n".join(f"Line {i} of the answer: it says what was found and where." for i in range(1, count + 1))


ANSWERS = {"rules": [
    *({"match": [ask], "steps": [{"sleep_ms": 1500}, {"text": lines(count)}, {"sleep_ms": 2500}]}
      for ask, count in (("nine lines", 6), ("a whole page", 20), ("many pages", 60))),
    {"match": ["to do"], "steps": [{"sleep_ms": 3000}, {"text": "That is done. The refund export has the charge id, the credit note and the amount now."}, {"sleep_ms": 1200}]},
    {"match": ["chat.message"], "steps": [{"sleep_ms": 1}]},
    {"match": ["New event"], "steps": [{"sleep_ms": 1}]}]}


def answers():
    broker = Broker()
    try:
        broker.onboarded()
        broker.coordinator(json.dumps(ANSWERS))
        chats = {}
        for name, count in (("Few notes", 5), ("Many notes", 30)):
            chats[name] = broker.project(name, "cap.sky")
            for i in range(1, count + 1):
                broker.say(chats[name], f"Note {i}: the refund export needs the charge id, the credit note and the amount.")
        time.sleep(5)
        chats["Uneven notes"] = broker.project("Uneven notes", "cap.sky")
        for i in range(1, 31):
            broker.say(chats["Uneven notes"], f"Uneven {i}: " + "the refund export needs the charge id, the credit note and the amount. " * (i % 6 + 1))
        chats["Hover notes"] = broker.project("Hover notes", "cap.sky")
        for words in ("A short one of mine.", "A longer one of mine: " + "it names the charge id, the credit note and the amount. " * 4, "Tell me in nine lines."):
            broker.say(chats["Hover notes"], words)
            time.sleep(1)
        time.sleep(6)
        board("starts", lambda: starts(broker))
        with App(broker) as app:
            board("hover chat", lambda: hovers(app))
        with App(broker, FEED_PAGEUP="1") as app:
            board("lifts", lambda: lifts(app))
        for walk, names in ((sends, ("Few notes", "Many notes")), (comes, ("Many notes",))):
            with App(broker) as app:
                for name in names:
                    board(f"{walk.__name__} {name}", lambda name=name: walk(app, broker, chats[name], name))
        for more in ({}, {"FEED_NOKEEPS": "1"}):
            with App(broker, FEED_TWICE="1", **more) as app:
                board(f"twice {more}", lambda: twice(app))
    finally:
        broker.stop()


def twice(app):
    app.click("project-row", "Many notes", 60)
    app.see("composer", 20)
    time.sleep(34)


def starts(broker):
    began = []
    film(None, "start", 14, lambda: began.append(App(broker)))
    with began[0] as app:
        film(app, "switch", 11, *(("project-row", name) for name in ("Few notes", "Uneven notes", "Many notes", "Few notes", "Uneven notes", "Many notes")))


def mouse(kind, x, y):
    """Moves the pointer (5), presses (1) or lets go (2)."""
    cg = ctypes.CDLL(ctypes.util.find_library("CoreGraphics"))
    cg.CGEventCreateMouseEvent.restype = ctypes.c_void_p
    cg.CGEventCreateMouseEvent.argtypes = [ctypes.c_void_p, ctypes.c_uint32, Point, ctypes.c_uint32]
    cg.CGEventPost.argtypes = [ctypes.c_uint32, ctypes.c_void_p]
    cg.CGEventPost(0, cg.CGEventCreateMouseEvent(None, kind, Point(x, y), 0))


def glides(a, b, pace=0.012):
    turns = max(1, int(max(abs(b[0] - a[0]), abs(b[1] - a[1])) / 6))
    for i in range(turns + 1):
        mouse(5, a[0] + (b[0] - a[0]) * i / turns, a[1] + (b[1] - a[1]) * i / turns)
        time.sleep(pace)


def stands(app, words):
    """Where on the screen the smallest thing stands that has these words or this id."""
    env = ad("snapshot", *app.scope(app.window), "--include-bounds", "--timeout-ms", "20000", check=False)
    found = []

    def walk(x):
        if isinstance(x, dict):
            if isinstance(x.get("bounds"), dict) and any(words in v for v in x.values() if isinstance(v, str)):
                found.append(x["bounds"])
            x = list(x.values())
        for v in x if isinstance(x, list) else ():
            walk(v)

    walk(env.get("data"))
    if not found:
        (OUT / f"tree-{words[:12].replace(' ', '-')}.json").write_text(json.dumps(env, indent=1))
        note(f"nothing on the page says {words}")
        return None
    at, window = min(found, key=lambda b: b["width"] * b["height"]), app.windows()[0]["bounds"]
    inside = at["x"] >= window["x"] and at["y"] >= window["y"]
    return at if inside else {**at, "x": at["x"] + window["x"], "y": at["y"] + window["y"]}


def middle(at):
    return at["x"] + at["width"] / 2, at["y"] + at["height"] / 2


def rests(app, words):
    """The pointer rests on a message, goes to Copy, presses it and goes on."""
    at = stands(app, words)
    if not at:
        return
    here = at["x"] + min(at["width"] / 2, 60), at["y"] + min(at["height"] / 2, 12)
    mouse(5, *here)
    time.sleep(0.8)
    bar, copy = stands(app, "message-actions"), stands(app, "hover-copy")
    note(f"hover {words}: message {at}, buttons {bar}, copy {copy}")
    if not copy:
        return
    there = middle(copy)
    glides(here, there)
    time.sleep(0.8)
    mouse(1, *there)
    time.sleep(0.05)
    mouse(2, *there)
    time.sleep(0.9)
    glides(there, (there[0], there[1] - 60) if there[1] < at["y"] else (there[0] + (150 if there[0] > here[0] else -150), there[1]))
    time.sleep(0.5)


def sweeps(x, top=330, end=810):
    for y in range(top, end, 20):
        mouse(5, x, y)
        time.sleep(0.25)


def hovers(app):
    opens_chat(app, "Hover notes")
    app.write("composer", "x", headed=True)
    film(app, "hoversweep", 16, lambda: sweeps(1380), lambda: sweeps(800))
    film(app, "hoverpress", 32, *(lambda words=words: rests(app, words) for words in ("A short one of mine", "A longer one of mine", "Line 1 of the answer")))


def pane(app, broker, project):
    thread = next(t for t in broker.threads(project) if t.get("title") == "start: short")
    opens(app, "short", [("calls-line", "")])
    broker.do({"threadSend": {"thread": thread["id"], "text": "A note of mine in the thread."}})
    time.sleep(8)
    film(app, "panesweep", 16, lambda: sweeps(1540, 230, 780), lambda: sweeps(1260, 230, 780))
    film(app, "panepress", 32, *(lambda words=words: rests(app, words) for words in ("A note of mine in the thread", "Read all three")))


def opens_chat(app, name):
    app.click("project-row", name, 60)
    app.see("composer", 20)
    time.sleep(3)


def lifts(app):
    app.click("project-row", "Uneven notes", 60)
    film(app, "pageup", 11)


def comes(app, broker, chat, name):
    opens_chat(app, name)

    def asks(words):
        broker.say(chat, f"Tell me in {words}.")
        time.sleep(5.5)

    def three():
        for one in ("One", "Two", "Three"):
            broker.say(chat, f"{one} of three that come at once.")
        time.sleep(4)

    walk = [lambda words=words: asks(words) for words in ("nine lines", "a whole page", "many pages")]
    film(app, "answers" + name.replace(" ", ""), 28, *walk, three)


def sends(app, broker, chat, name):
    short = name.replace(" ", "")
    opens_chat(app, name)
    for i, words in enumerate(("The first one to do", "The second one to do is longer, so that it takes three lines in the box and in its bubble: " + "it names the charge id, the credit note, the amount and the day. " * 2)):
        app.write("composer", words, headed=True)
        app.see("send")
        time.sleep(1)
        film(app, f"send{short}{i}", 9, ("send", ""))
    if name != "Many notes":
        return
    wheel(app, 4, 40)
    film(app, f"above{short}", 9, lambda: broker.say(chat, "Tell me in nine lines."))
    wheel(app, 4, 40)
    app.write("composer", "The third one to do", headed=True)
    app.see("send")
    film(app, f"abovesend{short}", 8, ("send", ""))
