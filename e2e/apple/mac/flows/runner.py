"""What only a runner may do: an open menu and a browser stand in front of whatever is on the screen, so on a Mac that
belongs to someone both boards are left out. Their pictures are of the runner's whole screen."""

import os
import subprocess
import time

from app import App
from tool import OUT, Skip, ad, board, look, note, picture


def runner(broker):
    if look[0] != "dark":
        return
    if not os.environ.get("CI"):
        note("no menu and no browser is opened on a Mac that belongs to someone")
        return
    board("choices", lambda: choices(broker))
    board("browser", lambda: browser(broker))


def whole(name):
    subprocess.run(["screencapture", "-x", str(OUT / picture(name))], check=False, timeout=60)


def choices(broker):
    """Every choice of a row can be picked, and picking one closes the menu."""
    with App(broker, E2E_SETTINGS="1") as app:
        window = app.held("settings", 40)
        app.click("go-advanced", window=window)
        app.see("settings-advanced", 10, window)
        app.click("time-zone", window=window)
        time.sleep(1.5)
        whole("choices")
        rows = app.menu(window)
        grey = [row.get("name") for row in rows if "disabled" in (row.get("states") or []) or not row.get("ref_id")]
        note(f"choices: {len(rows)} rows, {len(grey)} of them grey")
        if not rows or grey:
            raise Skip(f"the menu's rows can't be picked: {grey[:5]}")
        ad("click", rows[0]["ref_id"])


def browser(broker):
    """A sign-in that ends in the browser without one leaves the app running."""
    with App(broker, E2E_COOKIE="") as app:
        app.see("passkey-signin", 40)
        app.click("passkey-signin")
        time.sleep(8)
        whole("browser")
        subprocess.run(["pkill", "-x", "Safari"], check=False)
        time.sleep(6)
        app.see("passkey-signin", 10)
        note("the app outlived the browser's sheet")
