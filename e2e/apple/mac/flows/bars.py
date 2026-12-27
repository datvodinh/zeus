"""The bars at the top: the buttons of the three columns on one line, the project's name over the middle of its chat, and
what scrolls under them. The trees beside the pictures say where everything stands."""

import time

from app import boards
from flows.desk import billing, overview
from flows.films import film, wheel
from tool import HOSTED, look, note


def bars(broker):
    boards(broker, billing, (("barsClosed", closed), ("barsList", listed), ("barsUnder", under), ("barsThread", thread), ("barsHidden", hidden),
                             ("barsMove", move)))


def taken(app, name):
    app.shot(name, 1.5)
    app.tree(name)


def closed(app):
    if app.matches("overview"):
        app.click("open-threads")
    taken(app, "barsClosed")


def listed(app):
    overview(app)
    taken(app, "barsList")


def scrolls(app, name, across):
    if not HOSTED:
        note("nothing turns a wheel on a Mac that belongs to someone")
        return
    for step in range(1, 6):
        wheel(app, 1, 45, across)
        app.shot(f"{name}{step}", 0.5)
    wheel(app, 40, 6000, across)
    taken(app, f"{name}Top")


def under(app):
    scrolls(app, "barsUnder", 0.4)


def thread(app):
    overview(app)
    app.click("thread-card", "Prepare refunds")
    app.see("thread-feed")
    taken(app, "barsThread")
    scrolls(app, "barsThread", 0.85)


def hidden(app):
    app.click("hide-sidebar")
    app.see("show-sidebar")
    time.sleep(1)
    taken(app, "barsHidden")
    app.click("show-sidebar")
    app.see("side-inbox")
    taken(app, "barsBack")


def move(app):
    if look[0] == "dark" and HOSTED:
        film(app, "bars", 9, ("open-threads", ""), ("open-threads", ""), ("hide-sidebar", ""), ("show-sidebar", ""))
