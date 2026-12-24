"""The Settings window, one picture a page. The run may not open menus or press Command comma, so the app is started with
E2E_SETTINGS=1 (Debug builds only), which opens the window at launch."""

from app import App
from tool import board

PAGES = ("accounts", "appearance", "notifications", "approvals", "network", "backup", "advanced")


def settings(broker):
    with App(broker, E2E_SETTINGS="1") as app:
        window = app.held("settings", 40)

        def open_page(page):
            app.click(f"go-{page}", window=window, seconds=10)
            app.see(f"settings-{page}", 10, window)
            app.shot(f"settings{page.title()}", 1.5, next(w for w in app.windows() if w["id"] == window["id"]))

        for page in PAGES:
            board(f"settings{page.title()}", lambda page=page: open_page(page))
