"""Machines, agents and connections with their pages, a machine's Details, and the sheets that add one."""

from app import App
from tool import board


def machines(broker):
    with App(broker) as app:
        app.click("side-machines", seconds=60)
        steps = (("machines", grid), ("machine", machine), ("agents", agents), ("agent", agent), ("connections", connections),
                 ("connection", connection), ("addMachine", lambda app: add(app, broker)))
        for name, step in steps:
            board(name, lambda step=step: step(app))
    with App(broker, E2E_MACHINE_DETAILS="1") as app:
        board("machineDetails", lambda: details(app))
    with App(broker) as app:
        board("newConnection", lambda: new_connection(app))


def grid(app):
    app.click("machines-tab-machines")
    app.see("machine-card")
    app.shot("machines", 4)
    app.tree("machines")


def machine(app):
    app.click("machine-card", "mac-studio")
    app.see("machine-detail")
    app.shot("machine", 3)
    app.tree("machine")


def details(app):
    app.click("side-machines", seconds=60)
    app.click("machines-tab-machines")
    app.click("machine-card", "mac-studio")
    for row in ("setting-editor", "setting-desktops", "setting-idle-pick", "checkout-add"):
        app.see(row)
    app.shot("machineDetails", 2)
    app.tree("machineDetails")


def agents(app):
    app.click("machines-tab-agents")
    app.see("agent-row")
    app.shot("agents", 3)


def agent(app):
    app.click("agent-row", "Claude")
    app.see("agent-detail")
    app.shot("agent", 2)


def connections(app):
    app.click("machines-tab-connections")
    app.see("connection-row")
    app.shot("connections", 2)


def connection(app):
    app.click("connection-row", "stripe")
    app.see("connection-detail")
    app.shot("connection", 2)


def add(app, broker):
    """The sheet with its command, then with the machine that ran it."""
    app.click("machines-tab-machines")
    app.click("add-machine")
    sheet = app.held("command", 30)
    app.shot("addMachine", 3)
    command = (app.matches("command", sheet)[0].get("name") or "").strip()
    broker.pair(command, "mac-mini")
    app.held("approve-machine", 90)
    app.shot("approve", 3)


def new_connection(app):
    app.click("side-machines", seconds=60)
    app.click("machines-tab-connections")
    app.click("add-connection")
    app.held("cred-name")
    app.shot("newConnection", 2)
