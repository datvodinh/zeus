#!/usr/bin/env python3
"""Pictures of the Mac app's window for design review, without taking the Mac from its owner.

The app is started in the background (`open -g`) against brokers from the e2e/go web stack, driven only through
the accessibility tree with `agent-desktop` ref actions, and its window is captured where it sits. Nothing here
brings the app forward, moves the pointer or sends a key: no `--headed`, no `--activate`, no `press`, no menus.
XCUITest is never used on this Mac (docs/engineering/ci.md, The Mac app's pictures).

Every board is taken in dark, then in light (`M<board>-light.png`).

Environment: E2E_WEB_STACK (the stack's control address), MAC_APP (the built App.app), MAC_PICTURES_OUT (a folder
for the PNGs and notes). Only pictures of this app's own windows are written, no recordings of the screen.
`--check` only reads whether agent-desktop may read and capture (it never prompts) and opens nothing.
"""

import json
import os
import pathlib
import re
import shutil
import signal
import subprocess
import sys
import time
import urllib.request

import mac_pictures_artifacts
import mac_pictures_desk
import mac_pictures_git
import mac_pictures_machine
import mac_pictures_menubar
import mac_pictures_settings
from mac_pictures_screen import screen

ROOT = pathlib.Path(__file__).resolve().parents[2]
STACK = os.environ.get("E2E_WEB_STACK", "")
APP = pathlib.Path(os.environ.get("MAC_APP", ""))
OUT = pathlib.Path(os.environ.get("MAC_PICTURES_OUT", "mac-pictures"))
# The only agent-desktop commands this run may use: reads, semantic ref actions and the window capture.
ALLOWED = {"version", "permissions", "list-windows", "find", "snapshot", "click", "set-value", "screenshot"}
notes = []
START = time.time()
# Every board runs in dark, then again in light; a light picture is named M<board>-light.png.
LOOKS = ("dark", "light")
LOOK = LOOKS[0]


class Skip(Exception):
    """A board that could not be reached; the run goes on to the next one."""


def picture(board, i=0):
    """The picture's file name in the look being taken: dark keeps the plain name, as before light was taken."""
    return f"M{board}{'' if LOOK == 'dark' else '-' + LOOK}{f'-{i + 1}' if i else ''}.png"


def note(line):
    line = f"{int(time.time() - START):4d}s {line}"
    print(line, flush=True)
    notes.append(line)


def tool():
    found = shutil.which("agent-desktop")
    if found:
        return found
    home = pathlib.Path.home()
    spots = [pathlib.Path("/opt/homebrew/bin"), pathlib.Path("/usr/local/bin"), home / ".npm-global/bin", home / ".local/bin"]
    spots += sorted((home / ".local/share/mise/installs/node").glob("*/bin"), reverse=True)
    spots += sorted((home / ".nvm/versions/node").glob("*/bin"), reverse=True)
    for spot in spots:
        if (spot / "agent-desktop").exists():
            return str(spot / "agent-desktop")
    sys.exit("agent-desktop is not installed on this Mac (npm install -g agent-desktop)")


AD = None


def ad(*args, check=True, timeout=120):
    """One agent-desktop call; returns its JSON envelope."""
    if args[0] not in ALLOWED or "--headed" in args or "--activate" in args or "--request" in args or "--guide" in args:
        raise RuntimeError(f"not allowed here: agent-desktop {' '.join(args)}")
    try:
        run = subprocess.run([AD, *args], capture_output=True, text=True, timeout=timeout)
        env = json.loads(run.stdout)
    except (ValueError, subprocess.TimeoutExpired) as e:
        env = {"ok": False, "error": {"code": "NO_ANSWER", "message": str(e)[:300]}}
    if check and not env.get("ok"):
        raise Skip(f"agent-desktop {' '.join(args[:4])}: {json.dumps(env.get('error'))[:500]}")
    return env


def permitted():
    """Accessibility and Screen Recording, read without prompting. Missing either, nothing is opened."""
    env = ad("permissions", check=False)
    data = env.get("data") or {}
    states = {k: (data.get(k) or {}).get("state") if isinstance(data.get(k), dict) else data.get(k) for k in ("accessibility", "screen_recording")}
    note(f"agent-desktop {(ad('version', check=False).get('data') or {}).get('version')}: {json.dumps(data or env.get('error'))[:400]}")
    return all(s == "granted" for s in states.values())


def call(path, body=None, method="POST"):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(STACK + path, data=data, method=method, headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=300) as res:
        return json.loads(res.read() or b"{}")


def scenario(name, where="Stack.swift"):
    """A fake-harness script, read from the UI tests so the two never drift."""
    text = (ROOT / "e2e/apple/Tests" / where).read_text()
    return re.search(r'static let %s = #"""\n(.*?)\n\s*"""#' % name, text, re.S).group(1)


def until(what, seconds, check):
    end = time.time() + seconds
    while time.time() < end:
        got = check()
        if got:
            return got
        time.sleep(0.4)
    raise Skip(f"waited {seconds} s for {what}")


class Broker:
    """A fresh broker from the stack, as e2e/apple/Tests/Stack.swift makes them."""

    def __init__(self, code_host=False):
        r = call("/broker", {"github": False, "codeHost": code_host, "args": []})
        self.id, self.url = r["id"], r["url"]
        self.cookie = call(f"/broker/{self.id}/owner")["cookie"]

    def do(self, req):
        return call(f"/broker/{self.id}/do", req)

    def stop(self):
        try:
            call(f"/broker/{self.id}/stop")
        except OSError:
            pass

    def project(self, name, repository=""):
        """A project in a new repository of its own, or in one the code host already has. It needs a computer first.
        Like Stack.swift's allow(), every project may always use every paired computer, so no board waits on asking."""
        call(f"/broker/{self.id}/coordinator", {"scenario": '{"rules":[]}', "keep": True})
        new = f"acme/{re.sub('[^a-z0-9]+', '-', name.lower())}-{os.urandom(3).hex()}"
        create = {"name": name, "repository": repository or new, "makeRepository": not repository}
        made = self.do({"projectCreate": create})["project"]["project"]["id"]
        call(f"/broker/{self.id}/allow")
        return made

    def machines(self):
        return (self.do({"machineList": {}}).get("machines") or {}).get("machines") or []

    def machine(self, name, host_scripts=False, repos=(), script=None):
        code = self.do({"setupCodeCreate": {"name": name, "role": "computer"}})["setupCode"]["code"]
        call(f"/broker/{self.id}/pair", {"code": code, "name": name, "scenario": script or scenario("worker"), "apps": [], "env": [],
                                          "commands": "", "repos": list(repos), "hostScreen": False})
        mine = lambda: next((m for m in self.machines() if m.get("name") == name), None)
        mid = until(f"{name} to pair", 20, mine)["id"]
        call(f"/broker/{self.id}/stepup", {})
        self.do({"machineDecide": {"machine": mid, "decision": "approve", "harnesses": ["claude-code", "computer-use"]}})
        until(f"{name} to come online", 30, lambda: (mine() or {}).get("online"))
        call(f"/broker/{self.id}/allow")
        if host_scripts:
            self.do({"machineDecide": {"machine": mid, "decision": "update", "hostScripts": True}})
        call(f"/broker/{self.id}/stepup", {"off": True})

    def seed(self):
        billing = self.project("Billing web")
        self.docs = self.project("Docs site")
        call(f"/broker/{self.id}/coordinator", {"scenario": scenario("coordinator")})
        self.machine("linux-02", repos=["acme/billing-web", "acme/docs"])
        return billing

    def schedule(self, project, name, run, cron="0 8 * * *"):
        zone = os.path.realpath("/etc/localtime").split("zoneinfo/")[-1]
        r = self.do({"scheduleSet": {"schedule": {"project": project, "name": name, "kind": "script", "run": run, "cron": cron,
                                                  "tz": zone}}})
        return r["schedule"]["id"]


class App:
    """The built app, running in the background against one broker."""

    def __init__(self, broker, extra=None):
        env = {"E2E_BROKER_URL": broker.url, "E2E_UNDO_SECONDS": "12", "E2E_COOKIE": broker.cookie, "E2E_APPEARANCE": LOOK,
               **(extra or {})}
        cmd = ["open", "-g", "-n", "-a", str(APP)]
        for k, v in env.items():
            cmd += ["--env", f"{k}={v}"]
        subprocess.run(cmd, check=True)
        self.pid = until("the app to start", 30, self.running)
        self.window = until("the app's window", 40, lambda: next(iter(self.windows()), None))
        self.ready()

    def ready(self):
        """Waits until the window answers through accessibility. A slow start leaves what the app was doing
        (`sample`, read only) and the screen's state beside the pictures."""
        began = time.time()
        answers = lambda: ad("snapshot", *self.scope(self.window), "-i", "--compact", "--timeout-ms", "20000", check=False).get("ok")
        try:
            until("the window to answer", 20, answers)
        except Skip:
            cpu = subprocess.run(["ps", "-o", "%cpu=,etime=", "-p", str(self.pid)], capture_output=True, text=True, check=False)
            note(f"slow window: {screen()}; cpu and age: {cpu.stdout.strip()}")
            subprocess.run(["sample", str(self.pid), "2", "-file", str(OUT / f"slow-{int(began - START)}.txt")],
                           capture_output=True, check=False, timeout=60)
            self.tree(f"slow-{int(began - START)}")
            until("the window to answer", 160, answers)
        note(f"window answers after {int(time.time() - began)} s")

    def running(self):
        run = subprocess.run(["pgrep", "-n", "-f", f"{APP}/Contents/MacOS/"], capture_output=True, text=True)
        return int(run.stdout.strip() or 0)

    def windows(self):
        """This instance's windows, the largest first (a sheet is a smaller window of its own)."""
        found = []

        def walk(x):
            if isinstance(x, dict):
                if x.get("pid") == self.pid and "id" in x:
                    found.append(x)
                for v in x.values():
                    walk(v)
            elif isinstance(x, list):
                for v in x:
                    walk(v)

        walk(ad("list-windows", check=False).get("data"))
        area = lambda w: (w.get("bounds") or {}).get("width", 0) * (w.get("bounds") or {}).get("height", 0)
        return sorted(found, key=area, reverse=True)

    def matches(self, window=None, **how):
        args = ["find", *self.scope(window or self.window)]
        if "id" in how:
            args += ["--native-id", how["id"]]
        if "name" in how:
            args += ["--name", how["name"]]
        if "role" in how:
            args += ["--role", how["role"]]
        return (ad(*args, "--limit", "20", check=False).get("data") or {}).get("matches") or []

    def scope(self, window):
        return ["--window-id", window["id"]] + (["--app", window["app_name"]] if window.get("app_name") else [])

    def see(self, what, seconds=30, **how):
        return self.wait(what, seconds, lambda: self.matches(**(how or {"id": what})))

    def wait(self, what, seconds, check):
        try:
            return until(what, seconds, check)
        except Skip:
            self.tree(what)
            raise

    def click(self, what, seconds=20, window=None, **how):
        """Presses the first match that takes an action (its accessibility press: no pointer, no focus)."""
        refs = lambda: [m["ref_id"] for m in self.matches(window, **(how or {"id": what})) if m.get("ref_id")]
        ad("click", self.wait(what, seconds, refs)[0])

    def tree(self, name):
        """What the window offers, kept beside the pictures when a wait finds nothing."""
        env = ad("snapshot", *self.scope(self.window), "-i", "--compact", "--include-bounds", "--timeout-ms", "20000", check=False)
        (OUT / f"{name}-{LOOK}-tree.json").write_text(json.dumps(env, indent=1))

    def shot(self, board, settle=1.5):
        """The main window, then any other window of the app (a sheet). A small window that closes meanwhile is let go."""
        time.sleep(settle)
        for i, w in enumerate(self.windows()):
            path = OUT / picture(board, i)
            env = ad("screenshot", *self.scope(w), str(path), check=i == 0)
            if env.get("ok"):
                note(f"picture: {path.name} {w.get('bounds')}")

    def quit(self):
        try:
            os.kill(self.pid, signal.SIGTERM)
        except OSError:
            pass
        try:
            until("the app to quit", 15, lambda: self.running() != self.pid)
        except Skip:
            os.kill(self.pid, signal.SIGKILL)
            time.sleep(1)


def board(name, step):
    try:
        step()
    except Skip as e:
        note(f"skipped {name}: {e} ({screen()})")
    except Exception as e:  # noqa: BLE001 - one board's failure must not lose the others
        note(f"failed {name}: {type(e).__name__}: {e} {e.read()[:300] if isinstance(e, urllib.error.HTTPError) else ''}")


def first_run():
    """An empty workspace: the welcome, then the New Project sheet."""
    broker = Broker()
    try:
        # A workspace that is past its first-run pages, as Stack.swift's onboarded() leaves one.
        broker.do({"settingsSet": {**(broker.do({"settingsGet": {}}).get("settings") or {}), "onboarded": True}})
        app = App(broker)
        try:
            app.see("first-run")
            app.shot("first", settle=3)
            app.click("new-project")
            app.shot("newproj", settle=3)
        finally:
            app.quit()
    finally:
        broker.stop()


def chat():
    """Three projects: the chat, the pane's Overview and Files, a thread that asks, a finished thread and its plan,
    then Inbox and search."""
    broker = Broker()
    try:
        billing = broker.seed()
        prod = broker.project("Payments")
        broker.machine("prod-01")
        # Billing web gets the latest message, so it is the first project and its chat is the one that opens.
        broker.do({"chatSend": {"project": broker.docs, "text": "start: fix the double submit"}})
        broker.do({"chatSend": {"project": prod, "text": "start: push the branch"}})
        time.sleep(2)
        broker.do({"chatSend": {"project": billing, "text": "start: push the branch"}})
        waiting = lambda: len((broker.do({"approvalList": {}}).get("approvals") or {}).get("approvals") or []) >= 2
        board("approvals", lambda: until("two approvals", 60, waiting))
        app = App(broker)
        try:
            rows = app.see("project-row", 40)
            mine = [m["ref_id"] for m in rows if "Billing web" in (m.get("name") or "") and m.get("ref_id")]
            if mine:
                ad("click", mine[0])
            app.see("composer")
            app.shot("chat", settle=3)
            app.tree("chat")

            def overview():
                if not app.matches(id="overview"):
                    app.click("open-threads")
                app.see("overview")
                app.shot("ov")
                app.tree("ov")

            def files():
                app.click("Files", 10, name="Files")
                board("files-empty", lambda: app.see("files-empty", 10))
                app.shot("ovfiles")
                app.click("Threads", 10, name="Threads")

            def open_thread():
                refs = lambda: [m for m in app.matches(id="thread-chip") + app.matches(id="connector") if m.get("ref_id")]
                ad("click", until("a thread to open", 20, refs)[0]["ref_id"])
                app.see("thread-feed")

            def asking():
                open_thread()
                app.shot("tneeds", settle=3)
                app.tree("tneeds")

            def finished():
                rows = [m["ref_id"] for m in app.matches(id="project-row") if "Docs site" in (m.get("name") or "") and m.get("ref_id")]
                ad("click", rows[0])
                until("the Docs site chat", 20, lambda: any("Docs site" in (m.get("name") or "") for m in app.matches(id="project-name-capsule")))
                open_thread()
                app.shot("thread", settle=4)
                app.tree("thread")
                app.click("thread-capsule", 5)
                app.see("plan-panel", 8)
                app.shot("plan")

            board("ov", overview)
            board("ovfiles", files)
            board("tneeds", asking)
            board("thread", finished)
        finally:
            app.quit()
        app = App(broker)
        try:
            def inbox():
                app.click("side-inbox", 40)
                app.see("inbox-list")
                app.shot("inbox")

            def search():
                app.click("side-search")
                field = app.see("palette-field", 10)[0]
                ad("set-value", field["ref_id"], "start")
                board("palette-message", lambda: app.see("palette-message", 8))
                app.shot("search")
                app.tree("search")
                # A message opens its chat scrolled to it, its fill fading over 1.5 s: taken at once.
                app.click("palette-message", 8)
                app.see("composer")
                app.shot("found", settle=0.4)

            board("inbox", inbox)
            board("search", search)
        finally:
            app.quit()
    finally:
        broker.stop()


def schedules():
    """Schedules with a failed run, and Machines."""
    broker = Broker()
    try:
        broker.seed()
        ops = broker.project("Ops")
        broker.machine("build-01", host_scripts=True)
        ok = broker.schedule(ops, "Nightly backup", "echo backup-ok")
        bad = broker.schedule(ops, "Refresh the cache", "echo warming && exit 3", cron="0 * * * *")
        for s in (ok, bad):
            broker.do({"scheduleAct": {"id": s, "action": "run_now"}})
        broker.do({"agentSet": {"agent": {"harness": "claude-code", "machines": ["linux-02"]}}})
        broker.do({"credentialSet": {"kind": "connection", "name": "STRIPE_KEY", "description": "A test connection",
                                     "values": [{"key": "STRIPE_KEY", "value": "e2e-not-a-secret-0001"}]}})
        app = App(broker)
        try:
            def sched():
                app.click("side-schedules", 40)
                board("agenda-failed", lambda: app.see("agenda-failed", 90))
                app.shot("sched")
                app.tree("sched")

            def mach():
                app.click("side-machines")
                app.see("machine-card")
                app.shot("mach")
                app.tree("mach")
                app.click("Agents", 10, name="Agents", role="radiobutton")
                app.shot("agents", settle=3)
                app.click("Connections", 10, name="Connections", role="radiobutton")
                app.shot("creds", settle=3)

            board("sched", sched)
            board("mach", mach)
        finally:
            app.quit()
    finally:
        broker.stop()


def git():
    mac_pictures_git.git(sys.modules[__name__])


def artifacts():
    mac_pictures_artifacts.artifacts(sys.modules[__name__])


def settings():
    mac_pictures_settings.settings(sys.modules[__name__])


def add_machine():
    mac_pictures_machine.add_machine(sys.modules[__name__])


def menu_bar():
    mac_pictures_menubar.menu_bar(sys.modules[__name__])


def main():
    global AD, LOOK
    AD = tool()
    if not permitted():
        print("Accessibility or Screen Recording is not granted to this process: nothing was opened.")
        return 3
    if "--check" in sys.argv:
        return 0
    OUT.mkdir(parents=True, exist_ok=True)
    try:
        # What the system draws depends on these: the macOS version and the Reduce Transparency setting (read only).
        for what in (["sw_vers", "-productVersion"], ["defaults", "read", "com.apple.universalaccess", "reduceTransparency"]):
            got = subprocess.run(what, capture_output=True, text=True, check=False)
            note(f"{' '.join(what[:2])}: {(got.stdout or got.stderr).strip()[:120]}")
        note(screen())
        if not STACK or not APP.is_dir():
            sys.exit("E2E_WEB_STACK and MAC_APP are required")
        # A leftover instance of this same test build, never another app.
        subprocess.run(["pkill", "-f", f"{APP}/Contents/MacOS/"], check=False)
        flows = (("first run", first_run), ("chat", chat), ("schedules", schedules), ("git", git), ("artifacts", artifacts),
                 ("settings", settings), ("add a machine", add_machine), ("menu bar", menu_bar),
                 ("desk", lambda: mac_pictures_desk.desk(sys.modules[__name__])))
        for LOOK in LOOKS:
            for name, flow in flows:
                board(f"{name} ({LOOK})", flow)
        return 0 if any(OUT.glob("M*.png")) else 1
    finally:
        (OUT / "notes.txt").write_text("\n".join(notes) + "\n")


if __name__ == "__main__":
    sys.exit(main())
