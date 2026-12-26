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
    {"match": ["start: many"], "steps": [
        *(one for i in range(1, 16) for one in ({"text": f"I am done with part {i} and go on."}, *steps(1))),
        {"text": "Now the whole of it."}, *steps(5), {"tool": "Bash", "input": {"command": "sleep 900", "description": "Run every test"}}]},
    {"match": ["start: run"], "steps": [
        {"text": "I look at the export first."}, *steps(5), {"tool": "Bash", "input": {"command": "sleep 900", "description": "Run every test"}}]}]}


def folds(_):
    if look[0] != "dark":
        return
    if not HOSTED:
        note("no film is taken on a Mac that belongs to someone")
        return
    asks()
    return
    broker = Broker()
    try:
        broker.onboarded()
        project = broker.project("Billing web", "cap.sky")
        broker.coordinator(json.dumps(COORDINATOR))
        broker.machine("linux-02", json.dumps(WORKER))
        for name in ("short", "tall", "run", "many"):
            broker.say(project, f"start: {name}")
        until("the threads", 60, lambda: len(broker.threads(project)) == 4)
        time.sleep(20)
        with App(broker) as app:
            app.click("project-row", "Billing web", 60)
            line, down = ("calls-line", ""), lambda: wheel(app, 10, -900, 0.85)
            for name, presses in (("many", [("tail", "")] * 4), ("tall", [line] * 2), ("run", [("tail", "")] * 2)):
                board(f"folds {name}", lambda name=name, presses=presses: opens(app, name, presses))
    finally:
        broker.stop()
    asks()


def opens(app, name, presses):
    if not app.matches("thread-card"):
        app.click("pane-back" if app.matches("pane-back") else "open-threads")
    app.click("thread-card", f"start: {name}")
    app.see(presses[0][0], 20)
    time.sleep(2)
    film(app, f"folds-{name}", 4 + 2 * len(presses), *presses)


ASKS = {"rules": [
    {"match": ["chat.message", "which"],
     "steps": [{"mcp": "request_decision", "args": {"question": "Which Stripe account is canonical for refunds?",
                                                    "options": ["acct_1Nx", "acct_9Qa"], "recommended": 0}}]},
    {"match": ["chat.message", "start:"],
     "steps": [{"mcp": "start_thread", "args": {"title": "{{env.text}}", "goal": "{{env.text}}", "needs": {"kind": "code"}}}]},
    {"match": ["decision.answered"], "steps": [{"mcp": "post_message", "args": {"text": "Using {{env.text}}."}}]},
    {"match": ["New event"], "steps": [{"sleep_ms": 1}]}]}
ASKER = {"rules": [
    {"match": ["start: asks"], "steps": [
        *({"text": f"Part {i}: one of the two accounts holds refunds from before October, the other one those after it."} for i in range(1, 9)),
        *steps(3), {"tool": "Bash", "input": {"command": "sleep 45", "description": "Compare both accounts"}},
        {"mcp": "ask_user", "args": {"questions": [{"question": "Which Stripe account is canonical for refunds?", "options": ["acct_1Nx", "acct_9Qa"]}]}},
        {"text": "Refunds go through that account now."}]}]}


def asks():
    broker = Broker()
    try:
        broker.onboarded()
        broker.coordinator(json.dumps(ASKS))
        broker.machine("linux-02", json.dumps(ASKER))
        chats = {}
        for name, count in (("Few notes", 5), ("Many notes", 30), ("Asking thread", 1)):
            chats[name] = broker.project(name, "cap.sky")
            for i in range(1, count + 1):
                broker.say(chats[name], f"Note {i}: the refund export needs the charge id, the credit note and the amount.")
        time.sleep(5)
        with App(broker) as app:
            for name in ("Many notes", "Few notes"):
                board(f"asks {name}", lambda name=name: answers(app, broker, chats[name], name))
            board("asks beside", lambda: beside(app, broker, chats["Asking thread"]))
    finally:
        broker.stop()


PICK, UNDO = ("question-option", "acct_9Qa"), ("question-undo", "")


def answers(app, broker, chat, name):
    app.click("project-row", name, 60)
    app.see("composer", 20)
    time.sleep(3)
    film(app, "comes" + name.replace(" ", ""), 20, lambda: broker.say(chat, "Tell me which account is the one for refunds."),
         lambda: app.see("question-option", 30), lambda: time.sleep(1), PICK, lambda: time.sleep(1), UNDO, lambda: time.sleep(1), PICK)


def beside(app, broker, chat):
    app.click("project-row", "Asking thread", 60)
    app.see("composer", 20)
    broker.say(chat, "start: asks")
    at = time.time()
    time.sleep(6)
    app.click("open-threads")
    app.click("thread-card", "start: asks", 20)
    app.see("tail", 20)
    time.sleep(max(0, 42 - (time.time() - at)))
    film(app, "comesBeside", 24, lambda: app.see("question-option", 30), lambda: time.sleep(1), PICK, lambda: time.sleep(1), UNDO,
         lambda: time.sleep(1), PICK)
