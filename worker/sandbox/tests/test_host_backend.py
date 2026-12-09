"""The real-screen backend against a faked X display: which XTEST events each action sends."""

from __future__ import annotations

import asyncio
import io

import fakes
import pytest
from fakes import FakeDisplay as Kb
from PIL import Image
from Xlib import X

from sandbox.backends import HostBackend

SPARE = Kb.HI


def started() -> HostBackend:
    b = HostBackend(display=":5")
    asyncio.run(b.start())
    fakes.JOURNAL.clear()
    return b


def inputs() -> list[list[int]]:
    return [e[1:] for e in fakes.JOURNAL if e[0] == "input"]


def taps(*codes: int) -> list[list[int]]:
    """Keys pressed in order and released in reverse, as one chord."""
    return [[X.KeyPress, c, 0, 0] for c in codes] + [[X.KeyRelease, c, 0, 0] for c in reversed(codes)]


def test_host_display_comes_from_the_argument_then_the_environment_then_zero(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    assert HostBackend().display_name == ":0"
    monkeypatch.setenv("DISPLAY", ":3")
    assert HostBackend().display_name == ":3"
    assert HostBackend(display=":9").display_name == ":9"


def test_host_start_opens_the_display_and_reports_the_screen_size() -> None:
    assert asyncio.run(HostBackend(display=":5").start()) == {"width": 320, "height": 200}
    assert fakes.JOURNAL == [["display", ":5"]]


def test_host_start_refuses_a_display_without_xtest() -> None:
    fakes.SWITCHES["xtest"] = False
    with pytest.raises(RuntimeError, match="display :5 has no XTEST"):
        asyncio.run(HostBackend(display=":5").start())


def test_host_screenshot_is_a_jpeg_of_the_screen_with_bgrx_read_as_rgb() -> None:
    im = Image.open(io.BytesIO(asyncio.run(started().screenshot())))
    assert (im.format, im.size) == ("JPEG", (320, 200))
    r, g, b = im.getpixel((160, 100))
    assert (abs(r - 10) < 6, abs(g - 120) < 6, abs(b - 200) < 6) == (True, True, True)


@pytest.mark.parametrize(
    ("button", "detail", "times"),
    [("left", 1, 1), ("middle", 2, 1), ("right", 3, 1), ("double", 1, 2), ("unknown", 1, 1)],
)
def test_host_click_moves_then_presses_and_releases_the_button(button: str, detail: int, times: int) -> None:
    asyncio.run(started().click(30, 40, button))
    press = [[X.ButtonPress, detail, 0, 0], [X.ButtonRelease, detail, 0, 0]]
    assert inputs() == [[X.MotionNotify, 0, 30, 40], *press * times]
    assert fakes.JOURNAL[-1] == ["sync"]


@pytest.mark.parametrize(("dy", "button", "times"), [(3, 5, 3), (-2, 4, 2), (0, 4, 0)])
def test_host_scroll_presses_the_wheel_button_once_a_step(dy: int, button: int, times: int) -> None:
    asyncio.run(started().scroll(7, 8, dy))
    step = [[X.ButtonPress, button, 0, 0], [X.ButtonRelease, button, 0, 0]]
    assert inputs() == [[X.MotionNotify, 0, 7, 8], *step * times]


def test_host_move_sends_one_motion_event() -> None:
    asyncio.run(started().move(12, 34))
    assert [["input", X.MotionNotify, 0, 12, 34], ["sync"]] == fakes.JOURNAL


def test_host_drag_holds_the_button_along_a_path_that_ends_on_the_target() -> None:
    asyncio.run(started().drag(0, 100, 120, 40, "right"))
    events = inputs()
    assert events[:2] == [[X.MotionNotify, 0, 0, 100], [X.ButtonPress, 3, 0, 0]]
    assert events[-2:] == [[X.MotionNotify, 0, 120, 40], [X.ButtonRelease, 3, 0, 0]]
    path = [(e[2], e[3]) for e in events[2:-1]]
    assert len(path) == 12
    assert path == sorted(path, key=lambda p: (p[0], -p[1]))


@pytest.mark.parametrize(
    ("keys", "codes"),
    [
        ("a", [Kb.A]),
        ("A", [Kb.SHIFT, Kb.A]),
        ("1", [Kb.ONE]),
        ("!", [Kb.SHIFT, Kb.ONE]),
        ("enter", [Kb.RETURN]),
        ("Return", [Kb.RETURN]),
        ("ENTER", [Kb.RETURN]),
        ("ctrl+a", [Kb.CONTROL, Kb.A]),
        (" control + shift+a ", [Kb.CONTROL, Kb.SHIFT, Kb.A]),
        ("ctrl+A", [Kb.CONTROL, Kb.SHIFT, Kb.A]),
        ("tab", [Kb.TAB]),
    ],
)
def test_host_key_presses_the_chord_in_order_adding_shift_for_a_shifted_symbol(
    keys: str, codes: list[int]
) -> None:
    asyncio.run(started().key(keys))
    assert inputs() == taps(*codes)
    assert fakes.JOURNAL[-1] == ["sync"]


def test_host_key_refuses_an_unknown_name_before_pressing_anything() -> None:
    b = started()
    with pytest.raises(ValueError, match="unknown key nosuchkey"):
        asyncio.run(b.key("ctrl+nosuchkey"))
    assert inputs() == []


@pytest.mark.parametrize(("char", "sym"), [("é", 0xE9), ("€", 0x010020AC), ("語", 0x01008A9E)])
def test_host_key_absent_from_the_keyboard_is_mapped_onto_a_free_keycode(char: str, sym: int) -> None:
    asyncio.run(started().key(char))
    assert fakes.JOURNAL[0] == ["remap", SPARE, sym]
    assert inputs() == taps(SPARE)


def test_host_reuses_one_free_keycode_for_every_missing_character() -> None:
    asyncio.run(started().type("é€"))
    assert [e for e in fakes.JOURNAL if e[0] == "remap"] == [
        ["remap", SPARE, 0xE9],
        ["remap", SPARE, 0x010020AC],
    ]
    assert inputs() == taps(SPARE) * 2


def test_host_refuses_a_missing_character_when_no_keycode_is_free() -> None:
    b = started()
    Kb.full = True
    with pytest.raises(ValueError, match="no free keycode"):
        asyncio.run(b.key("é"))
    assert inputs() == []


def test_host_type_presses_each_character_and_turns_newline_and_tab_into_keys() -> None:
    asyncio.run(started().type("a\n\tA"))
    assert inputs() == [*taps(Kb.A), *taps(Kb.RETURN), *taps(Kb.TAB), *taps(Kb.SHIFT, Kb.A)]


def test_host_type_of_nothing_sends_nothing() -> None:
    asyncio.run(started().type(""))
    assert fakes.JOURNAL == []


def test_host_paste_types_the_text_because_the_real_clipboard_is_left_alone() -> None:
    asyncio.run(started().paste("a1"))
    assert inputs() == [*taps(Kb.A), *taps(Kb.ONE)]


def test_host_has_no_shell() -> None:
    out = asyncio.run(started().shell("rm -rf /"))
    assert out == {"stdout": "", "stderr": "the real screen has no shell; use your own", "code": 127}
    assert fakes.JOURNAL == []


def test_host_stop_closes_the_display_once_and_before_start_does_nothing() -> None:
    asyncio.run(HostBackend().stop())
    assert fakes.JOURNAL == []
    b = started()

    async def stop_twice() -> None:
        await b.stop()
        await b.stop()

    asyncio.run(stop_twice())
    assert fakes.JOURNAL == [["close"]]
