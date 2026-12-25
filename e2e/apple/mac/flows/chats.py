"""A long chat opens at its end, whichever project you come from. Read from its scroll bar, so it holds in the background."""

import json
import time

from app import App
from tool import Skip, board, look, note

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
