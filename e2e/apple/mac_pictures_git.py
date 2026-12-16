"""The Mac pictures of Git in the chat (design system 55): chips, the pull request in the pane, Merge, the diff window."""

PATCH = """@@ -44,7 +44,8 @@ refundTotal(invoice)
   const lines = invoice.lines
   let total = 0
-  for (const l of lines) {
-    total += round(l.amount * l.rate)
-  }
+  for (const l of lines) {
+    total += l.amount * l.rate
+  }
+  total = round(total, invoice.currency)
   return total
 }
@@ -63,3 +64,5 @@ round(value, currency)
 export function round(value, currency) {
-  return Math.round(value * 100) / 100
+  const d = digits(currency)
+  const f = 10 ** d
+  return Math.round(value * f) / f
 }"""


def check(name, conclusion="success", title=""):
    return {"name": name, "status": "completed", "conclusion": conclusion, "html_url": f"https://ci.example.com/{name}",
            "output": {"title": title}}


def changed(name, additions, deletions, patch):
    return {"filename": name, "status": "modified", "additions": additions, "deletions": deletions,
            "changes": additions + deletions, "patch": patch}


def refund(**over):
    files = [changed("src/billing/refunds.ts", 7, 4, PATCH),
             changed("src/billing/currency.ts", 1, 1, "@@ -1 +1 @@\n-export const usd = 2\n+export const usd = digits('USD')"),
             changed("src/billing/__tests__/refunds.test.ts", 1, 0, "@@ -8,0 +9 @@ refunds\n+test('rounds once', () => once())")]
    return {"title": "Refund in the invoice currency", "head": "fix-rounding", "base": "main", "sha": "sha1", "files": files,
            "runs": [check("e2e"), check("lint"), check("build")], **over}


def git(m):
    """`m` is mac_pictures: a chat that names pull requests, a thread that opened one, its page and its window."""
    broker = m.Broker(code_host=True)
    put = lambda id_, pull: m.call(f"/broker/{broker.id}/pull", {"id": id_, "pull": pull})
    try:
        p = broker.project("Billing web", repository="acme/web")
        m.call(f"/broker/{broker.id}/coordinator", {"scenario": m.scenario("coordinator", "Git/GitStack.swift")})
        broker.machine("linux-01", repos=["acme/web"], script=m.scenario("worker", "Git/GitStack.swift"))
        put("acme/web#142", refund())
        put("acme/web#139", refund(merged=True, sha="s139"))
        put("acme/web#143", refund(draft=True, sha="s143"))
        put("acme/web#137", refund(closed=True, sha="s137"))
        broker.do({"chatSend": {"project": p, "text": "start: fix the rounding"}})
        broker.do({"chatSend": {"project": p, "text": "what is open"}})
        app = m.App(broker)
        try:
            app.see("composer", 40)
            app.see("pr:acme/web#142", 60)

            def thread():
                refs = lambda: [x for x in app.matches(id="thread-chip") + app.matches(id="connector") if x.get("ref_id")]
                m.ad("click", m.until("a thread to open", 40, refs)[0]["ref_id"])
                app.see("pull-chip", 60)
                app.see("changes-chip", 60)
                put("acme/web#1", refund(head="thread/fix-rounding"))
                app.shot("gthread", settle=4)

            def pull():
                app.click("pull-chip")
                app.see("changed-file")
                app.shot("gpr", settle=3)
                app.tree("gpr")

            def confirm():
                app.click("merge")
                app.see("merge-confirm", 8)
                app.shot("gconfirm")
                app.click("merge-back", 8)

            def window():
                app.click("expand")
                two = m.until("the diff window", 20, lambda: len(app.windows()) > 1 and app.windows())
                app.shot("gdiff", settle=3)
                for w in two:
                    split = [x["ref_id"] for x in app.matches(w, name="Split") if x.get("ref_id")]
                    if split:
                        m.ad("click", split[0])
                app.shot("gsplit", settle=2)

            app.shot("gchat", settle=3)
            app.tree("gchat")
            for name, step in (("gthread", thread), ("gpr", pull), ("gconfirm", confirm), ("gdiff", window)):
                m.board(name, step)
        finally:
            app.quit()
    finally:
        broker.stop()
