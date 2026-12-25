"""What the open chat costs the processor while it scrolls, with the app behind and in front, and with parts left out."""

import ctypes
import ctypes.util
import json
import subprocess
import threading
import time

from app import App
from flows.runner import spent
from tool import APP, HOSTED, OUT, board, look, note

WORDS = ("About **{{env.text}}**: the refund batch ran for the three October invoices and two of them went through. The third is held by the bank until "
         "Monday, so [the refund thread](thread:th_none) stays open and I will check it again then. The totals are in "
         "[the sheet](https://example.com/sheet), and nothing else needs you today.")
RULES = {"rules": [{"match": ["chat.message"], "steps": [{"mcp": "post_message", "args": {"text": WORDS}}]},
                   {"match": ["New event"], "steps": [{"sleep_ms": 1}]}]}
KINDS = ("", "+reach", "tools", "tools,press", "+reach,tools,press")


def scroll(broker):
    if look[0] != "dark" or not HOSTED:
        return
    project = broker.project("Long chat", "cap.sky")
    broker.coordinator(json.dumps(RULES))
    for i in range(45):
        broker.say(project, f"Refund note {i + 1}")
        time.sleep(0.4)
    time.sleep(10)
    for kind in KINDS:
        for front in (False, True):
            board(f"scroll {kind or 'as it is'} {'in front' if front else 'behind'}", lambda kind=kind, front=front: one(broker, kind, front))


def one(broker, kind, front):
    server = int(subprocess.run(["pgrep", "-x", "WindowServer"], capture_output=True, text=True, check=False).stdout.split()[0])
    with App(broker, TRIAL=kind) as app:
        app.click("project-row", "Long chat", 60)
        app.see("composer", 40)
        time.sleep(4)
        if front:
            subprocess.run(["open", "-a", str(APP)], check=False)
            time.sleep(3)
        first = subprocess.run("lsappinfo info -only pid $(lsappinfo front)", shell=True, capture_output=True, text=True, check=False).stdout.strip()
        hand = Hand(app)
        hand.turns(2)
        said = []
        for _ in range(3):
            began, was = time.time(), [spent(app.pid), spent(server)]
            hand.turns(8)
            took = time.time() - began
            said.append([100 * (spent(pid) - before) / took for pid, before in zip((app.pid, server), was)])
        name = f"scroll-{(kind or 'asis').replace('+', 'plus-').replace(',', '-')}-{'front' if front else 'behind'}"
        look_ = threading.Thread(target=lambda: subprocess.run(["sample", str(app.pid), "6", "1", "-file", str(OUT / f"{name}.txt")], capture_output=True, check=False, timeout=90))
        look_.start()
        hand.turns(9)
        look_.join()
        app.shot(name, 1)
        note(f"{name}: app {' '.join(f'{a:.1f}' for a, _ in said)} %, window server {' '.join(f'{b:.1f}' for _, b in said)} %; front {first}, app {app.pid}")


class Point(ctypes.Structure):
    _fields_ = (("x", ctypes.c_double), ("y", ctypes.c_double))


class Hand:
    def __init__(self, app):
        at = app.windows()[0]["bounds"]
        self.at = Point(at["x"] + at["width"] * 0.55, at["y"] + at["height"] * 0.5)
        cg = self.cg = ctypes.CDLL(ctypes.util.find_library("CoreGraphics"))
        cg.CGWarpMouseCursorPosition.argtypes = [Point]
        cg.CGEventCreateScrollWheelEvent2.restype = ctypes.c_void_p
        cg.CGEventCreateScrollWheelEvent2.argtypes = [ctypes.c_void_p, ctypes.c_uint32, ctypes.c_uint32] + [ctypes.c_int32] * 3
        cg.CGEventCreateMouseEvent.restype = ctypes.c_void_p
        cg.CGEventCreateMouseEvent.argtypes = [ctypes.c_void_p, ctypes.c_uint32, Point, ctypes.c_uint32]
        cg.CGEventPost.argtypes = [ctypes.c_uint32, ctypes.c_void_p]
        cg.CGWarpMouseCursorPosition(self.at)
        time.sleep(0.2)
        cg.CGEventPost(0, cg.CGEventCreateMouseEvent(None, 5, self.at, 0))
        time.sleep(0.3)

    def turns(self, seconds):
        """The wheel up and down again, 120 times a second, 16 points at a time."""
        began, n = time.time(), 0
        while (now := time.time() - began) < seconds:
            self.cg.CGEventPost(0, self.cg.CGEventCreateScrollWheelEvent2(None, 0, 1, 16 if int(now / 2) % 2 == 0 else -16, 0, 0))
            n += 1
            time.sleep(max(0, began + n / 120 - time.time()))
