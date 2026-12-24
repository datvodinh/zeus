"""The menu bar's panel: with a question and threads at work, then quiet.

The run may not click the status item, so the app is started with E2E_MENU_BAR_WINDOW=1 (Debug builds only), which also
opens the same content (`MacMenuBar`) in a plain window of the app's own. The icon and the Dock badge are drawn by the
system outside the app's windows: no picture here takes them.
"""

from app import App
from broker import Broker


def menubar(broker):
    panel(broker, "menubar", ("menubar-question", "menubar-working"))
    quiet = Broker()
    try:
        quiet.onboarded()
        panel(quiet, "menubarQuiet", ("menubar-quiet",))
    finally:
        quiet.stop()


def panel(broker, name, holds):
    with App(broker, E2E_MENU_BAR_WINDOW="1") as app:
        for one in holds:
            app.held(one, 60)
        # The window takes the height of what it holds.
        app.shot(name, 3, app.held("menubar-open", 40))
