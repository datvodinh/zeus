"""The Mac pictures of the desk's own parts (design system 03, The desk): the pane's Files as dense rows, the model
picker and Project Settings as popovers from their controls, and a thread's Details in the pane. A popover is a window
of its own, so it is its board's second picture."""

import json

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

        def session(steps):
            app = mp.App(broker)
            try:
                app.see("composer", 40)
                # A popover and an open menu are windows of their own: the one that holds `what`.
                held = lambda what, s=15: mp.until(what, s, lambda: next((w for w in app.windows() if app.matches(w, id=what)), None))
                for name, step in steps:
                    mp.board(name, lambda step=step: step(mp, app, held))
            finally:
                app.quit()

        session((("dfiles", pane_files), ("model", model), ("psettings", project_settings)))
        session((("details", details),))
    finally:
        broker.stop()


def pane_files(mp, app, held):
    app.click("open-threads")
    app.see("overview")
    app.click("Files", 10, name="Files")
    app.see("file-folder", 15)
    app.shot("dfiles", settle=2)
    app.click("Threads", 10, name="Threads")


def model(mp, app, held):
    app.click("model-capsule")
    window = held("models-close")
    app.shot("model", settle=3)
    app.click("models-close", 8, window=window)


def project_settings(mp, app, held):
    """Last in its session: nothing here closes a popover, which goes with the app."""
    app.click("project-name-capsule")
    held("project-save")
    app.shot("psettings", settle=2)


def details(mp, app, held):
    chips = lambda: [x["ref_id"] for x in app.matches(id="thread-chip") + app.matches(id="connector") if x.get("ref_id")]
    mp.ad("click", app.wait("a thread to open", 20, chips)[0])
    app.see("thread-feed")
    app.click("thread-more")
    app.click("toggle-details", 8, window=held("toggle-details", 8))
    app.see("thread-inspector", 8)
    app.shot("details", settle=2)
    app.click("details-close")
