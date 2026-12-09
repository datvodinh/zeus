"""Stand-ins for the Cua SDK, the X display and LiveKit, put in place before the sidecar imports them.

Run as a script it installs them and starts the sidecar, so a test can drive the real main loop over pipes.
"""

from __future__ import annotations

import io
import json
import os
import sys
import types
from pathlib import Path
from typing import Any, ClassVar, Self

from PIL import Image

JOURNAL: list[list[Any]] = []
# What the fakes do next; a script run reads the same switches from SANDBOX_FAKE_<NAME>.
SWITCHES: dict[str, bool] = {"resume": False, "connect": False, "xtest": True, "livekit": True, "track": True}
CUA_SIZE = (1024, 768)
X_SIZE = (320, 200)


def note(*event: Any) -> None:
    JOURNAL.append(list(event))
    path = os.environ.get("SANDBOX_FAKE_JOURNAL")
    if path:
        with Path(path).open("a", encoding="utf-8") as f:
            f.write(json.dumps(list(event)) + "\n")


def png(size: tuple[int, int], color: tuple[int, int, int] = (10, 120, 200)) -> bytes:
    buf = io.BytesIO()
    Image.new("RGB", size, color).save(buf, "PNG")
    return buf.getvalue()


class _Recorder:
    """An SDK part whose every method is awaited and written to the journal under its name."""

    def __init__(self, name: str) -> None:
        self._name = name

    def __getattr__(self, method: str) -> Any:
        async def call(*args: Any, **kwargs: Any) -> None:
            note(f"{self._name}.{method}", *args, *([kwargs] if kwargs else []))

        return call


class _Shell:
    async def run(self, cmd: str) -> types.SimpleNamespace:
        note("shell.run", cmd)
        return types.SimpleNamespace(stdout=f"ran {cmd}\n", stderr="", returncode=0)


class FakeSandbox:
    def __init__(self) -> None:
        self.mouse = _Recorder("mouse")
        self.keyboard = _Recorder("keyboard")
        self.clipboard = _Recorder("clipboard")
        self.shell = _Shell()

    async def get_dimensions(self) -> tuple[int, int]:
        return CUA_SIZE

    async def screenshot(self) -> bytes:
        return png(CUA_SIZE)

    @classmethod
    async def resume(cls, name: str) -> Self:
        note("resume", name)
        if not SWITCHES["resume"]:
            raise RuntimeError("not suspended")
        return cls()

    @classmethod
    async def connect(cls, name: str, **kwargs: Any) -> Self:
        note("connect", name, kwargs)
        if not SWITCHES["connect"]:
            raise RuntimeError("not running")
        return cls()

    @classmethod
    async def create(cls, image: Any, **kwargs: Any) -> Self:
        note("create", image, kwargs)
        return cls()

    @classmethod
    def ephemeral(cls, image: Any, **kwargs: Any) -> _Ephemeral:
        note("ephemeral", image, kwargs)
        return _Ephemeral()

    @classmethod
    async def suspend(cls, name: str) -> None:
        note("suspend", name)


class _Ephemeral:
    async def __aenter__(self) -> FakeSandbox:
        note("enter")
        return FakeSandbox()

    async def __aexit__(self, *exc: object) -> None:
        note("exit")


class _CuaImage:
    @staticmethod
    def linux(*args: str) -> list[str]:
        return ["linux", *args]


class FakeDisplay:
    """An X display with a tiny keyboard: a/A, 1/!, Return, Shift, Control, Tab, then free keycodes."""

    A, ONE, RETURN, SHIFT, CONTROL, TAB = 38, 10, 36, 50, 37, 23
    ROWS: ClassVar[dict[int, tuple[int, int]]] = {
        A: (0x61, 0x41),
        ONE: (0x31, 0x21),
        RETURN: (0xFF0D, 0),
        SHIFT: (0xFFE1, 0),
        CONTROL: (0xFFE3, 0),
        TAB: (0xFF09, 0),
    }
    LO, HI = 8, 60
    full = False

    def __init__(self, name: str) -> None:
        note("display", name)
        self.rows = dict(self.ROWS)
        self.display = types.SimpleNamespace(
            info=types.SimpleNamespace(min_keycode=self.LO, max_keycode=self.HI)
        )
        self.root = self

    def has_extension(self, name: str) -> bool:
        return SWITCHES["xtest"]

    def screen(self) -> Self:
        return self

    def get_geometry(self) -> types.SimpleNamespace:
        return types.SimpleNamespace(width=X_SIZE[0], height=X_SIZE[1])

    def get_image(self, *args: int) -> types.SimpleNamespace:
        return types.SimpleNamespace(data=bytes([200, 120, 10, 0]) * (X_SIZE[0] * X_SIZE[1]))

    def keysym_to_keycode(self, sym: int) -> int:
        return next((code for code, row in self.rows.items() if sym in row), 0)

    def keycode_to_keysym(self, code: int, index: int) -> int:
        return self.rows.get(code, (0, 0))[index]

    def get_keyboard_mapping(self, first: int, count: int) -> list[tuple[int, int]]:
        if self.full:
            return [(1, 1)] * count
        return [self.rows.get(code, (0, 0)) for code in range(first, first + count)]

    def change_keyboard_mapping(self, code: int, syms: list[tuple[int, ...]]) -> None:
        note("remap", code, syms[0][0])
        self.rows[code] = (syms[0][0], syms[0][1])

    def sync(self) -> None:
        note("sync")

    def close(self) -> None:
        note("close")


def _fake_input(*event: Any, x: int = 0, y: int = 0) -> None:
    note("input", *event[1:], x, y)


class _Room:
    def __init__(self) -> None:
        self.local_participant = self

    async def connect(self, url: str, token: str) -> None:
        note("room.connect", url, token)
        if not SWITCHES["livekit"]:
            raise ConnectionError("no such room")

    async def publish_track(self, track: Any, opts: Any) -> None:
        if not SWITCHES["track"]:
            raise RuntimeError("track refused")
        note("room.publish", track, opts)

    async def disconnect(self) -> None:
        note("room.disconnect")


class _VideoSource:
    def __init__(self, w: int, h: int, **kwargs: Any) -> None:
        note("source", w, h, kwargs)

    def capture_frame(self, frame: list[Any]) -> None:
        note("frame", *frame)


def _rtc() -> types.ModuleType:
    rtc = types.ModuleType("livekit.rtc")
    rtc.Room = _Room
    rtc.VideoSource = _VideoSource
    rtc.LocalVideoTrack = types.SimpleNamespace(create_video_track=lambda name, _source: name)
    rtc.TrackPublishOptions = lambda **kwargs: {k: v for k, v in kwargs.items() if k != "video_encoding"}
    rtc.TrackSource = types.SimpleNamespace(SOURCE_SCREENSHARE="screenshare")
    rtc.VideoCodec = types.SimpleNamespace(VP8="vp8")
    rtc.VideoEncoding = lambda **kwargs: kwargs
    rtc.VideoBufferType = types.SimpleNamespace(RGBA="rgba")
    rtc.VideoFrame = lambda w, h, kind, data: [w, h, kind, len(data)]
    return rtc


def install() -> None:
    """Replace the three outside libraries. Xlib keeps its real key tables; only the display is ours."""
    cua = types.ModuleType("cua_sandbox")
    cua.Image = _CuaImage
    cua.Sandbox = FakeSandbox
    sys.modules["cua_sandbox"] = cua

    import Xlib.display
    import Xlib.ext.xtest

    Xlib.display.Display = FakeDisplay
    Xlib.ext.xtest.fake_input = _fake_input

    livekit = types.ModuleType("livekit")
    livekit.rtc = _rtc()
    sys.modules["livekit"] = livekit
    sys.modules["livekit.rtc"] = livekit.rtc


if __name__ == "__main__":
    for switch in SWITCHES:
        if (value := os.environ.get(f"SANDBOX_FAKE_{switch.upper()}")) is not None:
            SWITCHES[switch] = value == "1"
    install()
    from sandbox.__main__ import main

    raise SystemExit(main())
