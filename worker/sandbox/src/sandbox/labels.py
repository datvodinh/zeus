"""The words under a point or in focus, so the daemon can tell a click on Send from a click on a text field.

The accessibility name (AT-SPI) comes first, OCR of a 240 by 80 box around the point second. Spike S2: Firefox
names every button, Chromium none unless started with --force-renderer-accessibility, and Tesseract reads 40
of 40 buttons once the button is cut out and its text made black on white.
"""

from __future__ import annotations

import asyncio
import io
import os
import re
import shutil
from collections import Counter
from typing import TYPE_CHECKING, Protocol

from PIL import Image

if TYPE_CHECKING:
    from collections.abc import Awaitable, Callable

WAIT_S = 2.0
BOX_W, BOX_H = 240, 80
# How far (summed over R, G and B) a pixel may be from the button's colour and still count as the button.
NEAR = 40

# Runs with the desktop's own python3, which has the AT-SPI bindings: `at X Y` or `focus`, prints one name.
ATSPI = r"""
import sys
import gi
gi.require_version("Atspi", "2.0")
from gi.repository import Atspi

SKIP = {"frame", "document web", "document frame", "panel", "filler", "section", "window"}

def named(a):
    for _ in range(4):
        if a is None:
            return ""
        name = (a.get_name() or "").strip()
        if name or a.get_role_name() in SKIP:
            return name
        a = a.get_parent()
    return ""

def windows():
    d = Atspi.get_desktop(0)
    out = []
    for i in range(d.get_child_count()):
        app = d.get_child_at_index(i)
        for j in range(app.get_child_count() if app else 0):
            w = app.get_child_at_index(j)
            if w is not None and w.get_state_set().contains(Atspi.StateType.SHOWING):
                out.append(w)
    out.sort(key=lambda w: not w.get_state_set().contains(Atspi.StateType.ACTIVE))
    return out

def at(x, y):
    for w in windows():
        cur = w
        for _ in range(60):
            c = cur.get_component_iface()
            nxt = c.get_accessible_at_point(x, y, Atspi.CoordType.SCREEN) if c else None
            if nxt is None or nxt == cur:
                break
            cur = nxt
        if cur is not w:
            return named(cur)
    return ""

def focused(a, depth=0):
    if a is None or depth > 60:
        return None
    if a.get_state_set().contains(Atspi.StateType.FOCUSED) and a.get_role_name() not in SKIP:
        return a
    for i in range(a.get_child_count()):
        f = focused(a.get_child_at_index(i), depth + 1)
        if f is not None:
            return f
    return None

if sys.argv[1] == "at":
    print(at(int(sys.argv[2]), int(sys.argv[3])))
else:
    ws = [w for w in windows() if w.get_state_set().contains(Atspi.StateType.ACTIVE)]
    print(named(focused(ws[0])) if ws else "")
"""


class Screen(Protocol):
    async def screenshot(self) -> bytes: ...
    async def ax_at(self, x: int, y: int) -> str: ...
    async def ax_focused(self) -> str: ...


def clean(text: str) -> str:
    """Words only: OCR leaves stray marks around a button's edge."""
    words = re.findall(r"[^\W\d_]+(?:'[^\W\d_]+)?", text)
    return " ".join(w for w in words if len(w) > 1 or w.isupper())[:120]


async def run_atspi(prefix: list[str], args: list[str], env: dict[str, str] | None = None) -> str:
    """The AT-SPI script under prefix (a python3), or empty when the desktop has no AT-SPI."""
    proc = await asyncio.create_subprocess_exec(
        *prefix,
        "-c",
        ATSPI,
        *args,
        stdout=asyncio.subprocess.PIPE,
        stderr=asyncio.subprocess.DEVNULL,
        env=env,
    )
    try:
        out, _ = await asyncio.wait_for(proc.communicate(), WAIT_S)
    finally:
        if proc.returncode is None:
            proc.kill()
    return out.decode(errors="replace").strip() if proc.returncode == 0 else ""


def button_crop(shot: bytes, x: int, y: int) -> Image.Image | None:
    """The button under (x, y) cut from a 240 by 80 box, four times larger, its text black on white.

    The button is the area of the colour around the point (its most common colour there), so its border and
    its neighbours drop out; the text is what differs from that colour, on whichever side of it the text lies.
    """
    im = Image.open(io.BytesIO(shot)).convert("RGB")
    left, top = x - BOX_W // 2, y - BOX_H // 2
    box = im.crop((left, top, left + BOX_W, top + BOX_H))
    px = box.load()
    cx, cy = BOX_W // 2, BOX_H // 2
    around = [(i, j) for i in range(cx - 12, cx + 12) for j in range(cy - 6, cy + 6)]
    bg = Counter(px[i, j] for i, j in around).most_common(1)[0][0]

    def near(p: tuple[int, int, int]) -> bool:
        return sum(abs(a - b) for a, b in zip(p, bg, strict=True)) <= NEAR

    seen: set[tuple[int, int]] = set()
    todo = [p for p in around if near(px[p])]
    while todo:
        i, j = todo.pop()
        if (i, j) in seen or not (0 <= i < BOX_W and 0 <= j < BOX_H) or not near(px[i, j]):
            continue
        seen.add((i, j))
        todo += [(i + 1, j), (i - 1, j), (i, j + 1), (i, j - 1)]
    if not seen:
        return None
    xs, ys = [i for i, _ in seen], [j for _, j in seen]
    g = box.crop((min(xs), min(ys), max(xs) + 1, max(ys) + 1)).convert("L")
    g = g.resize((g.width * 4, g.height * 4), Image.Resampling.LANCZOS)
    bgl = round(0.299 * bg[0] + 0.587 * bg[1] + 0.114 * bg[2])
    lo, hi = g.getextrema()
    far = lo if bgl - lo >= hi - bgl else hi
    if far == bgl:
        return None
    cut = (bgl + far) / 2
    dark = far < bgl
    out = g.point(lambda v: 0 if (v < cut if dark else v > cut) else 255)
    page = Image.new("L", (out.width + 40, out.height + 40), 255)
    page.paste(out, (20, 20))
    return page


async def tesseract(im: Image.Image) -> str:
    """One line of text read by Tesseract, or empty where this computer has none."""
    exe = shutil.which("tesseract")
    if exe is None:
        return ""
    buf = io.BytesIO()
    im.save(buf, "PNG")
    proc = await asyncio.create_subprocess_exec(
        exe,
        "stdin",
        "stdout",
        "--psm",
        "7",
        stdin=asyncio.subprocess.PIPE,
        stdout=asyncio.subprocess.PIPE,
        stderr=asyncio.subprocess.DEVNULL,
    )
    try:
        out, _ = await asyncio.wait_for(proc.communicate(buf.getvalue()), WAIT_S)
    finally:
        if proc.returncode is None:
            proc.kill()
    return out.decode(errors="replace")


async def _within(read: Awaitable[dict], wait: float) -> dict:
    try:
        return await asyncio.wait_for(read, wait)
    except TimeoutError:
        return {"label": "", "source": ""}


async def label_at(
    b: Screen,
    x: int,
    y: int,
    ocr: Callable[[Image.Image], Awaitable[str]] = tesseract,
    wait: float = WAIT_S,
) -> dict:
    async def read() -> dict:
        try:
            name = clean(await b.ax_at(x, y))
        except Exception:  # noqa: BLE001 - a desktop with no accessibility falls through to OCR
            name = ""
        if name:
            return {"label": name, "source": "ax"}
        crop = button_crop(await b.screenshot(), x, y)
        text = clean(await ocr(crop)) if crop is not None else ""
        return {"label": text, "source": "ocr" if text else ""}

    return await _within(read(), wait)


async def focused_label(b: Screen, wait: float = WAIT_S) -> dict:
    async def read() -> dict:
        try:
            name = clean(await b.ax_focused())
        except Exception:  # noqa: BLE001 - no accessibility: no label, the intent decides
            name = ""
        return {"label": name, "source": "ax" if name else ""}

    return await _within(read(), wait)


def desktop_python() -> list[str]:
    """The system python3, which has the AT-SPI bindings the sidecar's own environment lacks."""
    return ["/usr/bin/python3"] if os.path.exists("/usr/bin/python3") else ["python3"]  # noqa: PTH110
