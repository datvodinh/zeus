#!/usr/bin/env python3
"""Design-review pictures of the Mac app, without touching the Mac's screen, mouse or keyboard.

Seeds a fresh broker through the e2e/go web stack (E2E_WEB_STACK), then launches the Debug Mac app with
E2E_MAC_SHOTS=1. The app hides its windows, walks the boards itself and writes D<Board>.png (see
apps/apple/App/Sources/Mac/MacShots.swift). This copies them to OUT.

    E2E_WEB_STACK=http://127.0.0.1:port python3 e2e/apple/mac-shots.py path/to/App.app OUT
"""

import json
import os
import shutil
import subprocess
import sys
import threading
import time
import urllib.request

STACK = os.environ.get("E2E_WEB_STACK", "")

COORDINATOR = json.dumps({"rules": [
    {"match": ["chat.message", "start:"], "steps": [
        {"mcp": "post_message", "args": {"text": "On it."}},
        {"mcp": "start_thread", "args": {"title": "{{env.text}}", "goal": "{{env.text}}", "needs": {"kind": "code"}}}]},
    {"match": ["chat.message"], "steps": [{"mcp": "post_message", "args": {"text": "Noted."}}]},
    {"match": ["thread.idle"], "steps": [{"mcp": "post_message", "args": {"text": "{{env.name}} is done."}}]},
    {"match": ["New event"], "steps": [{"text": "noted"}]},
]})

WORKER = json.dumps({"rules": [
    {"match": ["start: fix"], "steps": [
        {"mcp": "post_progress", "args": {"checklist": [
            {"text": "Reproduce the bug", "state": "done"}, {"text": "Fix the handler", "state": "now"},
            {"text": "Open the PR", "state": "todo"}]}},
        {"text": "Reproduced. The first listener disables the button, so the second is dropped."},
        {"tool": "Bash", "input": {"command": "echo '2 failed, 38 passed'", "description": "Run the checkout tests"}},
        {"tool": "Write", "input": {"file_path": "pay.ts",
                                    "content": "btn.addEventListener('pointerup', submit, { once: true })\n"}},
        {"tool": "Bash", "input": {"command": "echo '40 passed'", "description": "Run them again"}},
        {"mcp": "report_output", "args": {"kind": "pr", "name": "PR #486", "url": "https://example.com/pr/486"}},
        {"mcp": "post_progress", "args": {"checklist": [
            {"text": "Reproduce the bug", "state": "done"}, {"text": "Fix the handler", "state": "done"},
            {"text": "Open the PR", "state": "done"}]}},
        {"text": "Patched: listen to pointerup only."}]},
    {"match": ["start: verify"], "steps": [
        {"mcp": "post_progress", "args": {"checklist": [
            {"text": "Open checkout in Edge", "state": "done"}, {"text": "Tap Pay now", "state": "now"},
            {"text": "Report", "state": "todo"}]}},
        {"text": "Checking the other browsers."},
        {"tool": "Bash", "input": {"command": "echo opening Edge", "description": "Open Edge"}},
        {"sleep_ms": 600000}, {"text": "All browsers work."}]},
    {"match": ["start: push"], "steps": [
        {"tool": "Bash", "input": {"command": "git push origin main 2>/dev/null; echo pushed",
                                   "description": "Push the branch"}},
        {"text": "Pushed."}]},
    {"match": [""], "steps": [{"text": "Okay."}]},
]})


def call(path, body=None, method="POST"):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(STACK + path, data=data, method=method, headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=300) as r:
        raw = r.read()
    return json.loads(raw) if raw else {}


def until(what, f, seconds=60):
    end = time.time() + seconds
    while time.time() < end:
        v = f()
        if v:
            return v
        time.sleep(0.3)
    raise SystemExit(f"timed out: {what}")


def seed():
    b = call("/broker", {"github": False, "livekit": False, "livekitDown": False})
    bid, url = b["id"], b["url"]
    cookie = call(f"/broker/{bid}/owner")["cookie"]

    def do(req):
        return call(f"/broker/{bid}/do", req)

    projects = {}
    for name, icon, color in [("Billing web", "database", "amber"), ("Data reports", "table", "blue"),
                              ("Website", "globe", "green")]:
        r = do({"projectCreate": {"name": name, "env": "dev", "icon": icon, "color": color}})
        projects[name] = r["project"]["project"]["id"]
    call(f"/broker/{bid}/coordinator", {"scenario": COORDINATOR})

    code = do({"setupCodeCreate": {"name": "linux-02", "role": "computer", "env": "dev"}})["setupCode"]["code"]
    call(f"/broker/{bid}/pair", {"code": code, "name": "linux-02", "scenario": WORKER, "apps": [], "env": [],
                                 "commands": "", "repos": ["acme/billing-web", "acme/docs"]})

    def machine():
        ms = do({"machineList": {}}).get("machines", {}).get("machines", [])
        return next((m for m in ms if m.get("name") == "linux-02"), None)

    mid = until("linux-02 paired", lambda: (machine() or {}).get("id"))
    do({"machineDecide": {"machine": mid, "decision": "approve", "env": "dev",
                          "harnesses": ["claude-code", "computer-use"]}})
    until("linux-02 online", lambda: (machine() or {}).get("online"))

    p = projects["Billing web"]

    def threads():
        return do({"threadList": {"project": p}}).get("threads", {}).get("threads", [])

    do({"chatSend": {"project": p, "text": "start: fix Safari checkout"}})
    until("fix done", lambda: any(t.get("state") in ("done", "review_ready") for t in threads()), 90)
    do({"chatSend": {"project": p, "text": "start: push the branch"}})
    until("approval waiting",
          lambda: do({"approvalList": {}}).get("approvals", {}).get("approvals"), 90)
    do({"chatSend": {"project": p, "text": "start: verify in Edge"}})
    until("verify working", lambda: any(t.get("state") == "working" for t in threads()), 90)
    return bid, url, cookie


def main():
    if not STACK or len(sys.argv) != 3:
        raise SystemExit(__doc__)
    app, out = sys.argv[1], sys.argv[2]
    os.makedirs(out, exist_ok=True)
    bid, url, cookie = seed()
    exe = os.path.join(app, "Contents", "MacOS", "App")
    env = dict(os.environ, E2E_BROKER_URL=url, E2E_COOKIE=cookie, E2E_MAC_SHOTS="1")
    proc = subprocess.Popen([exe], env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    shots_dir, done, fails, tail = None, False, [], []
    timer = threading.Timer(300, proc.kill)
    timer.start()
    try:
        for line in proc.stdout:
            line = line.rstrip()
            tail = (tail + [line])[-60:]
            if line.startswith("MACSHOTS_"):
                print(line, flush=True)
            if line.startswith("MACSHOTS_DIR "):
                shots_dir = line.split(" ", 1)[1]
            elif line.startswith("MACSHOTS_FAIL"):
                fails.append(line)
            elif line == "MACSHOTS_DONE":
                done = True
        proc.wait(timeout=30)
    finally:
        timer.cancel()
        if proc.poll() is None:
            proc.kill()
        try:
            call(f"/broker/{bid}/stop")
        except Exception:  # noqa: BLE001
            pass
    n = 0
    if shots_dir and os.path.isdir(shots_dir):
        for f in sorted(os.listdir(shots_dir)):
            if f.endswith(".png"):
                shutil.copy(os.path.join(shots_dir, f), os.path.join(out, f))
                n += 1
    print(f"{n} pictures in {out}")
    if not done or n == 0:
        print(f"the app exited with {proc.returncode}; its last output:", *tail, sep="\n")
        raise SystemExit("the app did not finish its shots")
    if fails:
        raise SystemExit("\n".join(fails))


if __name__ == "__main__":
    main()
