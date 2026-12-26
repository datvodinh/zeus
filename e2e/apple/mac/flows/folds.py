"""Films of a thread's steps as they unfold and fold in the pane: in one that fits there, at the end of a long one and
while a step runs. A broker of its own keeps the pictures' workspace as it is."""

import json
import time

from app import App
from broker import Broker
from flows.films import film, wheel
from tool import HOSTED, board, look, note, until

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
        with App(broker, FEED_PAGEUP="1") as app:
            board("lifts", lambda: lifts(app))
        for walk in (comes, sends):
            with App(broker) as app:
                for name in ("Few notes", "Many notes"):
                    board(f"{walk.__name__} {name}", lambda name=name: walk(app, broker, chats[name], name))
    finally:
        broker.stop()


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
