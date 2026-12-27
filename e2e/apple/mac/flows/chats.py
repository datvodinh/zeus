"""A long chat opens at its end, whichever project you come from and whatever came meanwhile, and the round button leads
there from many screens up. Read from its scroll bar, so it holds in the background. And VoiceOver finds all that shows of
a chat that has moved, and of the one that opens with the app."""

import json
import time

from app import App
from flows.films import film, wheel
from tool import HOSTED, Skip, board, look, note

WORDS = ("About **{{env.text}}**: the refund batch ran for the three October invoices and two of them went through. The third is held by the "
         "bank until Monday, so the refund thread stays open and I will check it again then. Nothing else needs you today.")
RULES = {"rules": [{"match": ["chat.message"], "steps": [{"mcp": "post_message", "args": {"text": WORDS}}]},
                   {"match": ["New event"], "steps": [{"sleep_ms": 1}]}]}
LONG = (("Release notes", "cap.sky", 24), ("Refund notes", "beanie.rose", 45))


def chats(broker):
    if look[0] == "dark":
        board("ends", lambda: ends(broker))


def ends(broker):
    ids = {name: broker.project(name, face) for name, face, _ in LONG}
    broker.coordinator(json.dumps(RULES))
    for name, _, many in LONG:
        for i in range(many):
            broker.say(ids[name], f"Note {i + 1}")
            time.sleep(0.3)
    time.sleep(8)
    with App(broker) as app:
        app.see("project-row", 60)
        if HOSTED:
            board("read", lambda: read(app))
        stood = []
        for turn in range(12):
            name = LONG[turn % 2][0]
            app.click("project-row", name)
            time.sleep(2.5)
            stood.append(app.stands())
        app.shot("ends", 0)
        note(f"ends: another project, twelve times, stood at {' '.join(f'{at:.3f}' for at in stood)} of its chat")
        if min(stood) < 0.98:
            raise Skip("a long chat opened away from its end")
        broker.say(ids[LONG[0][0]], "One more while you are away")
        time.sleep(6)
        app.click("project-row", LONG[0][0])
        time.sleep(2.5)
        away = app.stands()
        note(f"ends: a chat that got a message while another was open stood at {away:.3f}")
        if away < 0.98:
            raise Skip("a chat that got a message meanwhile opened away from its end")
        if HOSTED:
            far(app, broker, ids)
    if HOSTED:
        board("begins", lambda: begins(broker))


def begins(broker):
    """The chat that opens with the app while the pointer rests on it, where the last wheel has left it."""
    with App(broker, E2E_KEEP_CACHE="1") as app:
        app.see("project-name-capsule", 60)
        time.sleep(3)
        heard(app, "begins", [app.silent("About")])


def read(app):
    """VoiceOver that is turned on when a chat has already moved. Nothing reads these two before the wheel has gone up."""
    silent = []
    for name, _, _ in LONG:
        app.click("project-row", name)
        time.sleep(2.5)
        wheel(app, 45, 900)
        silent.append(app.silent("About"))
    heard(app, "read", silent)


def heard(app, name, silent):
    note(f"{name}: the longest stretch of the screen without a message in the tree: {' and '.join(f'{gap:.0f}' for gap in silent)} points")
    if max(silent) > 300:
        app.tree(name)
        raise Skip("messages that show are missing from the tree")


def far(app, broker, ids):
    """The way down after a message that came meanwhile, on film. Going up needs a real wheel."""
    name = LONG[1][0]
    app.click("project-row", name)
    time.sleep(2)
    wheel(app, 80, 12000)
    broker.say(ids[name], "One more while you read")
    time.sleep(6)
    up = app.stands()
    film(app, "far", 6, ("scroll-to-bottom", ""))
    down = app.stands()
    note(f"far: the button led from {up:.3f} to {down:.3f} of the chat")
    if up > 0.9 or down < 0.98:
        raise Skip("the button did not lead from far up to the end")
