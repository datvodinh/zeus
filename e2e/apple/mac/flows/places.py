"""The Inbox and the Agenda, with what their pane shows."""

from app import boards


def places(broker):
    begin = lambda app: app.see("side-inbox", 60)
    boards(broker, begin, (("inbox", inbox), ("agenda", agenda), ("schedule", schedule), ("run", run)))


def inbox(app):
    app.click("side-inbox")
    app.click("inbox-row", "Billing web")
    app.shot("inbox", 3)
    app.tree("inbox")


def agenda(app):
    app.click("side-schedules")
    app.see("agenda-row")
    app.shot("agenda", 3)
    app.tree("agenda")


def schedule(app):
    app.click("side-schedules")
    app.click("agenda-row", "Nightly backup")
    app.see("schedule-detail")
    app.shot("schedule", 2)


def run(app):
    app.click("run-row")
    app.see("run-log")
    app.shot("run", 2)
