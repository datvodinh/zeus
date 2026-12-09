"""The JSON-RPC dispatcher, the JPEG helper and the command line, with the backend recorded."""

from __future__ import annotations

import asyncio
import base64
import io
import sys
from typing import Any

import pytest
from fakes import png
from PIL import Image, UnidentifiedImageError

import sandbox
from sandbox import __main__ as sidecar
from sandbox.backends import CuaBackend, FakeBackend, HostBackend


class Recorder:
    """A backend and a live track in one: every call is kept as (name, arguments)."""

    def __init__(self) -> None:
        self.calls: list[tuple[Any, ...]] = []

    def __getattr__(self, name: str) -> Any:
        async def call(*args: Any) -> Any:
            self.calls.append((name, *args))
            if name == "screenshot":
                return png((200, 100))
            return {"from": name} if name in {"start", "shell", "publish"} else None

        return call


def dispatch(method: str, params: dict[str, Any]) -> tuple[dict[str, Any], list[tuple[Any, ...]]]:
    backend, live = Recorder(), Recorder()
    out = asyncio.run(sidecar.handle(backend, live, method, params))
    return out, [("b", *c) for c in backend.calls] + [("live", *c) for c in live.calls]


def jpeg(size: tuple[int, int]) -> bytes:
    buf = io.BytesIO()
    Image.new("RGB", size, (1, 2, 3)).save(buf, "JPEG")
    return buf.getvalue()


@pytest.mark.parametrize(
    ("method", "params", "result", "calls"),
    [
        ("start", {}, {"from": "start"}, [("b", "start")]),
        ("click", {"x": 5, "y": 6}, {}, [("b", "click", 5, 6, "left")]),
        ("click", {"x": "7", "y": 8.9, "button": "right"}, {}, [("b", "click", 7, 8, "right")]),
        ("type", {"text": "hi"}, {}, [("b", "type", "hi")]),
        ("key", {"keys": "ctrl+c"}, {}, [("b", "key", "ctrl+c")]),
        ("scroll", {}, {}, [("b", "scroll", 640, 400, 3)]),
        ("scroll", {"x": 1, "y": 2, "dy": -4}, {}, [("b", "scroll", 1, 2, -4)]),
        ("move", {"x": 9, "y": 10}, {}, [("b", "move", 9, 10)]),
        ("drag", {"x": 1, "y": 2, "to_x": 3, "to_y": 4}, {}, [("b", "drag", 1, 2, 3, 4, "left")]),
        (
            "drag",
            {"x": 1, "y": 2, "to_x": 3, "to_y": 4, "button": "middle"},
            {},
            [("b", "drag", 1, 2, 3, 4, "middle")],
        ),
        ("paste", {"text": "clip"}, {}, [("b", "paste", "clip")]),
        ("shell", {"cmd": "ls"}, {"from": "shell"}, [("b", "shell", "ls")]),
        (
            "publish",
            {"url": "wss://x", "token": "t"},
            {"from": "publish"},
            [("live", "publish", "wss://x", "t", 10, 1280)],
        ),
        (
            "publish",
            {"url": "wss://x", "token": "t", "fps": 5, "max_width": 640},
            {"from": "publish"},
            [("live", "publish", "wss://x", "t", 5, 640)],
        ),
        ("unpublish", {}, {}, [("live", "stop")]),
        ("stop", {}, {}, [("b", "stop"), ("live", "stop")]),
        ("version", {}, {"version": sandbox.__version__}, []),
    ],
)
def test_each_method_reaches_its_backend_call_with_typed_arguments(
    method: str, params: dict[str, Any], result: dict[str, Any], calls: list[tuple[Any, ...]]
) -> None:
    assert dispatch(method, params) == (result, calls)


def test_screenshot_returns_base64_jpeg_and_the_screen_size() -> None:
    out, calls = dispatch("screenshot", {})
    assert calls == [("b", "screenshot")]
    assert (out["width"], out["height"]) == (200, 100)
    im = Image.open(io.BytesIO(base64.b64decode(out["jpeg"], validate=True)))
    assert (im.format, im.size) == ("JPEG", (200, 100))


def test_screenshot_max_width_shrinks_the_picture_but_reports_the_real_screen() -> None:
    out, _ = dispatch("screenshot", {"max_width": 50, "quality": 30})
    assert (out["width"], out["height"]) == (200, 100)
    assert Image.open(io.BytesIO(base64.b64decode(out["jpeg"]))).size == (50, 25)


@pytest.mark.parametrize("method", ["", "Start", "reboot", "__class__", "start "])
def test_unknown_method_is_refused_and_touches_nothing(method: str) -> None:
    backend, live = Recorder(), Recorder()
    with pytest.raises(ValueError, match="unknown method"):
        asyncio.run(sidecar.handle(backend, live, method, {}))
    assert backend.calls == []
    assert live.calls == []


@pytest.mark.parametrize(
    ("method", "params", "missing"),
    [
        ("click", {"y": 1}, "x"),
        ("click", {"x": 1}, "y"),
        ("type", {}, "text"),
        ("key", {}, "keys"),
        ("move", {"x": 1}, "y"),
        ("drag", {"x": 1, "y": 2, "to_x": 3}, "to_y"),
        ("paste", {}, "text"),
        ("shell", {}, "cmd"),
        ("publish", {"token": "t"}, "url"),
        ("publish", {"url": "u"}, "token"),
    ],
)
def test_missing_parameter_is_refused_before_the_backend_is_called(
    method: str, params: dict[str, Any], missing: str
) -> None:
    backend, live = Recorder(), Recorder()
    with pytest.raises(KeyError, match=missing):
        asyncio.run(sidecar.handle(backend, live, method, params))
    assert backend.calls == []
    assert live.calls == []


@pytest.mark.parametrize(
    ("method", "params"),
    [
        ("click", {"x": "left", "y": 1}),
        ("click", {"x": None, "y": 1}),
        ("click", {"x": [1], "y": 1}),
        ("move", {"x": 1, "y": {}}),
        ("scroll", {"dy": "down"}),
        ("drag", {"x": 1, "y": 2, "to_x": "a", "to_y": 4}),
        ("screenshot", {"quality": "high"}),
        ("publish", {"url": "u", "token": "t", "fps": "fast"}),
    ],
)
def test_wrong_typed_number_is_refused_before_the_backend_is_called(
    method: str, params: dict[str, Any]
) -> None:
    backend, live = Recorder(), Recorder()
    with pytest.raises((TypeError, ValueError)):
        asyncio.run(sidecar.handle(backend, live, method, params))
    assert [c for c in backend.calls if c[0] != "screenshot"] == []
    assert live.calls == []


def test_to_jpeg_passes_a_jpeg_that_already_fits_through_untouched() -> None:
    data = jpeg((300, 200))
    assert sidecar.to_jpeg(data, 10, 300) == (data, 300, 200)


def test_to_jpeg_converts_a_png_and_keeps_its_size() -> None:
    out, w, h = sidecar.to_jpeg(png((120, 80)), 70, 1280)
    im = Image.open(io.BytesIO(out))
    assert (im.format, im.size, w, h) == ("JPEG", (120, 80), 120, 80)


def test_to_jpeg_drops_transparency_instead_of_failing() -> None:
    buf = io.BytesIO()
    Image.new("RGBA", (10, 10), (255, 0, 0, 128)).save(buf, "PNG")
    out, _, _ = sidecar.to_jpeg(buf.getvalue(), 70, 1280)
    assert Image.open(io.BytesIO(out)).mode == "RGB"


@pytest.mark.parametrize(
    ("size", "max_w", "sent"),
    [((1000, 500), 500, (500, 250)), ((1001, 333), 100, (100, 33)), ((300, 200), 299, (299, 199))],
)
def test_to_jpeg_scales_a_wide_picture_to_max_width_keeping_its_shape(
    size: tuple[int, int], max_w: int, sent: tuple[int, int]
) -> None:
    for data in (png(size), jpeg(size)):
        out, w, h = sidecar.to_jpeg(data, 70, max_w)
        assert Image.open(io.BytesIO(out)).size == sent
        assert (w, h) == size


def test_to_jpeg_lower_quality_makes_a_smaller_picture() -> None:
    buf = io.BytesIO()
    Image.effect_noise((200, 200), 64).save(buf, "PNG")
    low, high = sidecar.to_jpeg(buf.getvalue(), 10, 1280)[0], sidecar.to_jpeg(buf.getvalue(), 95, 1280)[0]
    assert len(low) < len(high)


@pytest.mark.parametrize(
    "data", [b"", b"not a picture", png((50, 50))[:40], b"\x89PNG\r\n\x1a\n" + b"\x00" * 64]
)
def test_to_jpeg_refuses_bytes_that_are_not_a_whole_picture(data: bytes) -> None:
    with pytest.raises((UnidentifiedImageError, OSError, SyntaxError)):
        sidecar.to_jpeg(data, 70, 1280)


@pytest.mark.parametrize(
    ("argv", "kind", "attrs"),
    [
        ([], CuaBackend, {"name": None}),
        (["cua"], CuaBackend, {"name": None}),
        (["cua", "--name", "standing-desktop"], CuaBackend, {"name": "standing-desktop"}),
        (["--name", "standing-desktop"], CuaBackend, {"name": "standing-desktop"}),
        (["cua", "--name"], CuaBackend, {"name": None}),
        (["anything-else"], CuaBackend, {"name": None}),
        (["fake"], FakeBackend, {}),
        (["fake", "--name", "ignored"], FakeBackend, {}),
        (["host"], HostBackend, {"display_name": ":0"}),
        (["host", "--display", ":7"], HostBackend, {"display_name": ":7"}),
        (["host", "--display"], HostBackend, {"display_name": ":0"}),
    ],
)
def test_command_line_picks_the_backend_and_its_options(
    monkeypatch: pytest.MonkeyPatch, argv: list[str], kind: type, attrs: dict[str, Any]
) -> None:
    served: list[Any] = []

    async def serve(backend: Any) -> None:
        served.append(backend)

    monkeypatch.setattr(sidecar, "serve", serve)
    monkeypatch.setattr(sys, "argv", ["sandbox-sidecar", *argv])
    assert sidecar.main() == 0
    assert [type(b) for b in served] == [kind]
    assert {k: getattr(served[0], k) for k in attrs} == attrs
