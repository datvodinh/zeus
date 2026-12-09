"""The Cua sandbox backend against a recorded SDK, and the drawn desktop the end-to-end tests use."""

from __future__ import annotations

import asyncio
import io
from typing import Any

import fakes
import pytest
from PIL import Image

from sandbox.backends import CuaBackend, FakeBackend

OPTIONS = {"kind": "container", "runtime": "runc", "telemetry_enabled": False}


def started(**kwargs: Any) -> CuaBackend:
    b = CuaBackend(**kwargs)
    asyncio.run(b.start())
    fakes.JOURNAL.clear()
    return b


def test_cua_without_a_name_enters_an_ephemeral_sandbox_and_reports_its_size() -> None:
    b = CuaBackend()
    assert asyncio.run(b.start()) == {"width": 1024, "height": 768}
    assert fakes.JOURNAL == [["ephemeral", ["linux"], OPTIONS], ["enter"]]


def test_cua_start_turns_telemetry_off_unless_the_environment_already_chose(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    monkeypatch.delenv("CUA_TELEMETRY", raising=False)
    asyncio.run(CuaBackend().start())
    assert __import__("os").environ["CUA_TELEMETRY"] == "0"
    monkeypatch.setenv("CUA_TELEMETRY", "1")
    asyncio.run(CuaBackend().start())
    assert __import__("os").environ["CUA_TELEMETRY"] == "1"


def test_cua_runtime_comes_from_the_argument_then_the_environment_then_runc(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    assert CuaBackend().runtime == "runc"
    monkeypatch.setenv("SANDBOX_RUNTIME", "runsc")
    assert CuaBackend().runtime == "runsc"
    assert CuaBackend(runtime="kata").runtime == "kata"
    asyncio.run(CuaBackend(image="ubuntu:24.04").start())
    assert fakes.JOURNAL[0] == ["ephemeral", ["linux", "ubuntu:24.04"], {**OPTIONS, "runtime": "runsc"}]


@pytest.mark.parametrize(
    ("resume", "connect", "steps"),
    [
        (True, True, ["resume"]),
        (False, True, ["resume", "connect"]),
        (False, False, ["resume", "connect", "create"]),
    ],
)
def test_named_cua_desktop_resumes_else_connects_else_is_created(
    resume: bool, connect: bool, steps: list[str]
) -> None:
    fakes.SWITCHES.update(resume=resume, connect=connect)
    b = CuaBackend(name="standing")
    assert asyncio.run(b.start()) == {"width": 1024, "height": 768}
    assert [e[0] for e in fakes.JOURNAL] == steps
    if steps[-1] == "create":
        assert fakes.JOURNAL[-1] == ["create", ["linux"], {"name": "standing", **OPTIONS}]


def test_named_cua_desktop_is_suspended_on_stop_and_a_second_stop_does_nothing() -> None:
    b = started(name="standing")

    async def stop_twice() -> None:
        await b.stop()
        await b.stop()

    asyncio.run(stop_twice())
    assert fakes.JOURNAL == [["suspend", "standing"]]


def test_ephemeral_cua_sandbox_is_left_on_stop_and_a_second_stop_does_nothing() -> None:
    b = started()

    async def stop_twice() -> None:
        await b.stop()
        await b.stop()

    asyncio.run(stop_twice())
    assert fakes.JOURNAL == [["exit"]]


def test_cua_stop_before_start_does_nothing() -> None:
    asyncio.run(CuaBackend().stop())
    asyncio.run(CuaBackend(name="standing").stop())
    assert fakes.JOURNAL == []


@pytest.mark.parametrize(
    ("button", "call"),
    [
        ("left", "click"),
        ("right", "right_click"),
        ("double", "double_click"),
        ("middle", "click"),
        ("", "click"),
    ],
)
def test_cua_click_maps_the_button_to_the_sdk_call(button: str, call: str) -> None:
    asyncio.run(started().click(11, 22, button))
    assert [[f"mouse.{call}", 11, 22]] == fakes.JOURNAL


@pytest.mark.parametrize(
    ("keys", "events"),
    [
        ("enter", [["keypress", "enter"]]),
        (" enter ", [["keypress", "enter"]]),
        ("ctrl+c", [["key_down", "ctrl"], ["keypress", "c"], ["key_up", "ctrl"]]),
        (
            "ctrl + shift+ t",
            [
                ["key_down", "ctrl"],
                ["key_down", "shift"],
                ["keypress", "t"],
                ["key_up", "shift"],
                ["key_up", "ctrl"],
            ],
        ),
        ("ctrl++c", [["key_down", "ctrl"], ["keypress", "c"], ["key_up", "ctrl"]]),
    ],
)
def test_cua_key_holds_modifiers_around_the_last_key_and_releases_in_reverse(
    keys: str, events: list[list[str]]
) -> None:
    asyncio.run(started().key(keys))
    assert [[f"keyboard.{name}", key] for name, key in events] == fakes.JOURNAL


def test_cua_pointer_and_text_calls_pass_their_arguments_through() -> None:
    b = started()

    async def act() -> dict:
        await b.type("héllo")
        await b.scroll(1, 2, -3)
        await b.move(4, 5)
        await b.drag(1, 2, 3, 4, "right")
        return await b.shell("echo hi")

    assert asyncio.run(act()) == {"stdout": "ran echo hi\n", "stderr": "", "code": 0}
    assert fakes.JOURNAL == [
        ["keyboard.type", "héllo"],
        ["mouse.scroll", 1, 2, 0, -3],
        ["mouse.move", 4, 5],
        ["mouse.drag", 1, 2, 3, 4, {"button": "right"}],
        ["shell.run", "echo hi"],
    ]


def test_cua_paste_sets_the_clipboard_then_presses_ctrl_v() -> None:
    asyncio.run(started().paste("secret"))
    assert fakes.JOURNAL == [
        ["clipboard.set", "secret"],
        ["keyboard.key_down", "ctrl"],
        ["keyboard.keypress", "v"],
        ["keyboard.key_up", "ctrl"],
    ]


def test_cua_screenshot_is_the_sdk_bytes_unchanged() -> None:
    assert asyncio.run(started().screenshot()) == fakes.png(fakes.CUA_SIZE)


def test_fake_desktop_is_a_1280_by_800_jpeg() -> None:
    b = FakeBackend()
    assert asyncio.run(b.start()) == {"width": 1280, "height": 800}
    im = Image.open(io.BytesIO(asyncio.run(b.screenshot())))
    assert (im.format, im.size) == ("JPEG", (1280, 800))


def test_fake_desktop_draws_what_was_typed_clicked_and_pressed() -> None:
    b = FakeBackend()

    async def session() -> list[bytes]:
        shots = [await b.screenshot()]
        await b.type("hello")
        shots.append(await b.screenshot())
        await b.click(640, 500, "left")
        shots.append(await b.screenshot())
        await b.key("ctrl+a")
        shots.append(await b.screenshot())
        return shots

    shots = asyncio.run(session())
    assert len(set(shots)) == len(shots)
    box = Image.open(io.BytesIO(shots[1])).crop((200, 200, 1080, 260))
    assert box.tobytes() != Image.open(io.BytesIO(shots[0])).crop((200, 200, 1080, 260)).tobytes()
    assert Image.open(io.BytesIO(shots[2])).getpixel((646, 500)) != Image.open(io.BytesIO(shots[1])).getpixel(
        (646, 500)
    )


def test_fake_desktop_keeps_a_record_of_every_action() -> None:
    b = FakeBackend()

    async def session() -> dict:
        await b.type("ab")
        await b.paste("cd")
        await b.click(1, 2, "right")
        await b.key("enter")
        await b.scroll(0, 0, -5)
        await b.move(3, 4)
        await b.drag(1, 2, 3, 4, "left")
        await b.stop()
        return await b.shell("ls")

    assert asyncio.run(session()) == {"stdout": "", "stderr": "no shell in the test desktop", "code": 127}
    assert (b.typed, b.clicks) == ("abcd", [(1, 2)])
    assert b.keys == ["enter", "scroll -5", "move 3,4", "drag 1,2-3,4"]


def test_fake_desktop_screenshot_survives_a_long_history() -> None:
    b = FakeBackend()

    async def session() -> bytes:
        await b.type("x" * 5000)
        for i in range(200):
            await b.click(i * 100, -i, "left")
            await b.key(f"k{i}")
        return await b.screenshot()

    assert Image.open(io.BytesIO(asyncio.run(session()))).size == (1280, 800)
