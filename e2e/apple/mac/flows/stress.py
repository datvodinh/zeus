"""Throwaway: does the window still settle when pages open in a pane that is closed? Counts the constraint passes of one turn."""

from app import App
from tool import Skip, note

BARS = ["-AppleShowScrollBars", "Always"]
SETTINGS = (("shipped", {}, []), ("bars", {}, BARS), ("slides", {"E2E_PROBE_SLIDES": "1"}, []), ("before", {"E2E_PROBE_SLIDES": "1"}, BARS))
HEIGHTS = (800, 905, 840, 700, 800, 1000)


def stress(broker):
    for name, env, args in SETTINGS:
        most, ends = [], 0
        for i, high in enumerate(HEIGHTS):
            extra = {**env, "E2E_LAYOUT_PROBE": "1", "E2E_WINDOW": f"1280x{high}"}
            one = start(broker, f"{name}-{i}-{high}", details, args, E2E_MACHINE_DETAILS="1", **extra)
            most.append(one[0])
            ends += one[1]
        for i in range(3):
            one = start(broker, f"{name}-bare-{i}", details, args, E2E_MACHINE_DETAILS="1", **env)
            ends += one[1]
        for i, high in enumerate((800, 905)):
            one = start(broker, f"{name}-chat-{i}", chat, args, E2E_LAYOUT_PROBE="1", E2E_WINDOW=f"1280x{high}", **env)
            most.append(one[0])
            ends += one[1]
        note(f"STRESS {name}: most passes {most}, ended by itself {ends} times")


def start(broker, name, steps, args, **extra):
    """One start of the app; returns the most passes it wrote and whether it ended by itself."""
    app = None
    try:
        with App(broker, args=args, keep=name, **extra) as app:
            steps(app)
    except Skip as e:
        note(f"stress {name}: {e}")
    if app is None:
        return -1, 0
    said = app.words.read_text(errors="replace") if app.words.exists() else ""
    most = max([int(line.split()[-1]) for line in said.splitlines() if line.startswith("PROBE most ")] or [0])
    ended = "Terminating app" in said
    note(f"stress {name}: most {most}, ended {ended}")
    return most, int(ended)


def close(app):
    app.click("open-threads", "Hide")
    app.until("the pane to close", 10, lambda: any("Show" in (m.get("name") or "") for m in app.matches("open-threads")))


def details(app):
    app.click("side-machines", seconds=60)
    app.click("machines-tab-machines")
    for name in ("mac-studio", "linux-02", "mac-studio", "windows-pc"):
        app.click("machine-card", name)
        app.see("machine-about", 20)
        close(app)


def chat(app):
    """A thread opened from the chat while the pane is closed, then a file's wide pane."""
    app.click("project-row", "Billing web", 60)
    app.see("question", 40)
    for name in ("Prepare refunds", "Check the checkout screen", "Match the receipts", "Prepare refunds", "Rename the pay button"):
        app.click("thread-chip", name)
        app.see("thread-capsule")
        close(app)
    for _ in range(3):
        app.click("open-threads", "Show")
        app.click("pane-back")
        close(app)
    app.click("open-threads", "Show")
    for _ in range(8):
        if not app.matches("pane-back"):
            break
        app.click("pane-back")
    app.click("overview-files")
    for _ in range(4):
        app.click("file-row", "refund-plan")
        app.see("file-viewer")
        app.click("pane-back")
        app.see("files-list")
