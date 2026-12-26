"""Machines, agents and connections with their pages, a machine's Details, and the sheets that add one."""

from app import boards


def machines(broker):
    begin = lambda app: app.click("side-machines", seconds=60)
    boards(broker, begin, (("machines", grid), ("machine", machine), ("agents", agents), ("agent", agent), ("connections", connections),
                           ("connection", connection), ("addMachine", lambda app: add(app, broker))))
    boards(broker, begin, (("machineDetails", details),), E2E_MACHINE_DETAILS="1")
    boards(broker, begin, (("newConnection", new_connection),))
    boards(broker, begin, (("signIn", sign_in),))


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
    app.click("machines-tab-machines")
    app.click("machine-card", "mac-studio")
    for row in ("setting-editor", "setting-desktops", "setting-idle"):
        app.see(row, other=f"{row}-pick")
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


def sign_in(app):
    """A machine that is not signed in to an agent: the sheet with the code that machine asked for."""
    app.click("machines-tab-agents")
    app.click("agent-row", "Codex")
    app.click("agent-sign-in")
    app.held("sign-in-code", 60)
    app.shot("signIn", 3)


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
    broker.join(app.until("the command", 20, lambda: command(app, sheet)), "mac-mini")
    app.held("approve-machine", 90)
    app.shot("approve", 3)
    broker.turn_away()


def command(app, sheet):
    """The command the sheet shows, once it has its code. A text's words are its value, not its name."""
    shown = [m.get("value") or m.get("name") or "" for m in app.matches("command", sheet)]
    return next((words.strip() for words in shown if words.startswith("curl")), None)


def new_connection(app):
    app.click("machines-tab-connections")
    app.click("add-connection")
    app.held("cred-name")
    app.shot("newConnection", 2)
