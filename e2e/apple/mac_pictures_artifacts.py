"""The Mac pictures of artifacts (docs/product/artifacts.md): the cards in the chat, the row on the pane's Overview,
See all, a doc, a page and what its sandbox keeps, then the page filling the window."""

TESTS = "Artifacts/ArtifactsTests.swift"


def ended(broker, project, title):
    threads = (broker.do({"threadList": {"project": project}}).get("threads") or {}).get("threads") or []
    t = next((t for t in threads if t.get("title") == title), None)
    return t is not None and not t.get("active") and bool(t.get("latest"))


def artifacts(m):
    """`m` is mac_pictures: a plan and a release board, each published by a thread of its own."""
    broker = m.Broker()
    try:
        p = broker.project("Billing web")
        m.call(f"/broker/{broker.id}/coordinator", {"scenario": m.scenario("coordinator", TESTS)})
        broker.machine("linux-01", script=m.scenario("boards", TESTS))
        for start in ("start: plan", "start: board"):
            broker.do({"chatSend": {"project": p, "text": start}})
            m.until(f"{start} to end its turn", 120, lambda s=start: ended(broker, p, s))
        app = m.App(broker)
        try:
            def open_(label):
                refs = lambda: [x["ref_id"] for x in app.matches(id="artifact-preview") if (x.get("name") or "").startswith(label)
                                and x.get("ref_id")]
                m.ad("click", app.wait(label, 20, refs)[0])
                app.see("artifact-viewer")

            def row():
                if not app.matches(id="overview"):
                    app.click("open-threads")
                app.see("artifacts-row")
                app.shot("arow", settle=3)

            def see_all():
                app.click("artifacts-all")
                app.see("artifacts-screen")
                app.shot("aall", settle=3)

            def doc():
                open_("Open Q4 plan")
                app.see("artifact-doc")
                app.shot("adoc", settle=3)
                app.click("thread-back")

            def page():
                open_("Open Release board")
                app.see("artifact-sandbox")
                app.shot("apage", settle=4)
                app.tree("apage")
                import json, subprocess, time

                def probe(tag):
                    for name in ("2 of 4 done", "Release 1.6", "Refunds", "Totals fixed"):
                        m.note(f"probe {tag} name={name!r}: {len(app.matches(name=name))}")
                    m.note(f"probe {tag} frame: {len(app.matches(id='artifact-frame'))}")
                    full = m.ad("snapshot", *app.scope(app.window), "--timeout-ms", "20000", check=False)
                    (m.OUT / f"apage-full-{tag}-{m.LOOK}.json").write_text(json.dumps(full, indent=1))

                probe("back")
                subprocess.run(["open", str(m.APP)], check=False)
                subprocess.run(["osascript", "-e", f'tell application "System Events" to set frontmost of (first process whose unix id is {app.pid}) to true'], check=False)
                time.sleep(6)
                app.shot("apagefront", settle=2)
                probe("front")

            def about():
                app.click("artifact-sandbox")
                m.until("the sandbox's sheet", 20, lambda: any(app.matches(w, id="artifact-about") for w in app.windows()))
                app.shot("aabout", settle=2)
                sheet = next(w for w in app.windows() if app.matches(w, id="artifact-about"))
                app.click("artifact-about-done", 8, window=sheet)

            def filled():
                app.click("artifact-fill")
                app.see("Back to the Pane", 10, name="Back to the Pane")
                app.shot("afill", settle=3)
                app.click("Back to the Pane", 10, name="Back to the Pane")

            app.see("artifact-card", 60)
            app.shot("achat", settle=3)
            for name, step in (("arow", row), ("aall", see_all), ("adoc", doc), ("apage", page), ("aabout", about), ("afill", filled)):
                m.board(name, step)
        finally:
            app.quit()
    finally:
        broker.stop()
