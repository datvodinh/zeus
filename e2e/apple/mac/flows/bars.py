"""The bars at the top: the buttons of the three columns on one line, the project's name in line with the words of its
chat, and what ends under them. The trees beside the pictures say where everything stands."""

import time

from app import boards
from flows.desk import billing, overview
from flows.films import film, key, mouse, top, wheel
from tool import HOSTED, look, note

# Keys as the keyboard numbers them, and the two that are held with them.
ESCAPE, FULL = 53, 3
CONTROL, COMMAND = 1 << 18, 1 << 20


def bars(broker):
    boards(broker, billing, (("barsClosed", closed), ("barsList", listed), ("barsUnder", under), ("barsThread", thread), ("barsHidden", hidden),
                             ("barsMove", move), ("barsClicks", clicks)))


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
    app.see("side-projects")
    taken(app, "barsBack")


def move(app):
    if look[0] == "dark" and HOSTED:
        film(app, "bars", 9, ("open-threads", ""), ("open-threads", ""), ("hide-sidebar", ""), ("show-sidebar", ""))


def clicks(app):
    """The bars lie under the window's title bar, which macOS makes a window of its own in full screen. A click has to reach
    the buttons through both."""
    if look[0] != "dark" or not HOSTED:
        return
    for place in ("window", "full screen"):
        if place == "full screen":
            key(FULL, CONTROL | COMMAND)
            time.sleep(4)
            app.shot("barsFull", 1)
            app.tree("barsFull")
        for id, then in (("hide-sidebar", "show-sidebar"), ("show-sidebar", "hide-sidebar"), ("side-search", "palette-field")):
            mouse(app, id)
            app.see(then, 10)
            time.sleep(1)
        key(ESCAPE)
        time.sleep(1)
        says = lambda: [m.get("name") for m in app.matches("open-threads")]
        before = says()
        mouse(app, "open-threads")
        app.until("the pane to turn", 10, lambda: says() != before)
        time.sleep(1)
        note(f"bars: a click reaches every button in the {place}")
    film(app, "menu", 9, lambda: top(app), lambda: mouse(app, "open-threads"), lambda: top(app), lambda: mouse(app, "open-threads"))
    key(FULL, CONTROL | COMMAND)
    time.sleep(3)
