"""Thrown away: one long chat filmed with several repairs of how the page keeps its end, each with a log of the page."""

import json
import shutil
import time

from app import App
from broker import Broker
from flows.films import film, wheel
from tool import HOSTED, OUT, board, look, note


def lines(count):
    return "\n\n".join(f"Line {i} of the answer: it says what was found and where." for i in range(1, count + 1))


ANSWERS = {"rules": [
    *({"match": [ask], "steps": [{"sleep_ms": 1500}, {"text": lines(count)}, {"sleep_ms": 2500}]}
      for ask, count in (("nine lines", 6), ("a whole page", 20), ("many pages", 60))),
    {"match": ["chat.message"], "steps": [{"sleep_ms": 1}]},
    {"match": ["New event"], "steps": [{"sleep_ms": 1}]}]}

# What each start of the app tries, and the films it takes.
TRIES = (("", "try up send"), ("a", "try"), ("b", "try up"), ("c", "try"), ("d", "try"), ("bc", "try"), ("bcn", "try up send long"))


def folds(_):
    if look[0] != "dark":
        return
    if not HOSTED:
        note("no film is taken on a Mac that belongs to someone")
        return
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
        for tries, walks in TRIES:
            board(f"try {tries or 'none'}", lambda tries=tries, walks=walks: attempt(broker, chats, tries, walks.split()))
    finally:
        broker.stop()


def opens(app, name):
    app.click("project-row", name, 60)
    app.see("composer", 20)
    time.sleep(3)


def attempt(broker, chats, tries, walks):
    name, chat = tries or "none", chats["Many notes"]
    ask = lambda words="nine lines": broker.say(chat, f"Tell me in {words}.")
    with App(broker, FEED_LOG="1", FEED_TRY=tries) as app:
        try:
            opens(app, "Many notes")
            film(app, f"try{name}", 8, ask)
            if "up" in walks:
                wheel(app, 4, 40)
                film(app, f"up{name}", 8, ask)
            if "send" in walks:
                app.write("composer", "Tell me in nine lines.", headed=True)
                app.see("send")
                film(app, f"send{name}", 8, ("send", ""))
            if "long" in walks:
                for one in ("Many notes", "Few notes"):
                    long(app, broker, chats[one], one)
        finally:
            shutil.copy(app.words, OUT / f"log-{name}.txt")


def long(app, broker, chat, name):
    opens(app, name)

    def asks(words):
        broker.say(chat, f"Tell me in {words}.")
        time.sleep(5.5)

    def three():
        for one in ("One", "Two", "Three"):
            broker.say(chat, f"{one} of three that come at once.")
        time.sleep(4)

    walk = [lambda words=words: asks(words) for words in ("nine lines", "a whole page", "many pages")]
    film(app, "long" + name.replace(" ", ""), 28, *walk, three)
