"""The Inbox and the Agenda, with what their pane shows."""

from app import App
from tool import board


def places(broker):
    with App(broker) as app:
        for name, step in (("inbox", inbox), ("agenda", agenda), ("schedule", schedule), ("run", run)):
            board(name, lambda step=step: step(app))


def inbox(app):
    app.click("side-inbox", seconds=60)
    app.see("inbox-list")
    app.shot("inbox", 3)
    app.tree("inbox")


def agenda(app):
    app.click("side-schedules")
    app.see("agenda-row")
    app.shot("agenda", 3)
    app.tree("agenda")


def schedule(app):
    app.click("agenda-row", "Nightly backup")
    app.see("schedule-detail")
    app.shot("schedule", 2)


def run(app):
    app.click("run-row")
    app.see("run-log")
    app.shot("run", 2)
