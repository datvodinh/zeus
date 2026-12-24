"""Before there is anything: signing in, the first machine, and a workspace without a project."""

from app import App
from broker import Broker
from tool import board


def first():
    new = Broker(owned=False)
    try:
        with App(new) as app:
            app.see("signin", 40)
            app.shot("signin", 3)
        with App(new, E2E_SETUP=new.setup) as app:
            app.see("claim-passkey", 40)
            app.shot("welcome", 3)
    finally:
        new.stop()
    broker = Broker()
    try:
        with App(broker) as app:
            app.see("pair", 40)
            app.shot("firstMachine", 3)
            board("firstMachineSheet", lambda: sheet(app))
        broker.onboarded()
        with App(broker) as app:
            app.see("first-run", 40)
            app.shot("firstRun", 3)
            for button, name in (("side-inbox", "inboxEmpty"), ("side-schedules", "agendaEmpty"), ("side-machines", "machinesEmpty")):
                board(name, lambda button=button, name=name: (app.click(button), app.shot(name, 2)))
    finally:
        broker.stop()


def sheet(app):
    app.click("add-first-machine")
    app.held("command")
    app.shot("firstMachineSheet", 2)
