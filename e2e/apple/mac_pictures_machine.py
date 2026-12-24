"""The Mac picture of Add a Machine: Machines, then its plus pressed by ref (as New Project's is), the sheet with its
command once the broker has made one; and a worker's Details, with the settings its page changes."""


def add_machine(mp):
    broker = mp.Broker()
    try:
        broker.seed()
        app = mp.App(broker)
        try:
            app.click("side-machines", 40)
            app.see("machine-card")
            app.click("add-machine", 10)
            # The sheet is a window of its own on the Mac; its command comes from the broker after it opens.
            mp.until("the pairing command", 30, lambda: any(app.matches(w, id="command") for w in app.windows()))
            app.shot("addmachine", settle=2)
        finally:
            app.quit()
        mp.board("worker", lambda: worker(mp, broker))
    finally:
        broker.stop()


def worker(mp, broker):
    # An app of its own: choosing Machines in the sidebar does not leave a page that is open in it.
    app = mp.App(broker)
    try:
        app.click("side-machines", 40)
        app.click("machine-card")
        app.click("machine-details")
        try:
            app.see("setting-editor", 10)
        except mp.Skip:
            # A press while the page still slides in is lost.
            app.click("machine-details")
        for row in ("setting-editor", "setting-idle", "checkout-add"):
            app.see(row)
        app.shot("worker")
        app.tree("worker")
    finally:
        app.quit()
