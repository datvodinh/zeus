"""Films of what moves on the desk: another project, a thread that opens, a tab, a message you send and the way down. A
film is of the whole screen and one needs a real wheel, so only a Mac that GitHub lends takes them."""

import ctypes
import ctypes.util
import subprocess
import time

from app import boards
from tool import HOSTED, OUT, Skip, look, note


def films(broker):
    if look[0] != "dark":
        return
    if not HOSTED:
        note("no film is taken on a Mac that belongs to someone")
        return
    boards(broker, lambda app: app.click("project-row", "Billing web", 60),
           (("projects", projects), ("places", places), ("thread", thread), ("tabs", tabs), ("send", send), ("down", down)))


def projects(app):
    app.see("question", 40)
    film(app, "projects", 9, ("project-row", "Docs site"), ("project-row", "Payments"), ("project-row", "Billing web"))


def places(app):
    film(app, "places", 9, ("side-inbox", ""), ("side-schedules", ""), ("project-row", "Billing web"))


def thread(app):
    if app.matches("overview"):
        app.click("open-threads")
        time.sleep(1.5)
    film(app, "thread", 11, ("open-threads", ""), ("thread-card", "Prepare refunds"), ("pane-back", ""), ("open-threads", ""))


def tabs(app):
    app.click("open-threads")
    app.see("overview")
    film(app, "tabs", 8, ("overview-files", ""), ("overview-schedules", ""), ("overview-threads", ""))


def send(app):
    app.click("project-row", "Docs site")
    app.see("composer")
    time.sleep(2)
    app.write("composer", "Morning. What is new?", headed=True)
    app.see("send")
    film(app, "send", 9, ("send", ""))


def down(app):
    app.click("project-row", "Billing web")
    app.see("question", 40)
    wheel(app, 40, 2400)
    app.see("scroll-to-bottom", 10)
    film(app, "down", 6, ("scroll-to-bottom", ""))


def film(app, name, seconds, *presses):
    """The screen for this long, with a second of rest before each press."""
    path = OUT / f"F{name}.mov"
    path.unlink(missing_ok=True)
    camera = subprocess.Popen(["screencapture", "-v", f"-V{seconds}", str(path)], stdin=subprocess.PIPE)
    try:
        for press in presses:
            time.sleep(1)
            press() if callable(press) else app.click(*press, 5)
        camera.wait(timeout=seconds + 30)
    except subprocess.TimeoutExpired:
        raise Skip(f"the film {path.name} did not end") from None
    finally:
        if camera.poll() is None:
            camera.kill()
        camera.stdin.close()
    if not path.exists():
        raise Skip(f"no film {path.name}")
    note(f"film: {path.name} {path.stat().st_size // 1000} kB")


class Point(ctypes.Structure):
    _fields_ = (("x", ctypes.c_double), ("y", ctypes.c_double))


def wheel(app, turns, pixels, across=0.5):
    """Turns the wheel over the conversation, up by this many pixels in all, this far across the window."""
    at = app.windows()[0]["bounds"]
    cg = ctypes.CDLL(ctypes.util.find_library("CoreGraphics"))
    cg.CGWarpMouseCursorPosition.argtypes = [Point]
    cg.CGEventCreateScrollWheelEvent2.restype = ctypes.c_void_p
    cg.CGEventCreateScrollWheelEvent2.argtypes = [ctypes.c_void_p, ctypes.c_uint32, ctypes.c_uint32] + [ctypes.c_int32] * 3
    cg.CGEventPost.argtypes = [ctypes.c_uint32, ctypes.c_void_p]
    cg.CGWarpMouseCursorPosition(Point(at["x"] + at["width"] * across, at["y"] + at["height"] / 2))
    time.sleep(0.5)
    for _ in range(turns):
        cg.CGEventPost(0, cg.CGEventCreateScrollWheelEvent2(None, 0, 1, pixels // turns, 0, 0))
        time.sleep(0.02)
    time.sleep(1)
