"""What opens in a window of its own: a change, a file, an artifact and a live screen."""

from app import boards
from flows.desk import billing, overview


def windows(broker):
    for name, step in (("changeWindow", change), ("fileWindow", file), ("artifactWindow", artifact), ("live", live)):
        boards(broker, billing, ((name, lambda app, name=name, step=step: opened(app, name, step)),))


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
    app.click("overview-files")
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
