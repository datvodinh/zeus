"""Before there is anything: claiming the broker, signing in, the first machine, and a workspace without a project."""

from app import App
from broker import Broker
from tool import board


def first():
    new = Broker(owned=False)
    try:
        board("noOwner", lambda: opened(new, "no-owner", "noOwner"))
        board("welcome", lambda: opened(new, "claim-passkey", "welcome", E2E_SETUP=new.setup))
    finally:
        new.stop()
    broker = Broker()
    try:
        board("signin", lambda: opened(broker, "passkey-signin", "signin", E2E_COOKIE=""))
        board("firstMachine", lambda: machine(broker))
        broker.onboarded()
        board("firstRun", lambda: empty(broker))
    finally:
        broker.stop()


def opened(broker, id, name, **extra):
    with App(broker, **extra) as app:
        app.see(id, 40)
        app.shot(name, 3)


def machine(broker):
    with App(broker) as app:
        app.see("pair", 40)
        app.shot("firstMachine", 3)
        app.click("add-first-machine")
        app.held("command")
        app.shot("firstMachineSheet", 2)


def empty(broker):
    with App(broker) as app:
        app.see("first-run", 40)
        app.shot("firstRun", 3)
        for button, name in (("side-inbox", "inboxEmpty"), ("side-schedules", "agendaEmpty"), ("side-machines", "machinesEmpty")):
            board(name, lambda button=button, name=name: (app.click(button), app.shot(name, 2)))
