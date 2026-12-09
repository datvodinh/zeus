"""The live screen track against a faked LiveKit: sizing, publish, the frame pump and stop."""

from __future__ import annotations

import asyncio
from typing import TYPE_CHECKING

import fakes
import pytest

from sandbox.live import Live

if TYPE_CHECKING:
    from collections.abc import Awaitable, Callable


def frames() -> list[list]:
    return [e for e in fakes.JOURNAL if e[0] == "frame"]


async def until(done: Callable[[], bool]) -> None:
    """Let the pump run until done() holds; a pump that never gets there fails the test at the deadline."""
    for _ in range(20_000):
        if done():
            return
        await asyncio.sleep(0.001)
    raise TimeoutError("the pump did not get there")


def shots(*sizes: tuple[int, int]) -> Callable[[], Awaitable[bytes]]:
    """A screen that shows each size in turn, then stays on the last."""
    left = list(sizes)

    async def shot() -> bytes:
        return fakes.png(left.pop(0) if len(left) > 1 else left[0])

    return shot


@pytest.mark.parametrize(
    ("screen", "max_w", "size"),
    [
        ((1280, 800), 1280, (1280, 800)),
        ((1920, 1080), 1280, (1280, 720)),
        ((1281, 801), 4000, (1280, 800)),
        ((1000, 333), 500, (500, 166)),
        ((641, 480), 640, (640, 478)),
        ((3, 3), 10, (2, 2)),
    ],
)
def test_track_size_fits_max_width_keeps_the_shape_and_is_even(
    screen: tuple[int, int], max_w: int, size: tuple[int, int]
) -> None:
    async def session() -> dict:
        live = Live(shots(screen), asyncio.Lock())
        out = await live.publish("wss://live", "tok", 1000, max_w)
        await live.stop()
        return out

    assert asyncio.run(session()) == {"publishing": True, "width": size[0], "height": size[1]}
    assert fakes.JOURNAL[1] == ["source", *size, {"is_screencast": True}]


def test_publish_refuses_a_screenshot_that_is_not_a_picture_before_connecting() -> None:
    async def not_a_picture() -> bytes:
        return b"not a picture"

    with pytest.raises(OSError, match="cannot identify image"):
        asyncio.run(Live(not_a_picture, asyncio.Lock()).publish("wss://live", "tok", 10, 1280))
    assert fakes.JOURNAL == []


def test_publish_connects_publishes_a_vp8_screenshare_and_pumps_frames_at_the_track_size() -> None:
    async def session() -> dict:
        live = Live(shots((1920, 1080)), asyncio.Lock())
        out = await live.publish("wss://live", "tok", 1000, 1280)
        await until(lambda: len(frames()) >= 3)
        await live.stop()
        return out

    assert asyncio.run(session()) == {"publishing": True, "width": 1280, "height": 720}
    assert fakes.JOURNAL[:3] == [
        ["room.connect", "wss://live", "tok"],
        ["source", 1280, 720, {"is_screencast": True}],
        ["room.publish", "screen", {"source": "screenshare", "video_codec": "vp8"}],
    ]
    assert all(f == ["frame", 1280, 720, "rgba", 1280 * 720 * 4] for f in frames())
    assert fakes.JOURNAL[-1] == ["room.disconnect"]


def test_a_second_publish_keeps_the_first_track_and_connects_nothing() -> None:
    async def session() -> dict:
        live = Live(shots((64, 48)), asyncio.Lock())
        await live.publish("wss://live", "tok", 1000, 1280)
        out = await live.publish("wss://other", "tok2", 1000, 1280)
        await live.stop()
        return out

    assert asyncio.run(session()) == {"publishing": True}
    assert [e for e in fakes.JOURNAL if e[0] == "room.connect"] == [["room.connect", "wss://live", "tok"]]


def test_a_refused_connection_is_raised_and_leaves_nothing_to_stop() -> None:
    fakes.SWITCHES["livekit"] = False

    async def session() -> None:
        live = Live(shots((64, 48)), asyncio.Lock())
        with pytest.raises(ConnectionError, match="no such room"):
            await live.publish("wss://live", "tok", 10, 1280)
        await live.stop()

    asyncio.run(session())
    assert fakes.JOURNAL == [["room.connect", "wss://live", "tok"]]


def test_frames_follow_a_screen_that_changes_size_at_the_published_size() -> None:
    async def session() -> None:
        live = Live(shots((64, 48), (64, 48), (200, 100)), asyncio.Lock())
        await live.publish("wss://live", "tok", 1000, 1280)
        await until(lambda: len(frames()) >= 4)
        await live.stop()

    asyncio.run(session())
    assert {tuple(f) for f in frames()} == {("frame", 64, 48, "rgba", 64 * 48 * 4)}


def test_a_failed_screenshot_skips_that_frame_and_the_pump_goes_on() -> None:
    calls = 0

    async def flaky() -> bytes:
        nonlocal calls
        calls += 1
        if calls in {2, 3}:
            raise RuntimeError("screen went away")
        return b"not a picture" if calls == 4 else fakes.png((64, 48))

    async def session() -> None:
        live = Live(flaky, asyncio.Lock())
        await live.publish("wss://live", "tok", 1000, 1280)
        await until(lambda: len(frames()) >= 2)
        await live.stop()

    asyncio.run(session())
    assert calls >= 6


def test_the_pump_waits_for_the_request_lock_before_reading_the_screen() -> None:
    async def session() -> tuple[int, int]:
        lock = asyncio.Lock()
        live = Live(shots((64, 48)), lock)
        await live.publish("wss://live", "tok", 1000, 1280)
        await until(lambda: len(frames()) >= 1)
        async with lock:
            held = len(frames())
            for _ in range(50):
                await asyncio.sleep(0)
            during = len(frames())
        await until(lambda: len(frames()) > during)
        await live.stop()
        return held, during

    held, during = asyncio.run(session())
    assert during - held <= 1


def test_stop_ends_the_pump_disconnects_once_and_can_be_called_again() -> None:
    async def session() -> int:
        live = Live(shots((64, 48)), asyncio.Lock())
        await live.publish("wss://live", "tok", 1000, 1280)
        await until(lambda: len(frames()) >= 1)
        await live.stop()
        after = len(frames())
        for _ in range(50):
            await asyncio.sleep(0)
        await live.stop()
        return len(frames()) - after

    assert asyncio.run(session()) == 0
    assert [e for e in fakes.JOURNAL if e[0] == "room.disconnect"] == [["room.disconnect"]]


def test_stop_before_publish_does_nothing() -> None:
    asyncio.run(Live(shots((64, 48)), asyncio.Lock()).stop())
    assert fakes.JOURNAL == []


def test_publish_after_stop_opens_a_new_room() -> None:
    async def session() -> dict:
        live = Live(shots((64, 48)), asyncio.Lock())
        await live.publish("wss://live", "tok", 1000, 1280)
        await live.stop()
        out = await live.publish("wss://live", "tok", 1000, 1280)
        await live.stop()
        return out

    assert asyncio.run(session()) == {"publishing": True, "width": 64, "height": 48}
    assert [e[0] for e in fakes.JOURNAL if e[0].startswith("room.")] == [
        "room.connect",
        "room.publish",
        "room.disconnect",
    ] * 2
