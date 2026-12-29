"""What opens in a window of its own: a change, a file, an artifact and a live screen."""

from app import boards
from flows.desk import billing, outputs, overview


def windows(broker):
    for name, step in (("changeWindow", change), ("fileWindow", file), ("artifactWindow", artifact), ("live", live)):
        boards(broker, billing, ((name, lambda app, name=name, step=step: opened(app, name, step)),))
    boards(broker, lambda app: app.click("side-machines", seconds=60), (("threadFromScreen", back),))


def opened(app, name, step):
    """The new window is the one that is not the app's first."""
    overview(app)
    ready = step(app)
    page = app.held("page-window")
    app.see(ready, 30, page)
    app.shot(name, 4, page)


def change(app):
    app.click("thread-card", "Rename the pay button")
    app.click("pull-row")
    app.click("expand")
    return "diff-line"


def file(app):
    outputs(app)
    app.click("file-row", "refund-plan")
    app.click("file-window")
    return "file-markdown"


def artifact(app):
    app.click("overview-files")
    app.click("artifact-open", "Launch shots")
    app.click("artifact-window")
    return "artifact-viewer"


def live(app):
    app.click("thread-card", "Check the checkout screen")
    app.click("open-screen")
    return "live-frame"


def back(app):
    """From a screen's window to its thread: the main window opens the project and the thread at once."""
    app.click("machine-card", "linux-02")
    app.click("machine-screen")
    page = app.held("page-window")
    app.see("live-frame", 30, page)
    app.click("desktop-thread", window=page)
    app.see("thread-capsule", 20)
    app.see("thread-feed", 5)
    app.shot("threadFromScreen", 3)
