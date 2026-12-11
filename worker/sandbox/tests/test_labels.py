"""The label under a point or in focus: the accessibility name, then OCR, else nothing, within the wait."""

from __future__ import annotations

import asyncio
import io
import sys
import time
from typing import TYPE_CHECKING, Any

import fakes
import pytest
from conftest import sidecar
from PIL import Image, ImageDraw

from sandbox import labels
from sandbox.backends import CuaBackend, FakeBackend, HostBackend

if TYPE_CHECKING:
    from pathlib import Path

BLUE, WHITE, GREY, BLACK = (26, 115, 232), (255, 255, 255), (239, 239, 239), (0, 0, 0)


def page(button: tuple[int, int, int], text: tuple[int, int, int]) -> bytes:
    """A white page with one button at (100, 100)-(230, 137) whose text is a dark or light bar."""
    im = Image.new("RGB", (400, 240), WHITE)
    d = ImageDraw.Draw(im)
    d.rectangle([60, 100, 190, 137], fill=GREY, outline=(118, 118, 118))
    d.rectangle([200, 100, 330, 137], fill=button)
    d.text((240, 112), "Send", fill=text)
    buf = io.BytesIO()
    im.save(buf, "PNG")
    return buf.getvalue()


class Screen:
    """A desktop whose accessibility answer, speed and pixels the test sets."""

    def __init__(self, name: str | None = "", shot: bytes = b"", delay: float = 0.0) -> None:
        self.name, self.shot, self.delay = name, shot, delay
        self.asked: list[str] = []

    async def ax_at(self, x: int, y: int) -> str:
        self.asked.append(f"at {x},{y}")
        await asyncio.sleep(self.delay)
        if self.name is None:
            raise RuntimeError("no AT-SPI bus")
        return self.name

    async def ax_focused(self) -> str:
        self.asked.append("focus")
        await asyncio.sleep(self.delay)
        if self.name is None:
            raise RuntimeError("no AT-SPI bus")
        return self.name

    async def screenshot(self) -> bytes:
        return self.shot


def reads(text: str) -> Any:
    seen: list[Image.Image] = []

    async def ocr(im: Image.Image) -> str:
        seen.append(im)
        return text

    ocr.seen = seen  # type: ignore[attr-defined]
    return ocr


def test_the_accessibility_name_comes_first() -> None:
    ocr = reads("Delete")
    got = asyncio.run(labels.label_at(Screen("Send"), 5, 6, ocr=ocr))
    assert got == {"label": "Send", "source": "ax"}
    assert ocr.seen == []


@pytest.mark.parametrize("name", ["", None])
def test_ocr_reads_the_button_when_there_is_no_name(name: str | None) -> None:
    ocr = reads(". Send |\n")
    got = asyncio.run(labels.label_at(Screen(name, page(BLUE, WHITE)), 265, 118, ocr=ocr))
    assert got == {"label": "Send", "source": "ocr"}
    assert len(ocr.seen) == 1


def test_no_name_and_no_text_is_no_label() -> None:
    assert asyncio.run(labels.label_at(Screen("", page(BLUE, WHITE)), 265, 118, ocr=reads(" |\n"))) == {
        "label": "",
        "source": "",
    }


def test_a_desktop_that_does_not_answer_gives_no_label_within_the_wait() -> None:
    start = time.monotonic()
    got = asyncio.run(labels.label_at(Screen("Send", delay=5), 1, 2, ocr=reads("Send"), wait=0.2))
    focus = asyncio.run(labels.focused_label(Screen("Send", delay=5), wait=0.2))
    assert got == focus == {"label": "", "source": ""}
    assert time.monotonic() - start < 2


def test_the_focused_label_is_the_accessibility_name_only() -> None:
    assert asyncio.run(labels.focused_label(Screen("Reply all"))) == {"label": "Reply all", "source": "ax"}
    assert asyncio.run(labels.focused_label(Screen(None))) == {"label": "", "source": ""}


@pytest.mark.parametrize(("button", "text"), [(BLUE, WHITE), (GREY, BLACK), (BLACK, WHITE)])
def test_the_crop_is_the_button_alone_with_black_text_on_white(
    button: tuple[int, int, int], text: tuple[int, int, int]
) -> None:
    crop = labels.button_crop(page(button, text), 265, 118)
    assert crop is not None
    # The button is 131 by 38 pixels, four times larger, with a 20 pixel margin.
    assert crop.size == (131 * 4 + 40, 38 * 4 + 40)
    assert crop.getpixel((5, 5)) == 255
    blacks = crop.tobytes().count(0)
    assert 0 < blacks < crop.width * crop.height // 4


def test_a_plain_area_has_nothing_to_read() -> None:
    im = Image.new("RGB", (400, 240), WHITE)
    buf = io.BytesIO()
    im.save(buf, "PNG")
    assert labels.button_crop(buf.getvalue(), 200, 120) is None


@pytest.mark.parametrize(
    ("raw", "want"),
    [
        (". Send |", "Send"),
        ("Place order  B", "Place order B"),
        ("Close account\n", "Close account"),
        ("| = ¢", ""),
        ("Don't save", "Don't save"),
        ("Envoyer", "Envoyer"),
        ("4 items 12", "items"),
    ],
)
def test_clean_keeps_the_words(raw: str, want: str) -> None:
    assert labels.clean(raw) == want


def test_a_desktop_without_atspi_answers_empty() -> None:
    # The sidecar's own Python has no AT-SPI bindings, as a desktop without them.
    assert asyncio.run(labels.run_atspi([sys.executable], ["at", "1", "2"])) == ""


def test_the_cua_desktop_runs_the_script_in_the_desktop_on_its_session_bus() -> None:
    b = CuaBackend()
    b.sb = fakes.FakeSandbox()
    assert asyncio.run(b.ax_at(5, 6)).startswith("ran ")
    asyncio.run(b.ax_focused())
    cmds = [e[1] for e in fakes.JOURNAL if e[0] == "shell.run"]
    assert len(cmds) == 2
    assert all("DBUS_SESSION_BUS_ADDRESS=${DBUS_SESSION_BUS_ADDRESS:-unix:path=" in c for c in cmds)
    assert all("python3 -c" in c and "Atspi" in c for c in cmds)
    assert cmds[0].endswith(" at 5 6")
    assert cmds[1].endswith(" focus")


def test_the_real_screen_runs_the_script_on_its_display(monkeypatch: pytest.MonkeyPatch) -> None:
    calls: list[tuple[list[str], list[str], str]] = []

    async def run(prefix: list[str], args: list[str], env: dict[str, str] | None = None) -> str:
        calls.append((prefix, args, (env or {}).get("DISPLAY", "")))
        return "Send"

    monkeypatch.setattr("sandbox.backends.run_atspi", run)
    b = HostBackend(display=":7")
    assert asyncio.run(b.ax_at(1, 2)) == "Send"
    assert asyncio.run(b.ax_focused()) == "Send"
    assert [(a, d) for _, a, d in calls] == [(["at", "1", "2"], ":7"), (["focus"], ":7")]


def test_the_test_desktop_names_its_buttons_and_what_has_focus() -> None:
    b = FakeBackend()
    left, top, right, bottom = FakeBackend.BUTTONS["Send"]
    x, y = (left + right) // 2, (top + bottom) // 2

    async def session() -> list[Any]:
        out: list[Any] = [await labels.label_at(b, x, y), await labels.label_at(b, 300, 230)]
        out.append(await labels.focused_label(b))
        await b.click(x, y, "left")
        out.append(await labels.focused_label(b))
        return out

    on, off, before, after = asyncio.run(session())
    assert on == {"label": "Send", "source": "ax"}
    assert off["source"] != "ax"
    assert before == {"label": "", "source": ""}
    assert after == {"label": "Send", "source": "ax"}


def test_the_sidecar_answers_label_at_and_focused_label(tmp_path: Path) -> None:
    left, top, right, bottom = FakeBackend.BUTTONS["Delete draft"]
    x, y = (left + right) // 2, (top + bottom) // 2
    run = sidecar(
        ["fake"],
        [
            {"id": 1, "method": "label_at", "params": {"x": x, "y": y}},
            {"id": 2, "method": "click", "params": {"x": x, "y": y}},
            {"id": 3, "method": "focused_label"},
        ],
        tmp_path,
    )
    assert run.code == 0
    assert [r["result"] for r in run.replies] == [
        {"label": "Delete draft", "source": "ax"},
        {},
        {"label": "Delete draft", "source": "ax"},
    ]
