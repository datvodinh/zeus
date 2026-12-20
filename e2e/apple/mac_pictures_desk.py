"""The Mac pictures of the desk's own parts (design system 03, The desk): the pane's Files as dense rows, the model
picker and Project Settings as popovers from their controls, and a thread's Details in the pane."""

import json
import time

FILES = json.dumps({
    "rules": [
        {
            "match": ["chat.message", "seed files"],
            "steps": [
                {"mcp": "files_write", "args": {"path": "outputs/currency-fix-plan.md", "text": "# Currency fix plan\n"}},
                {"mcp": "files_write", "args": {"path": "outputs/refunds.csv", "text": "customer,amount\nAcme,812.40\n"}},
                {"mcp": "files_write", "args": {"path": "invoices/october.md", "text": "# October\n"}},
                {"mcp": "files_write", "args": {"path": "notes.md", "text": "Refunds go out on Friday.\n"}},
                {"mcp": "post_message", "args": {"text": "Done. The plan and the refunds are in Outputs."}},
            ],
        },
        {"match": ["New event"], "steps": [{"sleep_ms": 1}]},
    ]
})


def desk(mp):
    broker = mp.Broker()
    try:
        p = broker.seed()
        broker.do({"chatSend": {"project": p, "text": "start: fix the double submit"}})
        threads = lambda: (broker.do({"threadList": {"project": p}}).get("threads") or {}).get("threads")
        mp.until("the thread", 60, threads)
        mp.call(f"/broker/{broker.id}/coordinator", {"scenario": FILES})
        broker.do({"chatSend": {"project": p, "text": "seed files"}})
        files = lambda: (broker.do({"filesList": {"project": p, "recursive": True}}).get("files") or {}).get("files") or []
        mp.until("the files", 60, lambda: len(files()) >= 4)

        def session(steps, extra=None):
            app = mp.App(broker, extra)
            try:
                row = lambda: [x["ref_id"] for x in app.matches(id="project-row") if "Billing web" in (x.get("name") or "")]
                mp.ad("click", app.wait("the project's row", 40, row)[0])
                app.see("composer", 40)
                # A popover is a window of its own: the window that holds `what`.
                held = lambda what, s=15: mp.until(what, s, lambda: next((w for w in app.windows() if app.matches(w, id=what)), None))
                for name, step in steps:
                    mp.board(name, lambda step=step: step(mp, app, held))
            finally:
                app.quit()

        session((("dfiles", pane_files), ("model", model)))
        session((("psettings", project_settings),))
        session((("details", details),), {"E2E_THREAD_DETAILS": "1"})
    finally:
        broker.stop()


def pane_files(mp, app, held):
    for _ in range(3):
        if app.matches(id="overview"):
            break
        app.click("open-threads")
        time.sleep(2)
    app.see("overview", 10)
    app.click("Files", 10, name="Files")
    app.see("file-folder", 15)
    app.shot("dfiles", settle=2)
    app.click("Threads", 10, name="Threads")


def model(mp, app, held):
    """Last in its session: a popover's own window takes no press, so it stays open until the app quits."""
    app.click("model-capsule")
    held("models-close")
    app.shot("model", settle=3)


def project_settings(mp, app, held):
    app.click("project-name-capsule")
    held("project-save")
    app.shot("psettings", settle=2)


def details(mp, app, held):
    """The launch asked for Details with the thread (`E2E_THREAD_DETAILS`), since the ··· menu cannot be opened here."""
    chips = lambda: [x["ref_id"] for x in app.matches(id="thread-chip") + app.matches(id="connector") if x.get("ref_id")]
    mp.ad("click", app.wait("a thread to open", 20, chips)[0])
    held("thread-inspector", 20)
    app.shot("details", settle=2)
