"""The built Mac app, running in the background against one broker and driven only through accessibility."""

import json
import os
import pathlib
import shutil
import signal
import subprocess
import time

from screen import screen
from tool import APP, OUT, START, Skip, ad, board, look, note, picture, until

# The design's pictures of the Mac are this large.
SIZE = "1280x800"
# Where the system leaves a report of an app that crashed.
REPORTS = pathlib.Path.home() / "Library/Logs/DiagnosticReports"


def boards(broker, begin, steps, **extra):
    """Every board in one start of the app; where the app ended by itself, the next board gets a new start."""
    left = list(steps)
    while left:
        try:
            with App(broker, **extra) as app:
                begin(app)
                while left and app.alive():
                    name, step = left.pop(0)
                    board(name, lambda step=step: step(app))
        except Skip as e:
            if left:
                note(f"skipped {left.pop(0)[0]}: {e} ({screen()})")


def parts(env, fits):
    """Everything that fits in what `snapshot` answered."""
    found = []

    def walk(x):
        if isinstance(x, dict):
            if "role" in x and fits(x):
                found.append(x)
            x = list(x.values())
        for v in x if isinstance(x, list) else ():
            walk(v)

    walk(env.get("data"))
    return found


def running():
    run = subprocess.run(["pgrep", "-n", "-f", f"{APP}/Contents/MacOS/"], capture_output=True, text=True, check=False)
    return int(run.stdout.strip() or 0)


class App:
    def __init__(self, broker, **extra):
        env = {"E2E_BROKER_URL": broker.url, "E2E_UNDO_SECONDS": "12", "E2E_COOKIE": broker.cookie, "E2E_APPEARANCE": look[0],
               "E2E_WINDOW": SIZE, **extra}
        self.began = time.time()
        self.words = OUT / f"app-{int(self.began - START)}.txt"
        cmd = ["open", "-g", "-n", "-a", str(APP), "--stdout", str(self.words), "--stderr", str(self.words)]
        for k, v in env.items():
            cmd += ["--env", f"{k}={v}"]
        # After a crash the system would ask whether to open the windows again, in front of the app's own.
        subprocess.run([*cmd, "--args", "-ApplePersistenceIgnoreState", "YES"], check=True)
        self.pid = until("the app to start", 30, running)
        try:
            self.window = self.until("the app's window", 40, lambda: next(iter(self.windows()), None))
            self.ready()
        except Skip:
            self.__exit__()
            raise

    def __enter__(self):
        return self

    def __exit__(self, *_):
        if not self.alive():
            self.ended()
            return
        self.words.unlink(missing_ok=True)
        os.kill(self.pid, signal.SIGTERM)
        try:
            until("the app to quit", 15, lambda: running() != self.pid)
        except Skip:
            os.kill(self.pid, signal.SIGKILL)
            time.sleep(1)

    def alive(self):
        try:
            os.kill(self.pid, 0)
        except OSError:
            return False
        return True

    def ended(self):
        """The app ended by itself: what it wrote and the system's report of the crash stay beside the pictures."""
        try:
            reports = until("the crash report", 60, self.reports)
        except Skip:
            reports = []
        for report in reports:
            shutil.copy(report, OUT / f"crash-{self.words.stem}.ips")
        said = f'processID == {self.pid} AND (messageType == "error" OR messageType == "fault")'
        log = subprocess.run(["log", "show", "--last", "3m", "--style", "compact", "--predicate", said], capture_output=True, text=True, check=False)
        (OUT / f"{self.words.stem}.log").write_text("\n".join((log.stdout or log.stderr).splitlines()[-300:]) + "\n")
        note(f"the app ended by itself after {int(time.time() - self.began)} s; reports: {len(reports)}; {self.words.name}")

    def reports(self):
        """This app's crash reports. The system writes one under a hidden name first, and may take it away meanwhile."""
        found = []
        for report in REPORTS.glob("[!.]*.ips"):
            try:
                if report.stat().st_mtime > self.began and f'"pid" : {self.pid},' in report.read_text(errors="replace"):
                    found.append(report)
            except FileNotFoundError:
                continue
        return found

    def until(self, what, seconds, check):
        """Waits as `until` does, and gives up at once when the app has ended."""
        def step():
            if not self.alive():
                raise Skip(f"the app ended before {what}")
            return check()

        return until(what, seconds, step)

    def ready(self):
        """Waits until the window answers through accessibility. A slow start leaves what the app was doing
        (`sample`, read only) and the screen's state beside the pictures."""
        began = time.time()
        answers = lambda: ad("snapshot", *self.scope(self.window), "-i", "--compact", "--timeout-ms", "20000", check=False).get("ok")
        try:
            self.until("the window to answer", 20, answers)
        except Skip:
            cpu = subprocess.run(["ps", "-o", "%cpu=,etime=", "-p", str(self.pid)], capture_output=True, text=True, check=False)
            note(f"slow window: {screen()}; cpu and age: {cpu.stdout.strip()}")
            subprocess.run(["sample", str(self.pid), "2", "-file", str(OUT / f"slow-{int(began - START)}.txt")],
                           capture_output=True, check=False, timeout=60)
            self.tree(f"slow-{int(began - START)}")
            self.until("the window to answer", 160, answers)
        note(f"window answers after {int(time.time() - began)} s")

    def windows(self):
        """This instance's windows, the largest first (a sheet or a popover is a smaller window of its own). The system
        keeps an empty one of 500 by 500 beside them, which holds nothing of the app."""
        mine = []

        def walk(x):
            if isinstance(x, dict):
                if x.get("pid") == self.pid and "id" in x:
                    mine.append(x)
                for v in x.values():
                    walk(v)
            elif isinstance(x, list):
                for v in x:
                    walk(v)

        walk(ad("list-windows", check=False).get("data"))
        size = lambda w: ((w.get("bounds") or {}).get("width", 0), (w.get("bounds") or {}).get("height", 0))
        return sorted((w for w in mine if size(w) != (500, 500)), key=lambda w: size(w)[0] * size(w)[1], reverse=True)

    def scope(self, window):
        """The window alone: with the app's name beside it, two copies of the app are an ambiguous target."""
        return ["--window-id", window["id"]]

    def matches(self, id="", window=None, name="", role=""):
        args = ["find", *self.scope(window or self.window)]
        for flag, value in (("--native-id", id), ("--name", name), ("--role", role)):
            if value:
                args += [flag, value]
        return (ad(*args, "--limit", "50", check=False).get("data") or {}).get("matches") or []

    def wait(self, what, seconds, check):
        try:
            return self.until(what, seconds, check)
        except Skip:
            self.tree(what.replace(" ", "-").replace("/", "-"))
            raise

    def see(self, id="", seconds=30, window=None, name="", other=""):
        """What has this id, or the `other` one it has in its second form."""
        return self.wait(id or name, seconds, lambda: self.matches(id, window, name) or (other and self.matches(other, window)))

    def held(self, id, seconds=20):
        """The window that holds this: a sheet and a popover are windows of their own."""
        return self.wait(id, seconds, lambda: next((w for w in self.windows() if self.matches(id, w)), None))

    def click(self, id="", words="", seconds=20, window=None, name="", role="", headed=False):
        """Presses the first match whose name has these words (its accessibility press: no pointer, no focus). Headed, it
        may open a menu in front of the screen, which only a runner allows."""
        refs = lambda: [m["ref_id"] for m in self.matches(id, window, name, role) if m.get("ref_id") and words in (m.get("name") or "")]
        ad("click", self.wait(f"{id or name} {words}".strip(), seconds, refs)[0], *(["--headed"] if headed else []))

    def menu(self, window):
        """The rows of the menu that is open, with what `find` says of a match; the whole answer stays beside the pictures."""
        env = ad("snapshot", *self.scope(window), "--surface", "menu", "--timeout-ms", "20000", check=False)
        (OUT / f"menu-{look[0]}-tree.json").write_text(json.dumps(env, indent=1))
        return parts(env, lambda x: x["role"] == "menuitem")

    def stands(self):
        """Where the page's list stands, from 0 at its start to 1 at its end: the value of the window's last scroll bar."""
        env = ad("snapshot", *self.scope(self.window), "-i", "--compact", "--include-bounds", "--timeout-ms", "20000")
        bars = parts(env, lambda x: x["role"] == "scrollbar" and x.get("value") not in (None, ""))
        if not bars:
            raise Skip("no scroll bar in the window")
        return float(max(bars, key=lambda b: b["bounds"]["x"])["value"])

    def silent(self, words):
        """The longest stretch of the window, from its top to its bottom, where no text that starts so is in the tree."""
        env = ad("snapshot", *self.scope(self.window), "--max-depth", "100", "--include-bounds", "--timeout-ms", "20000")
        says = parts(env, lambda x: "bounds" in x and str(x.get("name") or x.get("value")).startswith(words))
        box, longest = self.window["bounds"], 0
        at, end = box["y"], box["y"] + box["height"]
        for b in sorted((x["bounds"] for x in says), key=lambda b: b["y"]):
            longest = max(longest, min(b["y"], end) - at)
            at = max(at, b["y"] + b["height"])
        return max(longest, end - at)

    def write(self, id, words, window=None, headed=False):
        """Fills a field. A message box hears only real keys, which only a runner allows."""
        ref = self.see(id, 10, window)[0]["ref_id"]
        ad(*(("type", ref, words, "--headed") if headed else ("set-value", ref, words)))

    def tree(self, name):
        """What the window offers, kept beside the pictures when a wait finds nothing."""
        env = ad("snapshot", *self.scope(self.window), "-i", "--compact", "--include-bounds", "--timeout-ms", "20000", check=False)
        (OUT / f"{name}-{look[0]}-tree.json").write_text(json.dumps(env, indent=1))

    def shot(self, board, settle=1.5, window=None):
        """The app's windows, the largest first, or only the given one. One that closes meanwhile is let go."""
        time.sleep(settle)
        for i, w in enumerate([window] if window else self.windows()):
            path = OUT / picture(board, i)
            if ad("screenshot", *self.scope(w), str(path), check=i == 0).get("ok"):
                note(f"picture: {path.name} {w.get('bounds')}")
