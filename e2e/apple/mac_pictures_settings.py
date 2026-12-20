"""The Mac pictures of the Settings window: its General tab, then its Appearance tab.

The run may not open menus or press Command comma, so the app is started with E2E_SETTINGS=1 (DEBUG builds only),
which opens the Settings window at launch.
"""

import time


def settings(mp):
    broker = mp.Broker()
    try:
        app = mp.App(broker, {"E2E_SETTINGS": "1"})
        try:
            holds = lambda: next((w for w in app.windows() if app.matches(w, id="default-model")), None)
            window = mp.until("the Settings window", 40, holds)

            def shot(board, settle=1.5):
                time.sleep(settle)
                path = mp.OUT / mp.picture(board)
                if mp.ad("screenshot", *app.scope(window), str(path), check=False).get("ok"):
                    mp.note(f"picture: {path.name} {window.get('bounds')}")

            shot("settings")
            app.click("Appearance", 10, window=window, name="Appearance")
            mp.until("Appearance's rows", 10, lambda: app.matches(window, id="text-size"))
            shot("settings-appearance")
        finally:
            app.quit()
    finally:
        broker.stop()
