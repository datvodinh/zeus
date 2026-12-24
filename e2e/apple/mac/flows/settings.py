"""The Settings window, one picture a tab. The run may not open menus or press Command comma, so the app is started with
E2E_SETTINGS=1 (Debug builds only), which opens the window at launch."""

from app import App
from tool import board

TABS = ("Accounts", "Appearance", "Notifications", "Approvals", "Network", "Backup", "Advanced")


def settings(broker):
    with App(broker, E2E_SETTINGS="1") as app:
        window = app.held("settings", 40)

        def tab(name):
            app.click(name=name, window=window, seconds=10)
            app.see(f"settings-{name.lower()}", 10, window)
            app.shot(f"settings{name}", 1.5, next(w for w in app.windows() if w["id"] == window["id"]))

        for name in TABS:
            board(f"settings{name}", lambda name=name: tab(name))
