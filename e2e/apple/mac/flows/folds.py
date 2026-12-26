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
    return answers()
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
        for more, extra in (("", {}), ("lands", {"FILM_LANDS": "1"})):
            with App(broker, **extra) as app:
                app.click("project-row", "Billing web", 60)
                line, down = ("calls-line", ""), lambda: wheel(app, 10, -900, 0.85)
                for name, presses in (("short", [line] * 3), ("tall", [line, line, line, down, line]), ("run", [("tail", "")] * 2)):
                    board(f"folds {name}", lambda name=name, presses=presses: opens(app, name, presses, more))
    finally:
        broker.stop()


def opens(app, name, presses, more):
    if not app.matches("thread-card"):
        app.click("pane-back" if app.matches("pane-back") else "open-threads")
    app.click("thread-card", f"start: {name}")
    app.see(presses[0][0], 20)
    time.sleep(2)
    film(app, f"folds-{name}{more}", 4 + 2 * len(presses), *presses)


def lines(count):
    return "\n\n".join(f"Line {i} of the answer: it says what was found and where." for i in range(1, count + 1))


ANSWERS = {"rules": [
    *({"match": [ask], "steps": [{"sleep_ms": 1500}, {"text": lines(count)}, {"sleep_ms": 2500}]}
      for ask, count in (("nine lines", 6), ("a whole page", 20), ("many pages", 60))),
    {"match": ["Note"], "steps": [{"sleep_ms": 1}]},
    {"match": ["New event"], "steps": [{"sleep_ms": 1}]}]}


def answers():
    broker = Broker()
    try:
        broker.onboarded()
        broker.coordinator(json.dumps(ANSWERS))
        chats = {}
        for way in ("cap", "full", "page"):
            for name, count in ((f"Few notes {way}", 5), (f"Many notes {way}", 28)):
                chats[name] = broker.project(name, "cap.sky")
                for i in range(1, count + 1):
                    broker.say(chats[name], f"Note {i}: the refund export needs the charge id, the credit note and the amount.")
        time.sleep(5)
        for way in ("cap", "full", "page"):
            with App(broker, FILM_RIDES=way) as app:
                for name in (f"Few notes {way}", f"Many notes {way}"):
                    board(f"answers {name}", lambda name=name: comes(app, broker, chats[name], name))
    finally:
        broker.stop()


def comes(app, broker, chat, name):
    app.click("project-row", name, 60)
    app.see("composer", 20)
    time.sleep(3)

    def asks(words):
        broker.say(chat, f"Tell me in {words}.")
        time.sleep(5.5)

    film(app, "answers-" + name.replace(" ", ""), 22, *(lambda words=words: asks(words) for words in ("nine lines", "a whole page", "many pages")))
