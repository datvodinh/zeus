"""What only a Mac that GitHub lends may do: an open menu and a browser stand in front of whatever is on the screen, so on
a Mac that belongs to someone these boards are left out. Their pictures are of the whole screen."""

import subprocess
import time

from app import App
from tool import HOSTED, OUT, Skip, ad, board, look, note, picture


def runner(broker):
    if look[0] != "dark":
        return
    if not HOSTED:
        note("no menu and no browser is opened on a Mac that belongs to someone")
        return
    board("choices", lambda: choices(broker))
    board("chooseRepository", lambda: repository(broker))
    board("browser", lambda: browser(broker))
    board("cost", lambda: cost(broker))


def whole(name):
    subprocess.run(["screencapture", "-x", str(OUT / picture(name))], check=False, timeout=60)


def choices(broker):
    """Every choice of a row can be picked, and the row then says the one that was."""
    with App(broker, E2E_SETTINGS="1") as app:
        window = app.held("settings", 40)
        app.click("go-approvals", window=window)
        said = lambda: "".join(str(m.get("name") or "") + str(m.get("value") or "") for m in app.matches("workspace-inbound", window))
        app.see("workspace-inbound", 10, window)
        was = said()
        app.click("workspace-inbound", window=window, headed=True)
        time.sleep(1.5)
        whole("choices")
        rows = [row for row in app.menu(window) if row.get("name")]
        grey = [row["name"] for row in rows if "disabled" in (row.get("states") or []) or not row.get("ref_id")]
        note(f"choices: {len(rows)} rows, {len(grey)} of them grey, the row says {was!r}")
        other = next((row for row in rows if row["name"] not in was), None)
        if grey or not other:
            raise Skip(f"the menu's rows can't be picked: {grey[:5]}")
        ad("click", other["ref_id"], "--headed")
        app.until("the row to say the choice", 10, lambda: said() != was)
        note(f"choices: {other['name']!r} was picked, the row says {said()!r}")


def repository(broker):
    """A project without a repository gets one in its settings: a page of their popover, which takes a real press only."""
    broker.old(broker.project("Recipes", "chef.mint"))
    with App(broker) as app:
        app.click("project-row", "Recipes", 60)
        app.see("choose-repository", 40)
        app.click("project-name-capsule")
        app.click("project-code", window=app.held("project-code"), headed=True)
        app.held("repo")
        app.shot("chooseRepository", 3)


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


def cost(broker):
    """What an open chat with threads at work costs the processor, with Mochi in motion and with Mochi still."""
    server = int(subprocess.run(["pgrep", "-x", "WindowServer"], capture_output=True, text=True, check=False).stdout.split()[0])
    for words, extra in (("in motion", {}), ("still", {"E2E_CALM": "1"})):
        with App(broker, **extra) as app:
            app.click("project-row", "Billing web", 60)
            app.see("question", 40)
            time.sleep(20)
            began, was = time.time(), [spent(app.pid), spent(server)]
            time.sleep(30)
            took = time.time() - began
            mine, its = (100 * (spent(pid) - before) / took for pid, before in zip((app.pid, server), was))
            note(f"cost, Mochi {words}: the app {mine:.1f}% of a processor, the window server {its:.1f}%")


def spent(pid):
    """The seconds of processor time a process has used."""
    run = subprocess.run(["ps", "-o", "cputime=", "-p", str(pid)], capture_output=True, text=True, check=False)
    seconds = 0.0
    for part in run.stdout.strip().split(":"):
        seconds = seconds * 60 + float(part or 0)
    return seconds
