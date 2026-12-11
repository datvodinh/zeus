"""The Mac pictures of the menu bar's window: quiet, then with a question and a thread working.

The run may not click the status item, so the app is started with E2E_MENU_BAR_WINDOW=1 (Debug builds only), which
also opens the same content (`MacMenuBar`) in a plain window of the app's own. The icon and the Dock badge are drawn
by the system outside the app's windows: no picture here takes them (M.1 in the project's test checklist).
"""

import time


def menu_bar(mp):
    broker = mp.Broker()
    try:
        billing = broker.seed()
        app = mp.App(broker, {"E2E_MENU_BAR_WINDOW": "1"})
        try:
            holds = lambda: next((w for w in app.windows() if app.matches(w, id="menubar-open")), None)
            window = mp.until("the menu bar window", 40, holds)

            def shot(board, settle=1.5):
                time.sleep(settle)
                path = mp.OUT / mp.picture(board)
                if mp.ad("screenshot", *app.scope(window), str(path), check=False).get("ok"):
                    mp.note(f"picture: {path.name} {window.get('bounds')}")

            mp.board("menubar-quiet", lambda: app.see("menubar-quiet", 20, id="menubar-quiet"))
            shot("menubar-quiet")
            broker.do({"chatSend": {"project": billing, "text": "which account"}})
            broker.do({"chatSend": {"project": broker.docs, "text": "start: fix the double submit"}})
            mp.until("a question in the menu bar", 60, lambda: app.matches(window, id="menubar-question"))
            mp.board("menubar-working", lambda: mp.until("a thread working", 30, lambda: app.matches(window, id="menubar-working")))
            # The window takes the height of what it holds.
            window = mp.until("the menu bar window", 10, holds)
            shot("menubar", settle=2)
        finally:
            app.quit()
    finally:
        broker.stop()
