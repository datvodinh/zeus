"""A project's chat and its pane: threads, a thread with its plan and details, files, schedules and a change, then what
opens over them. A popover's own window takes no press, so each one ends its session."""

import time

from app import App, boards
from tool import board, look, note


def billing(app):
    """The project whose chat has everything, a question in the place of its message box among it."""
    app.click("project-row", "Billing web", 60)
    app.see("question", 40)


def run(broker, steps, **extra):
    boards(broker, billing, steps, **extra)


def desk(broker):
    run(broker, (("chat", chat), ("threads", threads), ("thread", thread), ("threadKept", kept), ("plan", plan), ("threadScreen", screen),
                 ("threadFailed", failed), ("files", files), ("folder", folder), ("file", file), ("projectSchedules", schedules), ("change", change),
                 ("artifact", artifact), ("newThread", new_thread)))
    run(broker, (("palette", palette),))
    run(broker, (("projectSettings", project_settings),))
    run(broker, (("model", model),))
    run(broker, (("newProject", new_project),))
    run(broker, (("newSchedule", new_schedule),))
    run(broker, (("details", details),), E2E_THREAD_DETAILS="1")
    if look[0] == "dark":
        board("again", lambda: again(broker))


def again(broker):
    """The next start opens the project you were in, though it is not the first of the list."""
    with App(broker) as app:
        name = app.see("project-row", 60)[-1]["name"].split(",")[0]
        app.click("project-row", name)
        time.sleep(3)
    with App(broker, E2E_KEEP_CACHE="1") as app:
        opened = lambda: [m["name"] for m in app.matches("project-name-capsule") if name in (m.get("name") or "")]
        note(f"again: a new start opened {app.wait('the project of before', 20, opened)[0]}")


def overview(app):
    """The pane on the project's own pages: back from what is open in it, a step at a time."""
    for _ in range(4):
        if not app.matches("pane-back"):
            break
        app.click("pane-back")
        time.sleep(0.8)
    if not app.matches("overview"):
        app.click("open-threads")
    app.see("overview")


def chat(app):
    app.shot("chat", 3)
    app.tree("chat")


def threads(app):
    overview(app)
    app.shot("threads", 2)
    app.tree("threads")


def thread(app):
    overview(app)
    app.click("thread-card", "Prepare refunds")
    app.see("thread-feed")
    app.shot("thread", 3)
    app.tree("thread")


def kept(app):
    """The thread beside a chat is there again after another project."""
    app.click("project-row", "Docs site")
    app.until("the other project's pane", 10, lambda: not app.matches("thread-feed"))
    app.click("project-row", "Billing web")
    app.see("thread-feed", 5)
    app.shot("threadKept", 1)


def plan(app):
    app.click("thread-capsule", seconds=5)
    app.see("plan-panel", 8)
    app.shot("plan")
    app.click("plan-close")


def screen(app):
    overview(app)
    app.click("thread-card", "Check the checkout screen")
    app.see("open-screen")
    app.shot("threadScreen", 3)


def failed(app):
    overview(app)
    app.click("thread-card", "Match the receipts")
    app.see("thread-failed")
    app.shot("threadFailed", 2)


def files(app):
    """A project keeps the list it has open, whichever another one shows meanwhile."""
    overview(app)
    app.click("overview-files")
    app.see("files-root")
    app.shot("files", 2)
    app.click("project-row", "Docs site")
    app.until("the other project's list", 10, lambda: not app.matches("files-root"))
    app.click("project-row", "Billing web")
    app.see("files-root", 5)


def outputs(app):
    """The folder of what the threads made, from the project's Files."""
    app.click("overview-files")
    app.click("file-folder", "Outputs")
    app.see("files-folder")


def folder(app):
    overview(app)
    outputs(app)
    app.shot("folder", 1.5)


def file(app):
    overview(app)
    outputs(app)
    app.click("file-row", "refund-plan")
    app.see("file-viewer")
    app.shot("file", 3)


def schedules(app):
    overview(app)
    app.click("overview-schedules")
    app.see("schedule-row")
    app.shot("projectSchedules", 2)


def change(app):
    overview(app)
    app.click("overview-threads")
    app.click("thread-card", "Rename the pay button")
    app.click("pull-row")
    app.see("diff-line")
    app.shot("change", 3)
    app.tree("change")


def artifact(app):
    overview(app)
    app.click("overview-files")
    app.click("artifact-open", "Launch shots")
    app.see("artifact-viewer")
    app.shot("artifact", 3)


def new_thread(app):
    overview(app)
    app.click("overview-threads")
    app.click("new-thread")
    app.see("new-thread-page")
    app.shot("newThread", 2)


def palette(app):
    app.click("side-search")
    app.see("palette-field")
    app.shot("palette", 2)
    app.write("palette-field", "refund")
    app.shot("paletteFound", 3)


def project_settings(app):
    app.click("project-name-capsule")
    app.held("project-instructions")
    app.shot("projectSettings", 2)


def model(app):
    """The picker belongs to the message box, which the question gives its place."""
    app.click("question-fold")
    app.click("model-capsule")
    app.held("model-list")
    app.shot("model", 3)


def new_project(app):
    app.click("new-project")
    app.held("project-name")
    app.shot("newProject", 3)


def new_schedule(app):
    overview(app)
    app.click("overview-schedules")
    app.click("new-schedule")
    app.held("schedule-what")
    app.shot("newSchedule", 2)


def details(app):
    overview(app)
    app.click("thread-card", "Prepare refunds")
    app.see("details")
    app.shot("details", 2)
